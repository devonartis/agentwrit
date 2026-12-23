// SPDX-License-Identifier: LicenseRef-PolyForm-Internal-Use-1.0.0

package revoke

import (
	"errors"
	"testing"

	"github.com/devonartis/agentwrit/internal/token"
)

type entry = struct{ Level, Target string }

// cancel does what the operator's route does: a task needs its app.
func cancel(svc *RevSvc, level, appID, target string) (int, error) {
	if level == "task" {
		return svc.RevokeTask(appID, target)
	}
	return svc.Revoke(level, target)
}

func taskAgent(task string) string { return "spiffe://test/agent/orch/" + task + "/i1" }

// ADR 031: a task cancel names the app, so another app that picked the same
// task name is not stopped. The rule of ADR 033 holds inside the app.
func TestRevokeTask_StopsTheNamedAppOnly(t *testing.T) {
	via := func(tasks ...string) []token.DelegRecord {
		var out []token.DelegRecord
		for _, task := range tasks {
			out = append(out, token.DelegRecord{Agent: taskAgent(task)})
		}
		return out
	}
	ofTheTask := map[string]token.TknClaims{
		"its agent":              {Sub: taskAgent("task-b"), TaskId: "task-b"},
		"handed to its agent":    {Sub: taskAgent("task-b"), TaskId: "task-a", DelegChain: via("task-a")},
		"handed on by its agent": {Sub: taskAgent("task-c"), TaskId: "task-b", DelegChain: via("task-b")},
		"passed through it":      {Sub: taskAgent("task-d"), TaskId: "task-a", DelegChain: via("task-a", "task-b", "task-c")},
		"only task_id names it":  {Sub: "agent", TaskId: "task-b"},
	}
	apps := []struct {
		name, id string
		want     bool
	}{
		{"the named app", "app-a", true},
		{"another app", "app-b", false},
		{"an app whose ID starts the same", "app-a-b", false},
		{"an app whose ID is the start of it", "app-", false},
		// Issued before tokens named their app: it cannot be told apart, and
		// stopping too much is safer than missing one.
		{"a token that names no app", "", true},
	}
	store := &mockRevStore{}
	svc := NewRevSvc(store)
	if n, err := svc.RevokeTask("app-a", "task-b"); n != 1 || err != nil {
		t.Fatalf("RevokeTask = (%d, %v), want (1, nil)", n, err)
	}
	restarted := NewRevSvc(nopRevStore{})
	restarted.LoadFromEntries(store.saved)

	for phase, s := range map[string]*RevSvc{"at once": svc, "after reload": restarted} {
		for _, app := range apps {
			for name, claims := range ofTheTask {
				claims.Jti, claims.AppId = "j", app.id
				if got := s.IsRevoked(&claims); got != app.want {
					t.Errorf("%s, %s, %s: IsRevoked = %v, want %v", phase, app.name, name, got, app.want)
				}
			}
			other := token.TknClaims{Jti: "j", AppId: app.id, Sub: taskAgent("task-c"), TaskId: "task-c", DelegChain: via("task-a")}
			if s.IsRevoked(&other) {
				t.Errorf("%s, %s: a token of other tasks is refused", phase, app.name)
			}
		}
	}
}

// Saved before cancels named the app: it stopped the task in every app when the
// operator gave it, and must go on doing so, whatever is canceled later.
func TestIsRevoked_TaskSavedWithoutAnApp(t *testing.T) {
	old, named := entry{"task", "task-b"}, entry{"task", "app-a/task-b"}
	for name, saved := range map[string][]entry{
		"alone":                 {old},
		"a named one after it":  {old, named},
		"a named one before it": {named, old},
	} {
		svc := NewRevSvc(nopRevStore{})
		svc.LoadFromEntries(saved)
		for _, app := range []string{"app-a", "app-b", ""} {
			if !svc.IsRevoked(&token.TknClaims{Jti: "j", AppId: app, Sub: taskAgent("task-b"), TaskId: "task-b"}) {
				t.Errorf("%s: app %q is not stopped", name, app)
			}
			if svc.IsRevoked(&token.TknClaims{Jti: "j", AppId: app, Sub: taskAgent("task-c"), TaskId: "task-c"}) {
				t.Errorf("%s: another task of app %q is stopped", name, app)
			}
		}
	}
}

// App IDs and task names both hold hyphens, so what is saved must keep the two
// parts apart, also when the names run into the same text.
func TestRevokeTask_AppAndTaskStayApart(t *testing.T) {
	pairs := [][2]string{{"app-a", "b-c"}, {"app-a-b", "c"}, {"app-a", "app-b"}, {"app-b", "app-a"}, {"app-a", "b.c_d"}}
	saved := map[string]bool{}
	for _, canceled := range pairs {
		store := &mockRevStore{}
		if _, err := NewRevSvc(store).RevokeTask(canceled[0], canceled[1]); err != nil {
			t.Fatal(err)
		}
		if saved[store.saved[0].Target] {
			t.Errorf("%v is saved like another pair: %q", canceled, store.saved[0].Target)
		}
		saved[store.saved[0].Target] = true
		restarted := NewRevSvc(nopRevStore{})
		restarted.LoadFromEntries(store.saved)
		for _, p := range pairs {
			claims := token.TknClaims{Jti: "j", AppId: p[0], Sub: taskAgent(p[1]), TaskId: p[1]}
			if got, want := restarted.IsRevoked(&claims), p == canceled; got != want {
				t.Errorf("canceled %v: IsRevoked(%v) = %v, want %v", canceled, p, got, want)
			}
		}
	}
}

