// SPDX-License-Identifier: LicenseRef-PolyForm-Internal-Use-1.0.0

package revoke

import (
	"testing"

	"github.com/devonartis/agentwrit/internal/token"
)

// ADR 033: a task cancel stops every token whose access passed through an
// agent of that task, giver or receiver, at any depth. That holds inside the app
// the cancel names (ADR 031), for a token that names no app, and for a task
// cancel saved before cancels named one.
func TestRevoke_TaskReachesHandedOnTokens(t *testing.T) {
	const canceled = "task-b"
	id := func(task string) string { return "spiffe://test/agent/orch/" + task + "/i1" }
	via := func(ids ...string) []token.DelegRecord {
		var out []token.DelegRecord
		for _, id := range ids {
			out = append(out, token.DelegRecord{Agent: id})
		}
		return out
	}
	tests := []struct {
		name   string
		level  string
		target string
		claims token.TknClaims
		want   bool
	}{
		{"own token of the task's agent", "task", canceled, token.TknClaims{Sub: id("task-b"), TaskId: "task-b"}, true},
		{"handed to the task's agent", "task", canceled, token.TknClaims{Sub: id("task-b"), TaskId: "task-a", DelegChain: via(id("task-a"))}, true},
		{"handed on by it", "task", canceled, token.TknClaims{Sub: id("task-c"), TaskId: "task-a", DelegChain: via(id("task-a"), id("task-b"))}, true},
		{"several steps below it", "task", canceled, token.TknClaims{Sub: id("task-e"), TaskId: "task-a", DelegChain: via(id("task-a"), id("task-b"), id("task-c"), id("task-d"))}, true},
		{"it started the chain", "task", canceled, token.TknClaims{Sub: id("task-c"), TaskId: "task-b", DelegChain: via(id("task-b"))}, true},
		{"only task_id names it", "task", canceled, token.TknClaims{Sub: "agent", TaskId: "task-b"}, true},
		{"another agent of the same task", "task", canceled, token.TknClaims{Sub: "spiffe://test/agent/other/task-b/i9"}, true},

		{"the giver's own token", "task", canceled, token.TknClaims{Sub: id("task-a"), TaskId: "task-a"}, false},
		{"what the giver handed to someone else", "task", canceled, token.TknClaims{Sub: id("task-c"), TaskId: "task-a", DelegChain: via(id("task-a"))}, false},
		{"a longer task name", "task", canceled, token.TknClaims{Sub: id("task-b2"), TaskId: "task-b2"}, false},
		{"orchestrator with the task's name", "task", canceled, token.TknClaims{Sub: "spiffe://test/agent/task-b/task-a/i1"}, false},
		{"instance with the task's name", "task", canceled, token.TknClaims{Sub: "spiffe://test/agent/orch/task-a/task-b"}, false},
		{"operator token", "task", canceled, token.TknClaims{Sub: "admin"}, false},
		{"app token", "task", canceled, token.TknClaims{Sub: "app:task-b"}, false},
		{"IDs that are not agent IDs", "task", canceled, token.TknClaims{Sub: "spiffe://test/task-b", DelegChain: via("", "task-b", "://", "spiffe://test/agent/orch/task-b", "spiffe://test/agent/orch/task-b/i1/more")}, false},

		{"target is an agent ID, not a task", "task", id("task-b"), token.TknClaims{Sub: id("task-b"), TaskId: "task-b"}, false},
		{"agent cancel on a task name", "agent", canceled, token.TknClaims{Sub: id("task-b"), TaskId: "task-b"}, false},
		{"chain cancel on a task name", "chain", canceled, token.TknClaims{Sub: id("task-b"), TaskId: "task-b"}, false},
		{"token cancel on a task name", "token", canceled, token.TknClaims{Sub: id("task-b"), TaskId: "task-b"}, false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			ms := &mockRevStore{}
			svc := NewRevSvc(ms)
			if _, err := cancel(svc, tc.level, "app-a", tc.target); err != nil {
				t.Fatal(err)
			}
			restarted := NewRevSvc(nopRevStore{})
			restarted.LoadFromEntries(ms.saved)
			older := NewRevSvc(nopRevStore{})
			older.LoadFromEntries([]struct{ Level, Target string }{{tc.level, tc.target}})
			tc.claims.Jti = "j"
			for _, app := range []string{"", "app-a"} {
				tc.claims.AppId = app
				if got := svc.IsRevoked(&tc.claims); got != tc.want {
					t.Errorf("app %q: IsRevoked = %v, want %v", app, got, tc.want)
				}
				if got := restarted.IsRevoked(&tc.claims); got != tc.want {
					t.Errorf("app %q: after reload IsRevoked = %v, want %v", app, got, tc.want)
				}
				if got := older.IsRevoked(&tc.claims); got != tc.want {
					t.Errorf("app %q: with an entry that names no app IsRevoked = %v, want %v", app, got, tc.want)
				}
			}
		})
	}
}

// RevokeTask refuses an empty task, but a damaged database could still hold one.
// It must not match every token whose IDs name no task.
func TestIsRevoked_EmptySavedTaskStopsNobody(t *testing.T) {
	svc := NewRevSvc(nopRevStore{})
	svc.LoadFromEntries([]struct{ Level, Target string }{{"task", ""}, {"task", "/"}, {"task", "app-a/"}})
	for _, sub := range []string{"admin", "app:a", "", "not an id", "spiffe://test/agent/orch/task-a/i1"} {
		for _, app := range []string{"", "app-a"} {
			claims := &token.TknClaims{Jti: "j", Sub: sub, AppId: app, DelegChain: []token.DelegRecord{{Agent: "also not an id"}}}
			if svc.IsRevoked(claims) {
				t.Errorf("sub %q, app %q: refused by an empty task entry", sub, app)
			}
		}
	}
}
