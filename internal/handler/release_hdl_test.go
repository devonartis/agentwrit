// SPDX-License-Identifier: LicenseRef-PolyForm-Internal-Use-1.0.0

package handler

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/devonartis/agentwrit/internal/audit"
	"github.com/devonartis/agentwrit/internal/authz"
	"github.com/devonartis/agentwrit/internal/revoke"
	"github.com/devonartis/agentwrit/internal/store"
	"github.com/devonartis/agentwrit/internal/token"
)

// nopRevStoreInternal is a no-op RevocationStore for internal handler tests.
type nopRevStoreInternal struct{}

func (nopRevStoreInternal) SaveRevocation(_, _ string) error { return nil }

// testKeyProof is a real key-proof checker (P0-2). The tokens in these tests
// carry no cnf, so it is never asked for a proof; it is here so the handler
// is built as main.go builds it.
func testKeyProof() KeyProof {
	return authz.NewKeyProofChecker(store.NewSqlStore(), nil, time.Now, nil)
}

func TestReleaseHdl_ReleasesOwnToken(t *testing.T) {
	revSvc := revoke.NewRevSvc(nopRevStoreInternal{})
	auditLog := audit.NewAuditLog(nil)
	hdl := NewReleaseHdl(revSvc, auditLog, testKeyProof())

	claims := &token.TknClaims{
		Jti: "jti-release-me", Sub: "agent-1",
		TaskId: "task-1", OrchId: "orch-1",
	}
	ctx := authz.ContextWithClaims(t.Context(), claims)
	req := httptest.NewRequest("POST", "/v1/token/release", nil).WithContext(ctx)
	rec := httptest.NewRecorder()

	hdl.ServeHTTP(rec, req)

	if rec.Code != http.StatusNoContent {
		t.Fatalf("expected 204, got %d", rec.Code)
	}

	// Verify token is now revoked
	if !revSvc.IsRevoked(claims) {
		t.Fatal("token should be revoked after release")
	}
}

func TestReleaseHdl_DoubleReleaseIdempotent(t *testing.T) {
	revSvc := revoke.NewRevSvc(nopRevStoreInternal{})
	auditLog := audit.NewAuditLog(nil)
	hdl := NewReleaseHdl(revSvc, auditLog, testKeyProof())

	claims := &token.TknClaims{
		Jti: "jti-double", Sub: "agent-1",
	}
	ctx := authz.ContextWithClaims(t.Context(), claims)

	// First release
	req1 := httptest.NewRequest("POST", "/v1/token/release", nil).WithContext(ctx)
	rec1 := httptest.NewRecorder()
	hdl.ServeHTTP(rec1, req1)
	if rec1.Code != http.StatusNoContent {
		t.Fatalf("first release: expected 204, got %d", rec1.Code)
	}

	// Second release — should also succeed
	req2 := httptest.NewRequest("POST", "/v1/token/release", nil).WithContext(ctx)
	rec2 := httptest.NewRecorder()
	hdl.ServeHTTP(rec2, req2)
	if rec2.Code != http.StatusNoContent {
		t.Fatalf("second release: expected 204, got %d", rec2.Code)
	}
}

// Two releases of one token can both pass the token check. The second is done
// too (204), but only once its own save worked: if the entry that is already
// there came from an operator's cancel that was not saved, "done" would be
// undone by a restart.
func TestReleaseHdl_AlreadyCanceled(t *testing.T) {
	store := &flakyRevStore{fail: true}
	revSvc := revoke.NewRevSvc(store)
	hdl := NewReleaseHdl(revSvc, audit.NewAuditLog(nil), testKeyProof())
	claims := &token.TknClaims{Jti: "jti-both", Sub: "agent-1"}
	if _, err := revSvc.Revoke("token", claims.Jti); err == nil {
		t.Fatal("setup: the operator's cancel should not be saved")
	}

	requireNotSaved503(t, postRelease(hdl, claims))
	store.fail = false
	if rec := postRelease(hdl, claims); rec.Code != http.StatusNoContent {
		t.Errorf("release = %d, want 204", rec.Code)
	}
}

