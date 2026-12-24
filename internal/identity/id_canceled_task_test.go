// SPDX-License-Identifier: LicenseRef-PolyForm-Internal-Use-1.0.0

package identity

import (
	"errors"
	"testing"

	"github.com/devonartis/agentwrit/internal/store"
	"github.com/devonartis/agentwrit/internal/token"
)

// cancelList stands in for revoke.RevSvc, which imports this package.
// internal/app tests registration with the real one.
type cancelList struct {
	token.Revoker
	revoked func(*token.TknClaims) bool
}

func (l cancelList) IsRevoked(c *token.TknClaims) bool { return l.revoked(c) }

func revokedWhen(f func(*token.TknClaims) bool) token.Revoker { return cancelList{revoked: f} }

func always(*token.TknClaims) bool { return true }

func TestRegister_CanceledTask(t *testing.T) {
	svc, s, al := setupIdSvc(t)
	lt := saveLimitedApp(t, s, "app-stop")
	var asked token.TknClaims
	svc.tknSvc.SetRevoker(revokedWhen(func(c *token.TknClaims) bool { asked = *c; return true }))
	before := tracesNow(t, s, al)
	req := limitReq(t, s, lt, "read:data:x")

	_, err := svc.Register(req)
	if !errors.Is(err, ErrLaunchRevoked) {
		t.Fatalf("err = %v, want ErrLaunchRevoked", err)
	}
	if asked.AppId != "app-stop" || asked.TaskId != "task-lt" {
		t.Errorf("asked about app %q and task %q, want those of the launch token", asked.AppId, asked.TaskId)
	}
	checkTraces(t, "app-stop", err, tracesNow(t, s, al).since(before), al.Events())
	e := al.Events()[0]
	if e.TaskID != "task-lt" || e.OrchID != "orch-lt" || e.Detail != ErrLaunchRevoked.Error()+" app_id=app-stop" {
		t.Errorf("entry = %+v", e)
	}
	if _, err := s.GetLaunchToken(lt); err != nil {
		t.Errorf("the refusal used the launch token up: %v", err)
	}
	if err := s.ConsumeNonce(req.Nonce); err != nil {
		t.Errorf("the refusal used the nonce up: %v", err)
	}
}

// Several reasons at once: the answer is the one the caller can act on.
func TestRegister_CanceledTaskAmongOtherReasons(t *testing.T) {
	for name, tc := range map[string]struct {
		change func(*store.SqlStore, *RegisterReq) error
		want   error
	}{
		"app removed too": {func(s *store.SqlStore, _ *RegisterReq) error { return s.UpdateAppStatus("app-both", "inactive") }, ErrAppRemoved},
		"app narrowed too": {func(s *store.SqlStore, _ *RegisterReq) error {
			return s.UpdateAppCeiling("app-both", []string{"write:data:*"})
		}, ErrLaunchRevoked},
		"beyond the launch token": {func(_ *store.SqlStore, r *RegisterReq) error { r.RequestedScope = []string{"read:other:x"}; return nil }, ErrScopeViolation},
		"unknown launch token":    {func(_ *store.SqlStore, r *RegisterReq) error { r.LaunchToken = "made-up"; return nil }, store.ErrTokenNotFound},
	} {
		t.Run(name, func(t *testing.T) {
			svc, s, _ := setupIdSvc(t)
			svc.tknSvc.SetRevoker(revokedWhen(always))
			req := limitReq(t, s, saveLimitedApp(t, s, "app-both"), "read:data:x")
			if err := tc.change(s, &req); err != nil {
				t.Fatal(err)
			}
			if _, err := svc.Register(req); !errors.Is(err, tc.want) {
				t.Errorf("err = %v, want %v", err, tc.want)
			}
		})
	}
}

// Removing an app marks it inactive and then cancels it. A registration that
// sees the cancel must also see the removal, whatever moment it runs at, so that
// a removed app always gets its own answer.
func TestRegister_RemovalArrivesWhileTheCancelListIsRead(t *testing.T) {
	svc, s, _ := setupIdSvc(t)
	req := limitReq(t, s, saveLimitedApp(t, s, "app-going"), "read:data:x")
	svc.tknSvc.SetRevoker(revokedWhen(func(*token.TknClaims) bool {
		if err := s.UpdateAppStatus("app-going", "inactive"); err != nil {
			t.Error(err)
		}
		return true
	}))
	if _, err := svc.Register(req); !errors.Is(err, ErrAppRemoved) {
		t.Errorf("err = %v, want ErrAppRemoved", err)
	}
}

// A launch token without an app is asked about without one: the cancel list
// then decides as it does for a token that names no app.
func TestRegister_CanceledTaskWithoutAnApp(t *testing.T) {
	svc, s, al := setupIdSvc(t)
	svc.tknSvc.SetRevoker(revokedWhen(func(c *token.TknClaims) bool { return c.AppId == "" && c.TaskId == "task-lt" }))
	lt := createLaunchToken(t, s, []string{"read:data:*"})
	if _, err := svc.Register(limitReq(t, s, lt, "read:data:x")); !errors.Is(err, ErrLaunchRevoked) {
		t.Fatalf("err = %v, want ErrLaunchRevoked", err)
	}
	if e := al.Events(); len(e) != 1 || e[0].AgentID != "admin:orchestrator" || e[0].TaskID != "task-lt" {
		t.Errorf("entries = %+v", e)
	}
}

// The cancel arrives during the registration, after the first check: the last
// check refuses it, and nothing says it succeeded. By then the launch token is
// used up.
func TestRegister_CanceledTaskAtTheLastCheck(t *testing.T) {
	svc, s, al := setupIdSvc(t)
	lt := saveLimitedApp(t, s, "app-late")
	reads := 0
	svc.tknSvc.SetRevoker(revokedWhen(func(*token.TknClaims) bool { reads++; return reads > 1 }))
	before := tracesNow(t, s, al)
	_, err := svc.Register(limitReq(t, s, lt, "read:data:x"))
	if !errors.Is(err, ErrLaunchRevoked) {
		t.Fatalf("err = %v, want ErrLaunchRevoked", err)
	}
	checkTraces(t, "app-late", err, tracesNow(t, s, al).since(before), al.Events())
	if _, err := s.GetLaunchToken(lt); !errors.Is(err, store.ErrTokenConsumed) {
		t.Errorf("launch token: %v, want used up", err)
	}
}
