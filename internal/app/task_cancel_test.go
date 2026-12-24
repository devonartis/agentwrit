// SPDX-License-Identifier: LicenseRef-PolyForm-Internal-Use-1.0.0

package app_test

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/devonartis/agentwrit/internal/identity"
	"github.com/devonartis/agentwrit/internal/token"
)

// ADR 033 over the real routes, registration and database: the cancel is the
// operator's POST /v1/revoke, and it is checked again after a restart, when
// the agent records are gone and only the tokens and the saved cancel remain.
// The broker helpers are in removed_app_agents_test.go.

// cancelTask cancels a task of one app the way awrit does, with an operator token.
func (b *broker) cancelTask(t *testing.T, appID, task string) {
	t.Helper()
	if code, _ := b.revoke(t, `{"level":"task","target":"`+task+`","app_id":"`+appID+`"}`); code != http.StatusOK {
		t.Fatalf("cancel task %s of %s: status %d", task, appID, code)
	}
}

// revoke posts the operator's request as it is and gives the status and answer.
func (b *broker) revoke(t *testing.T, body string) (int, string) {
	t.Helper()
	op, err := b.tkn.Issue(token.IssueReq{Sub: "admin", Scope: []string{"admin:revoke:*"}, TTL: 300})
	if err != nil {
		t.Fatal(err)
	}
	r := httptest.NewRequest(http.MethodPost, "/v1/revoke", strings.NewReader(body))
	r.Header.Set("Authorization", "Bearer "+op.AccessToken)
	rec := httptest.NewRecorder()
	b.h.ServeHTTP(rec, r)
	return rec.Code, rec.Body.String()
}

// handOn delegates and gives the receiver with the token it was handed.
func (b *broker) handOn(t *testing.T, from, to agent) agent {
	t.Helper()
	to.tok = must(t, "delegate")(b.delegate(t, from, to.id))
	return to
}

// refusedHandOn checks the 403 a giver gets and that no token comes with it.
func (b *broker) refusedHandOn(t *testing.T, from, to agent) {
	t.Helper()
	const path = "/v1/delegate"
	rec := b.post(path, `{"delegate_to":"`+to.id+`","scope":["read:data:*"]}`, from.tok, b.proof(from, path))
	var out struct {
		Detail      string `json:"detail"`
		ErrorCode   string `json:"error_code"`
		AccessToken string `json:"access_token"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatal(err)
	}
	const want = "the receiving agent, its task or the access being handed on has been revoked"
	if rec.Code != http.StatusForbidden || out.ErrorCode != "forbidden" || out.Detail != want || out.AccessToken != "" {
		t.Errorf("hand on to %s: status %d, code %q, detail %q, token given %v; want 403 forbidden %q and no token",
			to.id, rec.Code, out.ErrorCode, out.Detail, out.AccessToken != "", want)
	}
}

// refusedSignUp checks that no agent of the app can sign up on the task.
func (b *broker) refusedSignUp(t *testing.T, appID, task string) {
	t.Helper()
	if _, err := b.signUp(t, appID, task); !errors.Is(err, identity.ErrLaunchRevoked) {
		t.Errorf("sign-up on %s of %q: err = %v, want ErrLaunchRevoked", task, appID, err)
	}
}

func TestTaskCancel_StopsHandedOnAccess(t *testing.T) {
	b := newBroker(t)
	appID := b.app(t, "crew")
	lead, helper := b.agentOn(t, appID, "task-a"), b.agentOn(t, appID, "task-b")
	reviewer, backup := b.agentOn(t, appID, "task-c"), b.agentOn(t, appID, "task-d")
	helper2 := b.agentOn(t, appID, "task-b")
	leadToHelper := b.handOn(t, lead, helper)
	helperToReviewer := b.handOn(t, leadToHelper, reviewer)
	leadToBackup := b.handOn(t, lead, backup)

	holders := []struct {
		name    string
		a       agent
		stopped bool
	}{
		{"helper, own token", helper, true},
		{"second agent of the canceled task", helper2, true},
		{"helper, what the lead handed it", leadToHelper, true},
		{"reviewer, what the helper passed on", helperToReviewer, true},
		{"lead, own token", lead, false},
		{"reviewer, own token", reviewer, false},
		{"backup, own token", backup, false},
		{"backup, what the lead handed it", leadToBackup, false},
	}
	for _, h := range holders {
		if !b.valid(t, h.a) {
			t.Fatalf("before the cancel, %s: not valid", h.name)
		}
	}

	b.cancelTask(t, appID, "task-b")

	for _, phase := range []string{"at once", "after a restart"} {
		if phase == "after a restart" {
			b = b.restart(t)
		}
		for _, h := range holders {
			t.Run(phase+"/"+h.name, func(t *testing.T) {
				if got := b.valid(t, h.a); got == h.stopped {
					t.Errorf("valid = %v, want %v", got, !h.stopped)
				}
				if !h.stopped {
					return
				}
				if code, _ := b.renew(t, h.a); code != http.StatusUnauthorized {
					t.Errorf("renew = %d, want 401", code)
				}
				if code, _ := b.delegate(t, h.a, backup.id); code != http.StatusUnauthorized {
					t.Errorf("delegate = %d, want 401", code)
				}
			})
		}
		t.Run(phase+"/nobody hands access to the canceled task", func(t *testing.T) {
			// Registered now: the broker forgets its agents at a restart, and
			// a giver or receiver without a record is refused for that reason.
			giver, free := b.agentOn(t, appID, "task-a"), b.agentOn(t, appID, "task-c")
			if phase == "at once" {
				b.refusedHandOn(t, giver, helper2)
			}
			b.refusedSignUp(t, appID, "task-b")
			if got := b.handOn(t, giver, free); !b.valid(t, got) {
				t.Error("the giver cannot hand the work to an agent of another task")
			}
		})
	}

	// The giver's task, canceled after the restart, for a token from before it.
	b.cancelTask(t, appID, "task-a")
	if b.valid(t, leadToBackup) || b.valid(t, lead) {
		t.Error("the giver's task is canceled, but its token or what it handed on still works")
	}
	if !b.valid(t, backup) {
		t.Error("the receiver's own token must keep working when the giver's task is canceled")
	}
}
