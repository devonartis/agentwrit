// SPDX-License-Identifier: LicenseRef-PolyForm-Internal-Use-1.0.0

package identity

import (
	"errors"
	"fmt"
	"reflect"
	"testing"
	"time"

	"github.com/prometheus/client_golang/prometheus"

	"github.com/devonartis/agentwrit/internal/audit"
	"github.com/devonartis/agentwrit/internal/cfg"
	"github.com/devonartis/agentwrit/internal/store"
	"github.com/devonartis/agentwrit/internal/token"
)

// traces is everything a registration can leave behind.
type traces struct {
	records, entries                       int
	registered, failed, issued, activeSeen float64
}

func tracesNow(t *testing.T, s *store.SqlStore, al *audit.AuditLog) traces {
	t.Helper()
	return traces{
		// The store has no way to list agents, and a refused one has no ID to ask for.
		records:    reflect.ValueOf(s).Elem().FieldByName("agents").Len(),
		entries:    len(al.Events()),
		registered: counted(t, "agentwrit_registrations_total", "success"),
		failed:     counted(t, "agentwrit_registrations_total", "failure"),
		issued:     counted(t, "agentwrit_tokens_issued_total", ""),
		activeSeen: counted(t, "agentwrit_active_agents", ""),
	}
}

func (a traces) since(b traces) traces {
	return traces{a.records - b.records, a.entries - b.entries, a.registered - b.registered,
		a.failed - b.failed, a.issued - b.issued, a.activeSeen - b.activeSeen}
}

// counted adds up one metric, over all labels or only where one has this value.
func counted(t *testing.T, metric, label string) (sum float64) {
	t.Helper()
	families, err := prometheus.DefaultGatherer.Gather()
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range families {
		if f.GetName() != metric {
			continue
		}
		for _, m := range f.GetMetric() {
			if label == "" || m.GetLabel()[0].GetValue() == label {
				sum += m.GetCounter().GetValue() + m.GetGauge().GetValue()
			}
		}
	}
	return sum
}

// checkTraces holds one registration to its answer: a refused one left one
// refusal that names the app and nothing else, an accepted one left all of it.
func checkTraces(t *testing.T, appID string, answer error, left traces, entries []audit.AuditEvent) {
	t.Helper()
	want, types := traces{1, 2, 1, 0, 1, 1}, []string{"agent_registered/success", "token_issued/success"}
	if answer != nil {
		want, types = traces{0, 1, 0, 1, 0, 0}, []string{"registration_policy_violation/denied"}
	}
	if left != want {
		t.Errorf("answer %v left %+v, want %+v", answer, left, want)
	}
	var got []string
	for _, e := range entries {
		got = append(got, e.EventType+"/"+e.Outcome)
	}
	if !reflect.DeepEqual(got, types) {
		t.Errorf("answer %v left entries %v, want %v", answer, got, types)
	}
	if answer != nil && len(entries) == 1 && entries[0].AgentID != "app:"+appID {
		t.Errorf("the refusal names %q, want app:%s", entries[0].AgentID, appID)
	}
}

// The operator's change arrives while a registration runs. The launch token
// tells which check refused: the early one leaves it unused, the last one does
// not. Tries go on until the last check has refused several, because only the
// timing decides which one it is.
func TestRegister_RefusedAtTheLastCheckLeavesNothing(t *testing.T) {
	for name, tc := range map[string]struct {
		change func(*store.SqlStore, string) error
		want   error
	}{
		"app removed": {func(s *store.SqlStore, id string) error { return s.UpdateAppStatus(id, "inactive") }, ErrAppRemoved},
		"app narrowed": {func(s *store.SqlStore, id string) error {
			return s.UpdateAppCeiling(id, []string{"read:data:*"})
		}, ErrScopeViolation},
	} {
		t.Run(name, func(t *testing.T) {
			svc, s, al := setupIdSvc(t)
			const wanted, limit = 5, 20000
			late := 0
			for i := 0; i < limit && late < wanted && !t.Failed(); i++ {
				id := fmt.Sprintf("app-late-%d", i)
				lt := saveLimitedApp(t, s, id)
				req := limitReq(t, s, lt, "write:data:x")
				before, seen := tracesNow(t, s, al), len(al.Events())

				changed := make(chan error, 1)
				go func() {
					time.Sleep(time.Duration(i%40) * 5 * time.Microsecond)
					changed <- tc.change(s, id)
				}()
				_, err := svc.Register(req)
				if e := <-changed; e != nil {
					t.Fatal(e)
				}

				if err != nil && !errors.Is(err, tc.want) {
					t.Fatalf("err = %v, want %v", err, tc.want)
				}
				checkTraces(t, id, err, tracesNow(t, s, al).since(before), al.Events()[seen:])
				if _, unused := s.GetLaunchToken(lt); err != nil && errors.Is(unused, store.ErrTokenConsumed) {
					late++
				}
			}
			if late == 0 {
				t.Fatalf("the last check refused none of %d tries, so nothing was shown", limit)
			}
		})
	}
}

// changeOnRegistered changes the app while a registration's success is being
// written to the log.
type changeOnRegistered struct{ change func() error }

func (c changeOnRegistered) SaveAuditEvent(e audit.AuditEvent) error {
	if e.EventType == "agent_registered" {
		return c.change()
	}
	return nil
}

// Once success is being written the registration stands, as if the change had
// come just after it: an entry cannot be taken back. A removal then stops the
// token like that of any other agent of the app; internal/app tests that.
func TestRegister_AppChangedWhileSuccessIsWritten(t *testing.T) {
	for name, change := range map[string]func(*store.SqlStore, string) error{
		"app removed":  func(s *store.SqlStore, id string) error { return s.UpdateAppStatus(id, "inactive") },
		"app narrowed": func(s *store.SqlStore, id string) error { return s.UpdateAppCeiling(id, []string{"read:data:*"}) },
	} {
		t.Run(name, func(t *testing.T) {
			svc, s, _ := setupIdSvc(t)
			lt := saveLimitedApp(t, s, "app-mid")
			al := audit.NewAuditLog(changeOnRegistered{func() error { return change(s, "app-mid") }})
			svc.auditLog = al
			before := tracesNow(t, s, al)
			_, err := svc.Register(limitReq(t, s, lt, "write:data:x"))
			if err != nil {
				t.Errorf("err = %v, want the registration to stand", err)
			}
			checkTraces(t, "app-mid", err, tracesNow(t, s, al).since(before), al.Events())
		})
	}
}

// A token that cannot be made leaves nothing either.
func TestRegister_NoTokenLeavesNothing(t *testing.T) {
	svc, s, al := setupIdSvc(t)
	pub, priv, err := GenerateSigningKeyPair()
	if err != nil {
		t.Fatal(err)
	}
	svc.tknSvc = token.NewTknSvc(priv, pub, cfg.Cfg{}) // no session limit: refuses to start a session
	lt := saveLimitedApp(t, s, "app-no-token")
	before := tracesNow(t, s, al)
	if _, err := svc.Register(limitReq(t, s, lt, "read:data:x")); err == nil {
		t.Fatal("registered without a token")
	}
	if left, want := tracesNow(t, s, al).since(before), (traces{failed: 1}); left != want {
		t.Errorf("left %+v, want %+v", left, want)
	}
}
