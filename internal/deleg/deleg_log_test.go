// SPDX-License-Identifier: LicenseRef-PolyForm-Internal-Use-1.0.0

package deleg

import (
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/devonartis/agentwrit/internal/audit"
	"github.com/devonartis/agentwrit/internal/authz"
	"github.com/devonartis/agentwrit/internal/revoke"
	"github.com/devonartis/agentwrit/internal/token"
)

const (
	logLead   = "spiffe://test/agent/o/task-a/lead"
	logHelper = "spiffe://test/agent/o/task-b/helper"
	logClerk  = "spiffe://test/agent/o/secret-c/clerk"
)

// logSetup returns the service with a real log and a real cancel list, three
// registered agents and the lead's own token.
func logSetup(t *testing.T, leadTTL int) (*DelegSvc, *token.TknSvc, *revoke.RevSvc, *audit.AuditLog, *token.TknClaims) {
	t.Helper()
	svc, tkns, st := newTestDelegSvc(t)
	svc.auditLog = audit.NewAuditLog(nil)
	revs := revoke.NewRevSvc(discardRevStore{})
	tkns.SetRevoker(revs)
	for _, id := range []string{logLead, logHelper, logClerk} {
		registerAgent(t, st, id)
		rec, err := st.GetAgent(id)
		if err != nil {
			t.Fatal(err)
		}
		rec.AppID = "app-a"
	}
	lead, err := tkns.Issue(token.IssueReq{Sub: logLead, TaskId: "task-a", OrchId: "o", AppId: "app-a", Scope: []string{"read:data:*"}, TTL: leadTTL})
	if err != nil {
		t.Fatal(err)
	}
	return svc, tkns, revs, svc.auditLog, lead.Claims
}

func TestDelegate_EntrySaysWhoWhatAndHowLong(t *testing.T) {
	for _, tc := range []struct {
		name         string
		leadTTL, ask int
	}{
		{"a day asked, cut to what the giver has", 40, 86400},
		{"given as asked", 300, 30},
		{"none asked, the default", 300, 0},
		{"negative asked, the default", 300, -5},
	} {
		t.Run(tc.name, func(t *testing.T) {
			svc, tkns, _, al, lead := logSetup(t, tc.leadTTL)
			first, err := svc.Delegate(lead, DelegReq{DelegateTo: logHelper, Scope: []string{"read:data:x"}, TTL: tc.ask})
			if err != nil {
				t.Fatal(err)
			}
			held, err := tkns.Verify(first.AccessToken)
			if err != nil {
				t.Fatal(err)
			}
			second, err := svc.Delegate(held, DelegReq{DelegateTo: logClerk, Scope: []string{"read:data:x"}, TTL: tc.ask})
			if err != nil {
				t.Fatal(err)
			}
			last, err := tkns.Verify(second.AccessToken)
			if err != nil {
				t.Fatal(err)
			}
			want := []string{
				fmt.Sprintf("delegation from %s to %s scope=[read:data:x] depth=1 requested_ttl=%d ttl=%d giver_task=task-a receiver_task=task-b jti=%s giver_jti=%s",
					logLead, logHelper, tc.ask, first.ExpiresIn, held.Jti, lead.Jti),
				fmt.Sprintf("delegation from %s to %s scope=[read:data:x] depth=2 requested_ttl=%d ttl=%d giver_task=task-b receiver_task=secret-c jti=%s giver_jti=%s",
					logHelper, logClerk, tc.ask, second.ExpiresIn, last.Jti, held.Jti),
			}
			ev := al.Events()
			if len(ev) != 2 {
				t.Fatalf("%d entries for two hand-offs: %+v", len(ev), ev)
			}
			for i, to := range []string{logHelper, logClerk} {
				if e := ev[i]; e.EventType != audit.EventDelegationCreated || e.AgentID != to || e.TaskID != "task-a" || e.Detail != want[i] {
					t.Errorf("entry %d = %+v\nwant detail %s", i, e, want[i])
				}
			}
			for id, n := range map[string]int{logLead: 1, logHelper: 2, logClerk: 1} {
				if _, total := al.Query(audit.QueryFilters{AgentID: id}); total != n {
					t.Errorf("search by %s finds %d hand-offs, want %d", id, total, n)
				}
			}
		})
	}
}

