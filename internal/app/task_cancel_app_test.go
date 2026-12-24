// SPDX-License-Identifier: LicenseRef-PolyForm-Internal-Use-1.0.0

package app_test

import (
	"crypto/ed25519"
	"errors"
	"net/http"
	"path/filepath"
	"strings"
	"testing"

	"github.com/devonartis/agentwrit/internal/app"
	"github.com/devonartis/agentwrit/internal/identity"
	"github.com/devonartis/agentwrit/internal/token"
)

// ADR 031 over the real routes, registration and database: two apps picked the
// same task name, and the operator cancels it for one of them.
func TestTaskCancel_LeavesTheOtherAppAlone(t *testing.T) {
	b := newBroker(t)
	billing, shipping := b.app(t, "billing"), b.app(t, "shipping")
	type crew struct{ lead, helper, handed agent }
	start := func(appID string) crew {
		c := crew{lead: b.agentOn(t, appID, "task-001"), helper: b.agentOn(t, appID, "task-002")}
		c.handed = b.handOn(t, c.lead, c.helper)
		return c
	}
	bill, ship := start(billing), start(shipping)

	b.cancelTask(t, billing, "task-001")

	for _, phase := range []string{"at once", "after a restart"} {
		if phase == "after a restart" {
			b = b.restart(t)
		}
		t.Run(phase, func(t *testing.T) {
			for name, a := range map[string]agent{"lead": bill.lead, "what the lead handed on": bill.handed} {
				if b.valid(t, a) {
					t.Errorf("billing, %s: still valid", name)
				}
				if code, _ := b.renew(t, a); code != http.StatusUnauthorized {
					t.Errorf("billing, %s: renew = %d, want 401", name, code)
				}
			}
			if !b.valid(t, bill.helper) {
				t.Error("billing's agent on another task is stopped")
			}
			if !b.valid(t, ship.handed) || !b.valid(t, ship.helper) {
				t.Error("shipping is stopped by billing's cancel")
			}
			ship.lead.tok = must(t, "shipping's lead renews")(b.renew(t, ship.lead))

			// New agents: the broker forgets the old ones at a restart, and hands
			// access on only between agents it knows.
			giver, receiver := b.agentOn(t, shipping, "task-002"), b.agentOn(t, shipping, "task-001")
			if got := b.handOn(t, giver, receiver); !b.valid(t, got) {
				t.Error("shipping cannot hand access to its agent on the same task name")
			}
			if got := b.handOn(t, receiver, giver); !b.valid(t, got) {
				t.Error("shipping's agent on the same task name cannot hand access on")
			}
			other := b.agentOn(t, billing, "task-002")
			if phase == "at once" {
				b.refusedHandOn(t, other, bill.lead)
			}
			b.refusedSignUp(t, billing, "task-001")
		})
	}

	// The operator can still cancel for an app that is gone, and for the other one.
	if err := b.apps.DeregisterApp(billing, "admin"); err != nil {
		t.Fatal(err)
	}
	b.cancelTask(t, billing, "task-002")
	b.cancelTask(t, shipping, "task-001")
	if b.valid(t, ship.lead) || b.valid(t, ship.handed) {
		t.Error("shipping's own cancel did not stop its agents")
	}
}

// A cancel that is refused stops nobody, in either app.
func TestTaskCancel_RefusedStopsNobody(t *testing.T) {
	b := newBroker(t)
	billing, shipping := b.app(t, "billing"), b.app(t, "shipping")
	bill, ship := b.agentOn(t, billing, "task-001"), b.agentOn(t, shipping, "task-001")
	for _, tc := range []struct {
		name, body string
		want       int
	}{
		{"no app", `{"level":"task","target":"task-001"}`, http.StatusBadRequest},
		{"unknown app", `{"level":"task","target":"task-001","app_id":"app-billing-000000"}`, http.StatusNotFound},
		{"app on another level", `{"level":"agent","target":"` + bill.id + `","app_id":"` + billing + `"}`, http.StatusBadRequest},
	} {
		if code, answer := b.revoke(t, tc.body); code != tc.want {
			t.Errorf("%s: status %d, answer %s; want %d", tc.name, code, answer, tc.want)
		}
	}
	if !b.valid(t, bill) || !b.valid(t, ship) {
		t.Error("a refused cancel stopped an agent")
	}
}

