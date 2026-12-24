// SPDX-License-Identifier: LicenseRef-PolyForm-Internal-Use-1.0.0

package app_test

import (
	"errors"
	"testing"

	"github.com/devonartis/agentwrit/internal/audit"
	"github.com/devonartis/agentwrit/internal/identity"
)

// ADR 035 with the real cancel list and database. That a cancel of one app's
// task leaves the other app's sign-ups alone is in task_cancel_app_test.go. The
// broker helpers are in removed_app_agents_test.go.

// Cancels whose app is not known reach every app, at sign-up as at use.
func TestSignUp_CancelOrLaunchTokenWithoutAnApp(t *testing.T) {
	b := newBroker(t)
	billing, shipping := b.app(t, "billing"), b.app(t, "shipping")
	if err := b.st.SaveRevocation("task", "task-old"); err != nil { // as a broker saved it before cancels named the app
		t.Fatal(err)
	}
	b = b.restart(t)
	b.refusedSignUp(t, billing, "task-old")
	b.refusedSignUp(t, shipping, "task-old")

	b.agentOn(t, "", "task-new")
	b.cancelTask(t, billing, "task-new")
	b.refusedSignUp(t, "", "task-new")
	b.agentOn(t, shipping, "task-new")
}

// The operator can cancel an app without removing it. Its agents' tokens would
// be refused, so they cannot sign up either. A removed app has its own answer.
func TestSignUp_CanceledOrRemovedApp(t *testing.T) {
	b := newBroker(t)
	canceled, removed := b.app(t, "canceled"), b.app(t, "removed")
	if _, err := b.revs.Revoke("agent", "app:"+canceled); err != nil {
		t.Fatal(err)
	}
	if err := b.apps.DeregisterApp(removed, "admin"); err != nil {
		t.Fatal(err)
	}
	for _, phase := range []string{"at once", "after a restart"} {
		if phase == "after a restart" {
			b = b.restart(t)
		}
		b.refusedSignUp(t, canceled, "task")
		if _, err := b.signUp(t, removed, "task"); !errors.Is(err, identity.ErrAppRemoved) {
			t.Errorf("%s: removed app: err = %v, want ErrAppRemoved", phase, err)
		}
	}
}

// A cancel of one agent, or of the tree it started, says nothing about the next
// agent on the same task.
func TestSignUp_OtherCancelsDoNotRefuse(t *testing.T) {
	b := newBroker(t)
	appID := b.app(t, "crew")
	first := b.agentOn(t, appID, "task")
	for _, level := range []string{"agent", "chain"} {
		if _, err := b.revs.Revoke(level, first.id); err != nil {
			t.Fatal(err)
		}
	}
	if next := b.agentOn(t, appID, "task"); !b.valid(t, next) {
		t.Error("the next agent on the task does not work")
	}
}

// cancelOnRegistered cancels while an agent's success is being written to the
// log: too late for the registration to be refused.
type cancelOnRegistered struct{ cancel func() }

func (c cancelOnRegistered) SaveAuditEvent(e audit.AuditEvent) error {
	if e.EventType == audit.EventAgentRegistered {
		c.cancel()
	}
	return nil
}

func TestTaskCancel_StopsAnAgentThatWasJustRegistering(t *testing.T) {
	b := newBroker(t)
	appID := b.app(t, "midway")
	b.ids = identity.NewIdSvc(b.st, b.tkn, "test.local", audit.NewAuditLog(cancelOnRegistered{func() {
		b.cancelTask(t, appID, "task")
	}}), "")
	a := b.agent(t, appID)
	for _, phase := range []string{"at once", "after a restart"} {
		if phase == "after a restart" {
			b = b.restart(t)
		}
		if b.valid(t, a) {
			t.Errorf("%s: valid although its task was canceled", phase)
		}
	}
}
