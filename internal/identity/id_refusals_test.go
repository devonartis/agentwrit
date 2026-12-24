// SPDX-License-Identifier: LicenseRef-PolyForm-Internal-Use-1.0.0

package identity

import (
	"encoding/base64"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/devonartis/agentwrit/internal/store"
)

// Every refusal of a good launch token leaves one entry that names the app the
// launch token came from, and does not use the launch token up.
func TestRegisterRefusals_NameTheApp(t *testing.T) {
	const id = "app-secret-billing" // a masked word in the name must not hide the rest
	cases := []struct {
		name   string
		change func(*testing.T, *store.SqlStore, *RegisterReq)
		want   error
		detail string
	}{
		{"beyond the launch token", func(_ *testing.T, _ *store.SqlStore, r *RegisterReq) { r.RequestedScope = []string{"read:other:x"} },
			ErrScopeViolation, "scope violation: requested [read:other:x] exceeds allowed [read:data:* write:data:*]"},
		{"another task's name", func(_ *testing.T, _ *store.SqlStore, r *RegisterReq) { r.TaskID = "task-other" },
			ErrNameMismatch, "agent sent an orch_id or task_id that differs from the launch token"},
		{"removed app", func(t *testing.T, s *store.SqlStore, _ *RegisterReq) {
			if err := s.UpdateAppStatus(id, "inactive"); err != nil {
				t.Fatal(err)
			}
		}, ErrAppRemoved, "launch token of a removed app"},
		{"narrowed app", func(t *testing.T, s *store.SqlStore, _ *RegisterReq) {
			if err := s.UpdateAppCeiling(id, []string{"write:data:*"}); err != nil {
				t.Fatal(err)
			}
		}, ErrScopeViolation, "scope violation: requested [read:data:x] exceeds the app's current limit [write:data:*]"},
		{"no nonce", func(_ *testing.T, _ *store.SqlStore, r *RegisterReq) { r.Nonce = "" }, ErrMissingField, "required field missing"},
		{"no requested scope", func(_ *testing.T, _ *store.SqlStore, r *RegisterReq) { r.RequestedScope = nil }, ErrMissingField, "required field missing"},
		{"unknown nonce", func(_ *testing.T, _ *store.SqlStore, r *RegisterReq) { r.Nonce = "HUNTER2" }, store.ErrNonceNotFound, "nonce not accepted"},
		{"key is not base64", func(_ *testing.T, _ *store.SqlStore, r *RegisterReq) { r.PublicKey = "HUNTER2!" }, ErrInvalidPublicKey, "public key not accepted"},
		{"key has the wrong size", func(_ *testing.T, _ *store.SqlStore, r *RegisterReq) { r.PublicKey = "aGk=" }, ErrInvalidPublicKey, "public key not accepted"},
		{"key is unusable", func(_ *testing.T, _ *store.SqlStore, r *RegisterReq) {
			r.PublicKey = base64.StdEncoding.EncodeToString(make([]byte, 32))
		}, ErrInvalidPublicKey, "public key not accepted"},
		{"signature is not base64", func(_ *testing.T, _ *store.SqlStore, r *RegisterReq) { r.Signature = "HUNTER2!" }, ErrInvalidSignature, "signature not accepted"},
		{"signature is wrong", func(_ *testing.T, _ *store.SqlStore, r *RegisterReq) {
			r.Signature = base64.StdEncoding.EncodeToString(make([]byte, 64))
		}, ErrInvalidSignature, "signature not accepted"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			svc, s, al := setupIdSvc(t)
			lt := saveLimitedApp(t, s, id)
			req := limitReq(t, s, lt, "read:data:x")
			tc.change(t, s, &req)
			if _, err := svc.Register(req); !errors.Is(err, tc.want) {
				t.Fatalf("err = %v, want %v", err, tc.want)
			}
			got := al.Events()
			if len(got) != 1 {
				t.Fatalf("entries = %d, want 1: %+v", len(got), got)
			}
			e := got[0]
			if want := tc.detail + " app_id=" + id; e.Detail != want {
				t.Errorf("detail\n got %s\nwant %s", e.Detail, want)
			}
			if e.EventType != "registration_policy_violation" || e.Outcome != "denied" || e.AgentID != "app:"+id ||
				e.TaskID != "task-lt" || e.OrchID != "orch-lt" {
				t.Errorf("entry = %+v", e)
			}
			if strings.Contains(e.Detail, lt) || strings.Contains(e.Detail, "HUNTER2") {
				t.Errorf("entry holds the launch token or what the caller sent: %s", e.Detail)
			}
			if _, err := s.GetLaunchToken(lt); err != nil {
				t.Errorf("the refusal used the launch token up: %v", err)
			}
		})
	}
}