// An expired token is token_auth_failed everywhere else. scope_violation is for
// asking more than one may.
func TestDelegate_ExpiredGiverIsNotAPermissionsViolation(t *testing.T) {
	svc, _, _, al, lead := logSetup(t, 60)
	lead.Exp = time.Now().Unix()
	if _, err := svc.Delegate(lead, DelegReq{DelegateTo: logHelper, Scope: []string{"read:data:x"}}); !errors.Is(err, ErrDelegatorExpired) {
		t.Fatalf("err = %v, want ErrDelegatorExpired", err)
	}
	ev := al.Events()
	want := "delegation refused | caller=" + logLead + " | target=" + logHelper + " | the delegating token has expired"
	if len(ev) != 1 || ev[0].EventType != audit.EventTokenAuthFailed || ev[0].AgentID != logLead || ev[0].TaskID != "task-a" ||
		ev[0].Outcome != "denied" || ev[0].Detail != want {
		t.Errorf("audit = %+v, want one denied token_auth_failed of the giver", ev)
	}
}

// Whoever searches the log for a canceled task finds every later try with
// access that task's agents had, gave or were given, whatever else stopped it.
func TestRevokedUse_IsFoundUnderTheCanceledTask(t *testing.T) {
	for _, tc := range []struct {
		name    string
		cancel  []string // level and target in turn
		found   []string
		missing []string
		list    string // how the detail ends
	}{
		{"the receiver's task", []string{"task", "task-b"}, []string{"task-a", "task-b"}, []string{"secret-c"}, " | canceled_tasks=[task-b]"},
		{"the last holder's task", []string{"task", "secret-c"}, []string{"task-a", "secret-c"}, []string{"task-b"}, " | canceled_tasks=[secret-c]"},
		// Named by the token and by the first holder, listed once.
		{"the task that started it", []string{"task", "task-a"}, []string{"task-a"}, []string{"task-b", "secret-c"}, " | canceled_tasks=[task-a]"},
		{"two tasks", []string{"task", "secret-c", "task", "task-b"}, []string{"task-a", "task-b", "secret-c"}, nil, " | canceled_tasks=[task-b secret-c]"},
		{"an agent first, then its task", []string{"agent", logHelper, "task", "task-b"}, []string{"task-a", "task-b"}, []string{"secret-c"}, " | canceled_tasks=[task-b]"},
		{"only an agent", []string{"agent", logHelper}, []string{"task-a"}, []string{"task-b", "secret-c"}, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			svc, tkns, revs, al, lead := logSetup(t, 300)
			first, err := svc.Delegate(lead, DelegReq{DelegateTo: logHelper, Scope: []string{"read:data:x"}})
			if err != nil {
				t.Fatal(err)
			}
			held, err := tkns.Verify(first.AccessToken)
			if err != nil {
				t.Fatal(err)
			}
			last, err := svc.Delegate(held, DelegReq{DelegateTo: logClerk, Scope: []string{"read:data:x"}})
			if err != nil {
				t.Fatal(err)
			}
			used, err := tkns.Verify(last.AccessToken)
			if err != nil {
				t.Fatal(err)
			}
			for i := 0; i < len(tc.cancel); i += 2 {
				if tc.cancel[i] == "task" {
					_, err = revs.RevokeTask("app-a", tc.cancel[i+1])
				} else {
					_, err = revs.Revoke(tc.cancel[i], tc.cancel[i+1])
				}
				if err != nil {
					t.Fatal(err)
				}
			}

			req := httptest.NewRequest("POST", "/v1/delegate", nil)
			req.Header.Set("Authorization", "DPoP "+last.AccessToken)
			rec := httptest.NewRecorder()
			authz.NewValMw(tkns, al, "").Wrap(http.NotFoundHandler()).ServeHTTP(rec, req)
			if rec.Code != http.StatusUnauthorized || strings.Contains(rec.Body.String(), "task") {
				t.Errorf("answer = %d %s, want a 401 that says nothing about tasks", rec.Code, rec.Body)
			}

			ev := al.Events()
			if d, want := ev[len(ev)-1].Detail, "revoked token used | path=/v1/delegate | jti="+used.Jti+tc.list; d != want {
				t.Errorf("detail = %q, want %q", d, want)
			}
			count := func(f audit.QueryFilters) int {
				f.EventType = audit.EventTokenRevokedAccess
				_, total := al.Query(f)
				return total
			}
			if n := count(audit.QueryFilters{}); n != 1 {
				t.Fatalf("%d entries for one try", n)
			}
			if n := count(audit.QueryFilters{AgentID: logClerk}); n != 1 {
				t.Errorf("search by the agent that tried finds %d", n)
			}
			for _, task := range tc.found {
				if n := count(audit.QueryFilters{TaskID: task}); n != 1 {
					t.Errorf("search by %s finds %d, want 1", task, n)
				}
			}
			for _, task := range tc.missing {
				if n := count(audit.QueryFilters{TaskID: task}); n != 0 {
					t.Errorf("search by %s finds %d, want 0", task, n)
				}
			}
		})
	}
}