// What is in the database outlives this version, so its form is fixed here.
func TestRevokeTask_SavedForm(t *testing.T) {
	store := &mockRevStore{}
	if _, err := NewRevSvc(store).RevokeTask("app-a", "task-b"); err != nil {
		t.Fatal(err)
	}
	if want := (entry{"task", "app-a/task-b"}); len(store.saved) != 1 || store.saved[0] != want {
		t.Errorf("saved %+v, want [%+v]", store.saved, want)
	}
}

// A task typed with a slash names a task nobody has. Read from the wrong slash
// it would become "task-b" and stop every token that names no app.
func TestRevokeTask_TaskWithASlashStopsNobody(t *testing.T) {
	store := &mockRevStore{}
	svc := NewRevSvc(store)
	if _, err := svc.RevokeTask("app-a", "x/task-b"); err != nil {
		t.Fatal(err)
	}
	reloaded := NewRevSvc(&mockRevStore{})
	reloaded.LoadFromEntries([]struct{ Level, Target string }{store.saved[0]})
	for when, s := range map[string]*RevSvc{"at once": svc, "after a reload": reloaded} {
		for _, app := range []string{"app-a", "app-b", ""} {
			if s.IsRevoked(&token.TknClaims{Jti: "j", AppId: app, Sub: taskAgent("task-b"), TaskId: "task-b"}) {
				t.Errorf("%s: app %q is stopped", when, app)
			}
		}
	}
}

// Saved by the version before, after a typing mistake. It stopped nobody then.
// An empty app means every app, so the slash must not be read as a separator.
func TestIsRevoked_SavedTargetStartsWithASlash(t *testing.T) {
	svc := NewRevSvc(nopRevStore{})
	svc.LoadFromEntries([]entry{{"task", "/task-b"}})
	for _, app := range []string{"app-a", "app-b", ""} {
		if svc.IsRevoked(&token.TknClaims{Jti: "j", AppId: app, Sub: taskAgent("task-b"), TaskId: "task-b"}) {
			t.Errorf("app %q is stopped", app)
		}
	}
}

// The hold is what runs before the app is known to exist: that app's tokens
// only, nothing saved, and never every app because the app was left out.
func TestHoldTask(t *testing.T) {
	store := &mockRevStore{}
	svc := NewRevSvc(store)
	stopped := func(app string) bool {
		return svc.IsRevoked(&token.TknClaims{Jti: "j", AppId: app, Sub: taskAgent("task-b"), TaskId: "task-b"})
	}
	svc.HoldTask("", "task-b")
	if stopped("app-a") || stopped("app-b") || stopped("") {
		t.Error("a hold without an app stopped somebody")
	}
	svc.HoldTask("app-a", "task-b")
	if !stopped("app-a") || stopped("app-b") || stopped("") {
		t.Errorf("app-a, app-b, no app stopped = %v, %v, %v; want only app-a", stopped("app-a"), stopped("app-b"), stopped(""))
	}
	if len(store.saved) != 0 {
		t.Errorf("a hold saved %v", store.saved)
	}
}

func TestRevokeTask_IncompleteStopsNobody(t *testing.T) {
	for name, tc := range map[string]struct {
		do   func(*RevSvc) (int, error)
		want error
	}{
		"no app":             {func(s *RevSvc) (int, error) { return s.RevokeTask("", "task-b") }, ErrMissingApp},
		"no task":            {func(s *RevSvc) (int, error) { return s.RevokeTask("app-a", "") }, ErrMissingTarget},
		"through Revoke":     {func(s *RevSvc) (int, error) { return s.Revoke("task", "task-b") }, ErrMissingApp},
		"joined by a caller": {func(s *RevSvc) (int, error) { return s.Revoke("task", "app-a/task-b") }, ErrMissingApp},
	} {
		t.Run(name, func(t *testing.T) {
			store := &mockRevStore{}
			svc := NewRevSvc(store)
			if n, err := tc.do(svc); n != 0 || !errors.Is(err, tc.want) {
				t.Errorf("= (%d, %v), want (0, %v)", n, err, tc.want)
			}
			if len(store.saved) != 0 {
				t.Errorf("saved %+v, want nothing", store.saved)
			}
			for _, app := range []string{"app-a", "app-b", ""} {
				if svc.IsRevoked(&token.TknClaims{Jti: "j", AppId: app, Sub: taskAgent("task-b"), TaskId: "task-b"}) {
					t.Errorf("app %q is stopped", app)
				}
			}
		})
	}
}
