// SPDX-License-Identifier: LicenseRef-PolyForm-Internal-Use-1.0.0

package deleg

import (
	"errors"
	"testing"

	"github.com/devonartis/agentwrit/internal/audit"
	"github.com/devonartis/agentwrit/internal/token"
)

// An app is one customer's boundary: its agents' access stays inside it.
func TestDelegate_StaysInsideOneApp(t *testing.T) {
	const giver = "spiffe://test/agent/o/t/giver"
	const receiver = "spiffe://test/agent/o/t/receiver"
	tests := []struct {
		name                 string
		giverApp             string
		receiverApp          string
		giverUnknown, wantOK bool
	}{
		{name: "same app", giverApp: "app-a", receiverApp: "app-a", wantOK: true},
		{name: "another app", giverApp: "app-a", receiverApp: "app-b"},
		{name: "receiver has an app, giver none", receiverApp: "app-b"},
		{name: "giver has no record", receiverApp: "app-b", giverUnknown: true},
		{name: "giver has no record, receiver no app", giverUnknown: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			delegSvc, tknSvc, st := newTestDelegSvc(t)
			saveInApp := func(id, appID string) {
				registerAgent(t, st, id)
				rec, err := st.GetAgent(id)
				if err != nil {
					t.Fatalf("get agent: %v", err)
				}
				rec.AppID = appID
			}
			if !tc.giverUnknown {
				saveInApp(giver, tc.giverApp)
			}
			saveInApp(receiver, tc.receiverApp)
			iss, err := tknSvc.Issue(token.IssueReq{Sub: giver, Scope: []string{"read:data:*"}, TTL: 300})
			if err != nil {
				t.Fatalf("issue: %v", err)
			}
			_, err = delegSvc.Delegate(iss.Claims, DelegReq{DelegateTo: receiver, Scope: []string{"read:data:*"}})
			if tc.wantOK && err != nil {
				t.Fatalf("delegate: %v", err)
			}
			if !tc.wantOK && !errors.Is(err, ErrDelegateNotFound) {
				t.Fatalf("err = %v, want ErrDelegateNotFound", err)
			}
		})
	}
}

// The handed-on token names the app both agents belong to, at every depth. The
// app comes from the broker's own record, so a giver's token that does not name
// one (issued before the claim existed) still hands on a token that does.
func TestDelegate_NamesTheApp(t *testing.T) {
	for _, giverClaim := range []string{"app-a", ""} {
		t.Run("giver claim="+giverClaim, func(t *testing.T) {
			delegSvc, tknSvc, st := newTestDelegSvc(t)
			ids := []string{"spiffe://test/agent/o/t/a", "spiffe://test/agent/o/t/b", "spiffe://test/agent/o/t/c"}
			for _, id := range ids {
				registerAgent(t, st, id)
				rec, err := st.GetAgent(id)
				if err != nil {
					t.Fatalf("get agent: %v", err)
				}
				rec.AppID = "app-a"
			}
			iss, err := tknSvc.Issue(token.IssueReq{Sub: ids[0], Scope: []string{"read:data:*"}, TTL: 300, AppId: giverClaim})
			if err != nil {
				t.Fatalf("issue: %v", err)
			}
			claims := iss.Claims
			for depth, to := range ids[1:] {
				resp, err := delegSvc.Delegate(claims, DelegReq{DelegateTo: to, Scope: []string{"read:data:*"}})
				if err != nil {
					t.Fatalf("delegate: %v", err)
				}
				if claims, err = tknSvc.Verify(resp.AccessToken); err != nil {
					t.Fatalf("verify: %v", err)
				}
				if claims.AppId != "app-a" {
					t.Errorf("depth %d: app_id = %q, want app-a", depth+1, claims.AppId)
				}
			}
		})
	}
}

// Metrics are public and count audit entries, so another app's agent and an
// agent that does not exist must leave the same trace.
func TestDelegate_RefusalsLeaveTheSameTrace(t *testing.T) {
	const giver = "spiffe://test/agent/o/t/giver"
	const other = "spiffe://test/agent/o/t/other"
	for _, target := range []string{other, "spiffe://test/agent/o/t/nobody"} {
		delegSvc, tknSvc, st := newTestDelegSvc(t)
		al := audit.NewAuditLog(nil)
		delegSvc.auditLog = al
		for id, appID := range map[string]string{giver: "app-a", other: "app-b"} {
			registerAgent(t, st, id)
			rec, err := st.GetAgent(id)
			if err != nil {
				t.Fatalf("get agent: %v", err)
			}
			rec.AppID = appID
		}
		iss, err := tknSvc.Issue(token.IssueReq{Sub: giver, Scope: []string{"read:data:*"}, TTL: 300})
		if err != nil {
			t.Fatalf("issue: %v", err)
		}
		if _, err = delegSvc.Delegate(iss.Claims, DelegReq{DelegateTo: target, Scope: []string{"read:data:*"}}); !errors.Is(err, ErrDelegateNotFound) {
			t.Fatalf("%s: err = %v", target, err)
		}
		ev := al.Events()
		if len(ev) != 1 || ev[0].EventType != audit.EventScopeViolation || ev[0].Outcome != "denied" {
			t.Fatalf("%s: audit = %+v, want one denied scope_violation", target, ev)
		}
	}
}