func TestReleaseHdl_NoClaims401(t *testing.T) {
	revSvc := revoke.NewRevSvc(nopRevStoreInternal{})
	hdl := NewReleaseHdl(revSvc, nil, testKeyProof())

	req := httptest.NewRequest("POST", "/v1/token/release", nil)
	rec := httptest.NewRecorder()
	hdl.ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", rec.Code)
	}
}

func TestReleaseHdl_AuditEventRecorded(t *testing.T) {
	revSvc := revoke.NewRevSvc(nopRevStoreInternal{})
	auditLog := audit.NewAuditLog(nil)
	hdl := NewReleaseHdl(revSvc, auditLog, testKeyProof())

	claims := &token.TknClaims{
		Jti: "jti-audit-check", Sub: "agent-2",
		TaskId: "task-2", OrchId: "orch-2",
	}
	ctx := authz.ContextWithClaims(t.Context(), claims)
	req := httptest.NewRequest("POST", "/v1/token/release", nil).WithContext(ctx)
	rec := httptest.NewRecorder()

	hdl.ServeHTTP(rec, req)

	if rec.Code != http.StatusNoContent {
		t.Fatalf("expected 204, got %d", rec.Code)
	}

	// Verify audit event
	events := auditLog.Events()
	found := false
	for _, e := range events {
		if e.EventType == audit.EventTokenReleased && e.AgentID == "agent-2" {
			found = true
			break
		}
	}
	if !found {
		t.Fatal("expected token_released audit event for agent-2")
	}
}

func postRelease(hdl *ReleaseHdl, claims *token.TknClaims) *httptest.ResponseRecorder {
	ctx := authz.ContextWithClaims(context.Background(), claims)
	req := httptest.NewRequest("POST", "/v1/token/release", nil).WithContext(ctx)
	rec := httptest.NewRecorder()
	hdl.ServeHTTP(rec, req)
	return rec
}

// A release that cannot be saved must not say "done" (204): the agent would
// walk away believing its token is dead (D2, D3).
func TestReleaseHdl_SaveFails_503(t *testing.T) {
	store := &flakyRevStore{fail: true}
	hdl := NewReleaseHdl(revoke.NewRevSvc(store), audit.NewAuditLog(nil), testKeyProof())

	rec := postRelease(hdl, &token.TknClaims{Jti: "jti-r1", Sub: "agent-1"})

	requireNotSaved503(t, rec)
}

func TestReleaseHdl_SaveFails_TokenStaysValid(t *testing.T) {
	store := &flakyRevStore{fail: true}
	revSvc := revoke.NewRevSvc(store)
	hdl := NewReleaseHdl(revSvc, audit.NewAuditLog(nil), testKeyProof())
	claims := &token.TknClaims{Jti: "jti-r2", Sub: "agent-1"}

	postRelease(hdl, claims)

	if revSvc.IsRevoked(claims) {
		t.Fatal("token must stay valid when its release could not be saved, so the agent can retry (D2)")
	}
}

func TestReleaseHdl_SaveFails_NoReleasedAudit(t *testing.T) {
	store := &flakyRevStore{fail: true}
	auditLog := audit.NewAuditLog(nil)
	hdl := NewReleaseHdl(revoke.NewRevSvc(store), auditLog, testKeyProof())

	postRelease(hdl, &token.TknClaims{Jti: "jti-r3", Sub: "agent-1"})

	if hasAuditEvent(auditLog, audit.EventTokenReleased) {
		t.Fatal("a token_released entry was written for a release that was not saved")
	}
}

func TestReleaseHdl_RetryAfterRecovery_204(t *testing.T) {
	store := &flakyRevStore{fail: true}
	revSvc := revoke.NewRevSvc(store)
	auditLog := audit.NewAuditLog(nil)
	hdl := NewReleaseHdl(revSvc, auditLog, testKeyProof())
	claims := &token.TknClaims{Jti: "jti-r4", Sub: "agent-1"}

	postRelease(hdl, claims)
	store.fail = false
	rec := postRelease(hdl, claims)

	if rec.Code != http.StatusNoContent {
		t.Fatalf("retry status = %d, want 204", rec.Code)
	}
	if !revSvc.IsRevoked(claims) {
		t.Error("token should be revoked after the retry")
	}
	if n := countAuditEvents(auditLog, audit.EventTokenReleased); n != 1 {
		t.Errorf("token_released entries = %d, want 1", n)
	}
}
