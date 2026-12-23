// SPDX-License-Identifier: LicenseRef-PolyForm-Internal-Use-1.0.0

package handler

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"github.com/devonartis/agentwrit/internal/audit"
	"github.com/devonartis/agentwrit/internal/revoke"
	"github.com/devonartis/agentwrit/internal/store"
	"github.com/devonartis/agentwrit/internal/token"
)

// noLookup fails the test when the broker looks an app up although the cancel
// is not a task's: that would only delay an emergency cancel.
type noLookup struct{ t *testing.T }

func (n noLookup) GetAppByID(appID string) (*store.AppRecord, error) {
	n.t.Errorf("app %q was looked up", appID)
	return nil, store.ErrAppNotFound
}

// knownApps knows these apps, by status. broken makes every lookup fail the way
// a database held by another program does.
type knownApps struct {
	status map[string]string
	broken bool
}

func (k knownApps) GetAppByID(appID string) (*store.AppRecord, error) {
	if k.broken {
		return nil, errors.New("look up app: database is locked (5) (SQLITE_BUSY) /data/data.db")
	}
	if status, ok := k.status[appID]; ok {
		return &store.AppRecord{AppID: appID, Status: status}, nil
	}
	return nil, fmt.Errorf("get app: %w", store.ErrAppNotFound)
}

// ADR 031: a task cancel says whose task it is. A request that leaves the app
// out, or names one where it means nothing, is refused with a sentence that
// tells the operator what to change, and nothing is canceled.
func TestRevokeHdl_TaskNamesTheApp(t *testing.T) {
	const missing = "app_id is required for level task: name the app whose task to revoke"
	const misplaced = "app_id is only for level task; remove it to revoke at this level"
	const unknown = "app not found; nothing was revoked"
	known := map[string]string{"app-a": "active", "app-gone": "inactive"}
	tests := []struct {
		name   string
		body   string
		broken bool
		status int
		detail string // of a refusal
		saved  string // of a cancel that was accepted
	}{
		{name: "task with its app", body: `{"level":"task","target":"task-b","app_id":"app-a"}`, status: 200, saved: "task/app-a/task-b"},
		{name: "removed app", body: `{"level":"task","target":"task-b","app_id":"app-gone"}`, status: 200, saved: "task/app-gone/task-b"},
		{name: "the app cannot be looked up", body: `{"level":"task","target":"task-b","app_id":"app-a"}`, broken: true, status: 200, saved: "task/app-a/task-b"},
		{name: "no app", body: `{"level":"task","target":"task-b"}`, status: 400, detail: missing},
		{name: "empty app", body: `{"level":"task","target":"task-b","app_id":""}`, status: 400, detail: missing},
		{name: "no app, joined by the caller", body: `{"level":"task","target":"app-a/task-b"}`, status: 400, detail: missing},
		{name: "no app, and the database is held", body: `{"level":"task","target":"task-b"}`, broken: true, status: 400, detail: missing},
		{name: "app not known", body: `{"level":"task","target":"task-b","app_id":"app-A"}`, status: 404, detail: unknown},
		{name: "app name instead of its ID", body: `{"level":"task","target":"task-b","app_id":"a"}`, status: 404, detail: unknown},
		{name: "app is not text", body: `{"level":"task","target":"task-b","app_id":["app-a"]}`, status: 400, detail: "malformed JSON body"},
		{name: "no task", body: `{"level":"task","app_id":"app-a"}`, status: 400, detail: "level and target are required"},
		{name: "app on level token", body: `{"level":"token","target":"x","app_id":"app-a"}`, status: 400, detail: misplaced},
		{name: "app on level agent", body: `{"level":"agent","target":"x","app_id":"app-a"}`, status: 400, detail: misplaced},
		{name: "app on level chain", body: `{"level":"chain","target":"x","app_id":"app-a"}`, status: 400, detail: misplaced},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			saves, auditLog := &flakyRevStore{}, audit.NewAuditLog(nil)
			hdl := NewRevokeHdl(revoke.NewRevSvc(saves), auditLog, knownApps{status: known, broken: tc.broken})

			rec := postRevokeBody(t, hdl, tc.body)

			var out map[string]any
			if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
				t.Fatal(err)
			}
			if rec.Code != tc.status {
				t.Fatalf("status = %d, want %d; body %s", rec.Code, tc.status, rec.Body.String())
			}
			if tc.saved != "" {
				if !slices.Equal(saves.saved, []string{tc.saved}) {
					t.Errorf("saved %v, want [%s]", saves.saved, tc.saved)
				}
				if app := strings.Split(tc.saved, "/")[1]; out["app_id"] != app || out["target"] != "task-b" || out["revoked"] != true {
					t.Errorf("answer = %v, want target task-b and app_id %s", out, app)
				}
				return
			}
			if out["detail"] != tc.detail {
				t.Errorf("detail = %q, want %q", out["detail"], tc.detail)
			}
			if len(saves.saved) != 0 || hasAuditEvent(auditLog, audit.EventTokenRevoked) {
				t.Errorf("refused, but saved %v, audit entry %v", saves.saved, hasAuditEvent(auditLog, audit.EventTokenRevoked))
			}
		})
	}
}

