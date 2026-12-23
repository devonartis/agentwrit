// SPDX-License-Identifier: LicenseRef-PolyForm-Internal-Use-1.0.0

package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/devonartis/agentwrit/internal/audit"
	"github.com/devonartis/agentwrit/internal/authz"
	"github.com/devonartis/agentwrit/internal/revoke"
	"github.com/devonartis/agentwrit/internal/token"
)

// flakyRevStore is a RevocationStore whose save fails on demand, with the same
// kind of message a locked SQLite database gives. The message deliberately
// holds a file path so tests can prove it never reaches a caller.
type flakyRevStore struct {
	fail  bool
	saved []string
}

func (f *flakyRevStore) SaveRevocation(level, target string) error {
	if f.fail {
		return errors.New("save revocation " + level + "/" + target + ": database is locked (5) (SQLITE_BUSY) /data/data.db")
	}
	f.saved = append(f.saved, level+"/"+target)
	return nil
}

const notSavedDetail = "cancellation was not saved; retry"

// hasAuditEvent reports whether the log holds an event of the given type.
func hasAuditEvent(l *audit.AuditLog, eventType string) bool {
	for _, e := range l.Events() {
		if e.EventType == eventType {
			return true
		}
	}
	return false
}

func countAuditEvents(l *audit.AuditLog, eventType string) int {
	n := 0
	for _, e := range l.Events() {
		if e.EventType == eventType {
			n++
		}
	}
	return n
}

// requireNotSaved503 checks the one answer every route must give when the
// cancellation could not be saved: 503, problem+json, the agreed wording, and
// nothing from the store's own error.
func requireNotSaved503(t *testing.T, rec *httptest.ResponseRecorder) {
	t.Helper()
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("status = %d, want 503; body %s", rec.Code, rec.Body.String())
	}
	if ct := rec.Header().Get("Content-Type"); ct != "application/problem+json" {
		t.Errorf("content type = %q, want application/problem+json", ct)
	}
	var p struct {
		Type   string `json:"type"`
		Detail string `json:"detail"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &p); err != nil {
		t.Fatalf("body is not JSON: %v", err)
	}
	if !strings.HasSuffix(p.Type, "service_unavailable") {
		t.Errorf("type = %q, want it to end service_unavailable", p.Type)
	}
	if p.Detail != notSavedDetail {
		t.Errorf("detail = %q, want %q", p.Detail, notSavedDetail)
	}
	body := strings.ToLower(rec.Body.String())
	for _, leak := range []string{"locked", "sqlite", "/data", "database", "revoked"} {
		if strings.Contains(body, leak) {
			t.Errorf("answer contains %q: %s", leak, rec.Body.String())
		}
	}
}

func postRevoke(t *testing.T, hdl *RevokeHdl, level, target string) *httptest.ResponseRecorder {
	t.Helper()
	return postRevokeBody(t, hdl, `{"level":"`+level+`","target":"`+target+`"}`)
}

func postRevokeBody(t *testing.T, hdl *RevokeHdl, body string) *httptest.ResponseRecorder {
	t.Helper()
	claims := &token.TknClaims{Sub: "admin", Jti: "admin-jti"}
	ctx := authz.ContextWithClaims(t.Context(), claims)
	req := httptest.NewRequest("POST", "/v1/revoke", strings.NewReader(body)).WithContext(ctx)
	rec := httptest.NewRecorder()
	hdl.ServeHTTP(rec, req)
	return rec
}

func TestRevokeHdl_SaveFails_503(t *testing.T) {
	store := &flakyRevStore{fail: true}
	auditLog := audit.NewAuditLog(nil)
	hdl := NewRevokeHdl(revoke.NewRevSvc(store), auditLog, noLookup{t})

	rec := postRevoke(t, hdl, "token", "jti-1")

	requireNotSaved503(t, rec)
}

func TestRevokeHdl_SaveFails_NoSuccessAudit(t *testing.T) {
	store := &flakyRevStore{fail: true}
	auditLog := audit.NewAuditLog(nil)
	hdl := NewRevokeHdl(revoke.NewRevSvc(store), auditLog, noLookup{t})

	postRevoke(t, hdl, "token", "jti-1")

	if hasAuditEvent(auditLog, audit.EventTokenRevoked) {
		t.Fatal("a token_revoked entry was written for a cancel that was not saved")
	}
}

func TestRevokeHdl_SaveFails_TokenBlockedInMemory(t *testing.T) {
	store := &flakyRevStore{fail: true}
	revSvc := revoke.NewRevSvc(store)
	hdl := NewRevokeHdl(revSvc, audit.NewAuditLog(nil), noLookup{t})

	postRevoke(t, hdl, "token", "jti-1")

	if !revSvc.IsRevoked(&token.TknClaims{Jti: "jti-1"}) {
		t.Fatal("token should stay blocked in memory until the broker restarts (D1)")
	}
}

func TestRevokeHdl_RetryAfterRecovery_200(t *testing.T) {
	store := &flakyRevStore{fail: true}
	auditLog := audit.NewAuditLog(nil)
	hdl := NewRevokeHdl(revoke.NewRevSvc(store), auditLog, noLookup{t})

	postRevoke(t, hdl, "token", "jti-1")
	store.fail = false
	rec := postRevoke(t, hdl, "token", "jti-1")

	if rec.Code != http.StatusOK {
		t.Fatalf("retry status = %d, want 200; body %s", rec.Code, rec.Body.String())
	}
	if len(store.saved) != 1 || store.saved[0] != "token/jti-1" {
		t.Fatalf("store holds %v, want [token/jti-1]", store.saved)
	}
	if n := countAuditEvents(auditLog, audit.EventTokenRevoked); n != 1 {
		t.Fatalf("token_revoked entries = %d, want 1", n)
	}
}
