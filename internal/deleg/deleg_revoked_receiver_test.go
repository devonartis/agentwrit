// SPDX-License-Identifier: LicenseRef-PolyForm-Internal-Use-1.0.0

package deleg

import (
	"errors"
	"strings"
	"testing"

	"github.com/devonartis/agentwrit/internal/audit"
	"github.com/devonartis/agentwrit/internal/revoke"
	"github.com/devonartis/agentwrit/internal/token"
)

// ADR 033: access is not handed to an agent whose token would be refused
// anyway. The levels that leave such a token working must still allow it.
func TestDelegate_RevokedAccess(t *testing.T) {
	const giver = "spiffe://test/agent/o/task-a/giver"
	const receiver = "spiffe://test/agent/o/task-b/receiver"
	// The task the giver's token names. No agent ID here holds it, so that a
	// cancel of it is found by the token's own task only.
	const tokenTask = "task-t"
	// Gave the giver its token, so it is named in that token's chain only.
	const first = "spiffe://test/agent/o/task-f/first"
	tests := []struct {
		name          string
		level, target string
		receiverApp   string
		want          error
		reason        string
	}{
		{"receiver's task", "task", "task-b", "app-a", ErrDelegateRevoked, ErrDelegateRevoked.Error()},
		{"receiver as an agent", "agent", receiver, "app-a", ErrDelegateRevoked, ErrDelegateRevoked.Error()},
		{"another task", "task", "task-c", "app-a", nil, ""},
		// Named as app/task; the other rows cancel in app-a, the giver's app.
		{"the same tasks, but in another app", "task", "app-b/task-b app-b/task-a app-b/" + tokenTask, "app-a", nil, ""},
		{"receiver at chain level: what others hand it keeps working", "chain", receiver, "app-a", nil, ""},
		// The giver's token was checked before Delegate is called; these cancels
		// land in between, so the whole new token has to be asked about.
		{"meanwhile: the task the giver's token names", "task", tokenTask, "app-a", ErrDelegateRevoked, ErrDelegateRevoked.Error()},
		{"meanwhile: the task in the giver's ID", "task", "task-a", "app-a", ErrDelegateRevoked, ErrDelegateRevoked.Error()},
		{"meanwhile: the giver as an agent", "agent", giver, "app-a", ErrDelegateRevoked, ErrDelegateRevoked.Error()},
		{"meanwhile: the giver's app", "agent", "app:app-a", "app-a", ErrDelegateRevoked, ErrDelegateRevoked.Error()},
		{"meanwhile: an earlier holder as an agent", "agent", first, "app-a", ErrDelegateRevoked, ErrDelegateRevoked.Error()},
		{"meanwhile: an earlier holder's task", "task", "task-f", "app-a", ErrDelegateRevoked, ErrDelegateRevoked.Error()},
		// Answered as unknown, so a caller learns nothing about another app.
		{"receiver's task, but another app's agent", "task", "app-b/task-b", "app-b", ErrDelegateNotFound, "not in the same app"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			delegSvc, tknSvc, st := newTestDelegSvc(t)
			al := audit.NewAuditLog(nil)
			delegSvc.auditLog = al
			revSvc := revoke.NewRevSvc(discardRevStore{})
			tknSvc.SetRevoker(revSvc)
			for id, appID := range map[string]string{giver: "app-a", receiver: tc.receiverApp} {
				registerAgent(t, st, id)
				rec, err := st.GetAgent(id)
				if err != nil {
					t.Fatalf("get agent: %v", err)
				}
				rec.AppID = appID
			}
			iss, err := tknSvc.Issue(token.IssueReq{Sub: giver, TaskId: tokenTask, OrchId: "o", Scope: []string{"read:data:*"}, TTL: 300,
				DelegChain: []token.DelegRecord{{Agent: first, Scope: []string{"read:data:*"}}}})
			if err != nil {
				t.Fatalf("issue: %v", err)
			}
			for _, target := range strings.Fields(tc.target) {
				var err error
				if tc.level != "task" {
					_, err = revSvc.Revoke(tc.level, target)
				} else if appID, task, ok := strings.Cut(target, "/"); ok {
					_, err = revSvc.RevokeTask(appID, task)
				} else {
					_, err = revSvc.RevokeTask("app-a", target)
				}
				if err != nil {
					t.Fatalf("revoke: %v", err)
				}
			}

			resp, err := delegSvc.Delegate(iss.Claims, DelegReq{DelegateTo: receiver, Scope: []string{"read:data:*"}})

			if !errors.Is(err, tc.want) {
				t.Fatalf("err = %v, want %v", err, tc.want)
			}
			ev := al.Events()
			if len(ev) != 1 {
				t.Fatalf("audit = %+v, want one entry", ev)
			}
			if tc.want == nil {
				if _, err := tknSvc.Verify(resp.AccessToken); err != nil {
					t.Errorf("the handed-on token does not work: %v", err)
				}
				return
			}
			if resp != nil {
				t.Error("a refused delegation returned a token")
			}
			if e := ev[0]; e.EventType != audit.EventScopeViolation || e.Outcome != "denied" || e.AgentID != giver ||
				e.TaskID != tokenTask || !strings.Contains(e.Detail, "target="+receiver) || !strings.Contains(e.Detail, tc.reason) {
				t.Errorf("audit = %+v, want a denied scope_violation of the giver saying %q", e, tc.reason)
			}
		})
	}
}