// The record names the app too, set apart like every value a caller sends. The
// app can be any text when it could not be looked up.
func TestRevokeHdl_AuditNamesTheApp(t *testing.T) {
	tests := []struct {
		name, body, want string
		broken           bool
	}{
		{name: "task", body: `{"level":"task","target":"task-b","app_id":"app-a"}`, want: "revoked at level=task target=task-b app_id=app-a"},
		{name: "crafted app", body: `{"level":"task","target":"task-b","app_id":"x outcome=denied"}`, broken: true,
			want: `revoked at level=task target=task-b app_id="x outcome=denied"`},
		{name: "another level reads as before", body: `{"level":"agent","target":"x"}`, want: "revoked at level=agent target=x"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			auditLog := audit.NewAuditLog(nil)
			hdl := NewRevokeHdl(revoke.NewRevSvc(&flakyRevStore{}), auditLog, knownApps{status: map[string]string{"app-a": "active"}, broken: tc.broken})
			if rec := postRevokeBody(t, hdl, tc.body); rec.Code != http.StatusOK {
				t.Fatalf("status = %d", rec.Code)
			}
			if ev := auditLog.Events(); len(ev) != 1 || ev[0].Detail != tc.want {
				t.Errorf("audit = %+v, want one entry saying %q", ev, tc.want)
			}
		})
	}
}

// Whoever reads the answer of another level gets exactly what they got before.
func TestRevokeHdl_OtherLevelsAnswerAsBefore(t *testing.T) {
	for _, level := range []string{"token", "agent", "chain"} {
		hdl := NewRevokeHdl(revoke.NewRevSvc(&flakyRevStore{}), nil, noLookup{t})
		want := `{"revoked":true,"level":"` + level + `","target":"x","count":1}`
		if got := strings.TrimSpace(postRevoke(t, hdl, level, "x").Body.String()); got != want {
			t.Errorf("level %s: answer %s, want %s", level, got, want)
		}
	}
}

// waitingApps answers a lookup only when it is told to, like a busy database.
type waitingApps struct {
	asked  chan struct{}
	answer chan error
}

func (w waitingApps) GetAppByID(appID string) (*store.AppRecord, error) {
	close(w.asked)
	if err := <-w.answer; err != nil {
		return nil, err
	}
	return &store.AppRecord{AppID: appID, Status: "active"}, nil
}

// An app that keeps the database busy must not hold off its own cancel, so its
// agents are refused before the lookup has an answer. A token that names no app
// waits for that answer: a mistyped app must not stop it.
func TestRevokeHdl_TaskStopsBeforeTheLookupAnswers(t *testing.T) {
	tests := []struct {
		name        string
		answer      error
		status      int
		stopUnnamed bool
	}{
		{"app exists", nil, http.StatusOK, true},
		{"lookup fails", errors.New("wait for database: timed out"), http.StatusOK, true},
		{"app not known", store.ErrAppNotFound, http.StatusNotFound, false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			saves := &flakyRevStore{}
			revSvc := revoke.NewRevSvc(saves)
			apps := waitingApps{asked: make(chan struct{}), answer: make(chan error, 1)}
			hdl := NewRevokeHdl(revSvc, nil, apps)
			refused := func(app string) bool {
				return revSvc.IsRevoked(&token.TknClaims{Jti: "j", Sub: "agent", TaskId: "task-b", AppId: app})
			}
			done := make(chan *httptest.ResponseRecorder, 1)
			go func() { done <- postRevokeBody(t, hdl, `{"level":"task","target":"task-b","app_id":"app-a"}`) }()

			select {
			case <-apps.asked:
			case rec := <-done:
				t.Fatalf("answered %d without looking the app up", rec.Code)
			}
			if !refused("app-a") {
				t.Error("the app's agent still works while the lookup waits")
			}
			if refused("app-b") || refused("") {
				t.Error("a token that does not name the app is refused before the app is known to exist")
			}
			apps.answer <- tc.answer

			if rec := <-done; rec.Code != tc.status {
				t.Errorf("status = %d, want %d", rec.Code, tc.status)
			}
			if got := refused(""); got != tc.stopUnnamed {
				t.Errorf("afterwards, token that names no app: refused = %v, want %v", got, tc.stopUnnamed)
			}
			if refused("app-b") {
				t.Error("afterwards, another app's agent is refused")
			}
			if saved := len(saves.saved) == 1; saved != tc.stopUnnamed {
				t.Errorf("saved %v", saves.saved)
			}
		})
	}
}

// A database that is held by another program fails the lookup and the save. The
// operator still gets the one answer that says to retry.
func TestRevokeHdl_TaskSaveFails_503(t *testing.T) {
	auditLog := audit.NewAuditLog(nil)
	hdl := NewRevokeHdl(revoke.NewRevSvc(&flakyRevStore{fail: true}), auditLog, knownApps{broken: true})

	requireNotSaved503(t, postRevokeBody(t, hdl, `{"level":"task","target":"task-b","app_id":"app-a"}`))

	if hasAuditEvent(auditLog, audit.EventTokenRevoked) {
		t.Error("a token_revoked entry was written for a cancel that was not saved")
	}
}