// A cancel in the database from before cancels named the app, and a token from
// before tokens did: neither can be told apart by app, so both stop too much
// rather than too little.
func TestTaskCancel_FromBeforeTheUpgrade(t *testing.T) {
	b := newBroker(t)
	billing, shipping := b.app(t, "billing"), b.app(t, "shipping")
	bill, ship := b.agentOn(t, billing, "task-old"), b.agentOn(t, shipping, "task-old")
	unnamed := b.agentOn(t, shipping, "task-new")
	pub, ok := unnamed.priv.Public().(ed25519.PublicKey)
	if !ok {
		t.Fatal("no public key")
	}
	issued, err := b.tkn.Issue(token.IssueReq{
		Sub: unnamed.id, TaskId: "task-new", Scope: []string{"read:data:*"}, TTL: 300,
		Cnf: &token.Cnf{Jkt: token.Thumbprint(pub)},
	})
	if err != nil {
		t.Fatal(err)
	}
	named := unnamed
	unnamed.tok = issued.AccessToken

	if err := b.st.SaveRevocation("task", "task-old"); err != nil {
		t.Fatal(err)
	}
	b = b.restart(t)
	if b.valid(t, bill) || b.valid(t, ship) {
		t.Error("a task cancel saved before the upgrade must stop the task in every app")
	}
	if !b.valid(t, unnamed) {
		t.Fatal("the token without an app must work before its task is canceled")
	}
	b.cancelTask(t, billing, "task-new")
	for _, phase := range []string{"at once", "after a restart"} {
		if phase == "after a restart" {
			b = b.restart(t)
		}
		if b.valid(t, unnamed) {
			t.Errorf("%s: the token names no app and its task name is canceled, but it still works", phase)
		}
		if !b.valid(t, named) {
			t.Errorf("%s: the same agent's token that names its app is stopped by another app's cancel", phase)
		}
	}
}

// The database was replaced and the signing key kept: the agents' tokens still
// work, but the broker has no record of their app. A task cancel is then refused
// and holds only until a restart, so docs/api.md sends the operator to the agent
// level, which has to last.
func TestTaskCancel_AppMissingFromAReplacedDatabase(t *testing.T) {
	old := newBroker(t)
	appID := old.app(t, "billing")
	lead, helper := old.agentOn(t, appID, "task-001"), old.agentOn(t, appID, "task-002")
	handed := old.handOn(t, lead, helper)
	b := startBroker(t, filepath.Join(t.TempDir(), "new.db"), old.signing)
	if !b.valid(t, lead) || !b.valid(t, handed) {
		t.Fatal("the tokens must work on the new database before any cancel")
	}

	if code, _ := b.revoke(t, `{"level":"task","target":"task-001","app_id":"`+appID+`"}`); code != http.StatusNotFound {
		t.Errorf("task cancel: status %d, want 404", code)
	}
	if b.valid(t, lead) {
		t.Error("the agent is not stopped until the restart")
	}
	b = b.restart(t)
	if !b.valid(t, lead) {
		t.Error("the refused cancel outlived the restart; docs/api.md says it does not")
	}

	if code, _ := b.revoke(t, `{"level":"agent","target":"`+lead.id+`"}`); code != http.StatusOK {
		t.Fatalf("agent cancel: status %d", code)
	}
	b = b.restart(t)
	if b.valid(t, lead) || b.valid(t, handed) {
		t.Error("the agent cancel did not outlive the restart, for its own token or what it handed on")
	}
	if !b.valid(t, helper) {
		t.Error("the helper's own token is stopped too")
	}
}

// A saved task cancel is <app id>/<task>. That is only unambiguous while
// neither part can hold a slash; a change to either rule has to fail here.
func TestAppIDsAndTasksHoldNoSlash(t *testing.T) {
	b := newBroker(t)
	if _, err := b.apps.RegisterApp("a/b", []string{"read:data:*"}, "admin", 0); !errors.Is(err, app.ErrInvalidAppName) {
		t.Errorf("app named a/b: err = %v, want ErrInvalidAppName", err)
	}
	if id := b.app(t, "ab-1"); strings.Contains(id, "/") {
		t.Errorf("app ID %q holds a slash", id)
	}
	if id, err := identity.NewSpiffeId("test.local", "orch", "a/b", "i"); err == nil {
		t.Errorf("task a/b became agent %q", id)
	}
}