func TestRegisterRefusals_ReservedPermission(t *testing.T) {
	svc, s, al := setupIdSvc(t)
	if err := s.SaveLaunchToken(store.LaunchTokenRecord{Token: "lt-reserved", OrchID: "orch-lt", TaskID: "task-lt", AppID: "app-1",
		AllowedScope: []string{"admin:revoke:*"}, MaxTTL: 300, ExpiresAt: time.Now().Add(30 * time.Second)}); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Register(limitReq(t, s, "lt-reserved", "admin:revoke:*")); !errors.Is(err, ErrReservedScope) {
		t.Fatalf("err = %v", err)
	}
	e := al.Events()
	if len(e) != 1 || e[0].AgentID != "app:app-1" ||
		e[0].Detail != `scope violation: requested reserved permission "admin:revoke:*" app_id=app-1` {
		t.Errorf("entries = %+v", e)
	}
}

// Without an app, the entry names whoever created the launch token.
func TestRegisterRefusals_NoApp(t *testing.T) {
	svc, s, al := setupIdSvc(t)
	lt := createLaunchToken(t, s, []string{"read:data:*"})
	if _, err := svc.Register(limitReq(t, s, lt, "write:data:x")); !errors.Is(err, ErrScopeViolation) {
		t.Fatalf("err = %v", err)
	}
	e := al.Events()
	if len(e) != 1 || e[0].AgentID != "admin:orchestrator" || strings.Contains(e[0].Detail, "app_id=") {
		t.Errorf("entries = %+v", e)
	}
}

// A request that proves nothing adds nothing: there is no app to name. A used launch token is one reuse entry,
// also when a field is missing.
func TestRegisterRefusals_WhoIsNotNamed(t *testing.T) {
	svc, s, al := setupIdSvc(t)
	lt := saveLimitedApp(t, s, "app-late")
	req := limitReq(t, s, lt, "read:data:x")

	for name, token := range map[string]string{"none": "", "unknown": "made-up"} {
		for _, scope := range [][]string{nil, {"read:data:x"}} {
			r := req
			r.LaunchToken, r.RequestedScope = token, scope
			if _, err := svc.Register(r); err == nil {
				t.Errorf("%s launch token accepted", name)
			}
		}
	}
	if err := s.SaveLaunchToken(store.LaunchTokenRecord{Token: "lt-old", AppID: "app-late", ExpiresAt: time.Now().Add(-time.Second)}); err != nil {
		t.Fatal(err)
	}
	r := req
	r.LaunchToken = "lt-old"
	if _, err := svc.Register(r); !errors.Is(err, store.ErrTokenExpired) {
		t.Errorf("err = %v, want ErrTokenExpired", err)
	}
	if n := len(al.Events()); n != 0 {
		t.Fatalf("entries = %d, want 0", n)
	}

	if err := s.ConsumeLaunchToken(lt); err != nil {
		t.Fatal(err)
	}
	req.RequestedScope = nil
	if _, err := svc.Register(req); !errors.Is(err, ErrMissingField) {
		t.Errorf("err = %v, want ErrMissingField", err)
	}
	if e := al.Events(); len(e) != 1 || e[0].EventType != "launch_token_reused" {
		t.Errorf("entries = %+v, want one launch_token_reused", e)
	}
}
