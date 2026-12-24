// SPDX-License-Identifier: LicenseRef-PolyForm-Internal-Use-1.0.0

package authz

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/devonartis/agentwrit/internal/audit"
	"github.com/devonartis/agentwrit/internal/token"
)

type mockVerifier struct {
	claims *token.TknClaims
	err    error
}

func (m *mockVerifier) Verify(tokenStr string) (*token.TknClaims, error) {
	return m.claims, m.err
}

var okHandler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
})

func TestWrap_MissingAuthHeader_AuditsEvent(t *testing.T) {
	al := audit.NewAuditLog(nil)
	mw := NewValMw(&mockVerifier{}, al, "")

	req := httptest.NewRequest("GET", "/test/path", nil)
	rec := httptest.NewRecorder()
	mw.Wrap(okHandler).ServeHTTP(rec, req)

	if rec.Code != 401 {
		t.Fatalf("expected 401, got %d", rec.Code)
	}
	events := al.Events()
	if len(events) != 1 {
		t.Fatalf("expected 1 audit event, got %d", len(events))
	}
	if events[0].EventType != audit.EventTokenAuthFailed {
		t.Errorf("expected event_type=%s, got %s", audit.EventTokenAuthFailed, events[0].EventType)
	}
	if !strings.Contains(events[0].Detail, "/test/path") {
		t.Errorf("expected detail to contain request path, got %s", events[0].Detail)
	}
}

func TestWrap_InvalidScheme_AuditsEvent(t *testing.T) {
	al := audit.NewAuditLog(nil)
	mw := NewValMw(&mockVerifier{}, al, "")

	req := httptest.NewRequest("GET", "/test/path", nil)
	req.Header.Set("Authorization", "Basic dXNlcjpwYXNz")
	rec := httptest.NewRecorder()
	mw.Wrap(okHandler).ServeHTTP(rec, req)

	if rec.Code != 401 {
		t.Fatalf("expected 401, got %d", rec.Code)
	}
	events := al.Events()
	if len(events) != 1 {
		t.Fatalf("expected 1 audit event, got %d", len(events))
	}
	if events[0].EventType != audit.EventTokenAuthFailed {
		t.Errorf("expected event_type=%s, got %s", audit.EventTokenAuthFailed, events[0].EventType)
	}
}

func TestWrap_VerificationFailed_AuditsEvent(t *testing.T) {
	al := audit.NewAuditLog(nil)
	mw := NewValMw(&mockVerifier{err: token.ErrInvalidToken}, al, "")

	req := httptest.NewRequest("GET", "/test/path", nil)
	req.Header.Set("Authorization", "Bearer bad-token")
	rec := httptest.NewRecorder()
	mw.Wrap(okHandler).ServeHTTP(rec, req)

	if rec.Code != 401 {
		t.Fatalf("expected 401, got %d", rec.Code)
	}
	events := al.Events()
	if len(events) != 1 {
		t.Fatalf("expected 1 audit event, got %d", len(events))
	}
	if !strings.Contains(events[0].Detail, "token verification failed") {
		t.Errorf("expected detail to contain error reason, got %s", events[0].Detail)
	}
}

func TestWrap_RevokedToken_AuditsEvent(t *testing.T) {
	al := audit.NewAuditLog(nil)
	revoked := &token.RevokedError{Sub: "spiffe://test/agent/o/t/a1", TaskId: "task-1", OrchId: "orch-1", Jti: "0a1b"}
	mw := NewValMw(&mockVerifier{err: revoked}, al, "")

	req := httptest.NewRequest("GET", "/test/path", nil)
	req.Header.Set("Authorization", "Bearer valid-but-revoked")
	rec := httptest.NewRecorder()
	mw.Wrap(okHandler).ServeHTTP(rec, req)

	if rec.Code != 401 {
		t.Fatalf("expected 401, got %d", rec.Code)
	}
	if strings.Contains(strings.ToLower(rec.Body.String()), "revoked") {
		t.Errorf("the answer tells the holder the token was revoked: %s", rec.Body.String())
	}
	events := al.Events()
	if len(events) != 1 {
		t.Fatalf("expected 1 audit event, got %d", len(events))
	}
	e := events[0]
	if e.EventType != audit.EventTokenRevokedAccess || e.AgentID != revoked.Sub || e.TaskID != "task-1" ||
		e.OrchID != "orch-1" || e.Outcome != "denied" || e.Resource != "/test/path" ||
		e.Detail != "revoked token used | path=/test/path | jti=0a1b" {
		t.Errorf("event = %+v", e)
	}
}

// The task search reads the list only at the end of the detail (package audit), so
// that a request path cannot pose as one. Anything added to this entry goes
// before the list; put after it, every canceled task becomes unfindable.
func TestRefuseRevoked_CanceledTasksStayLast(t *testing.T) {
	al := audit.NewAuditLog(nil)
	revoked := &token.RevokedError{Sub: "spiffe://test/agent/o/task-b/a1", TaskId: "task-a", Jti: "0a1b", CanceledTasks: []string{"task-b", "task-c"}}
	RefuseRevoked(httptest.NewRecorder(), httptest.NewRequest("GET", "/test/path", nil), al, revoked)

	if d := al.Events()[0].Detail; d != "revoked token used | path=/test/path | jti=0a1b | canceled_tasks=[task-b task-c]" {
		t.Errorf("detail = %q, want path, jti and the canceled tasks last", d)
	}
	for _, task := range []string{"task-a", "task-b", "task-c"} {
		if _, total := al.Query(audit.QueryFilters{TaskID: task}); total != 1 {
			t.Errorf("search by %s finds %d entries, want 1", task, total)
		}
	}
}

func TestWrap_NilAuditLog_DoesNotPanic(t *testing.T) {
	mw := NewValMw(&mockVerifier{err: token.ErrInvalidToken}, nil, "")

	req := httptest.NewRequest("GET", "/test/path", nil)
	req.Header.Set("Authorization", "Bearer bad-token")
	rec := httptest.NewRecorder()
	mw.Wrap(okHandler).ServeHTTP(rec, req)

	if rec.Code != 401 {
		t.Fatalf("expected 401, got %d", rec.Code)
	}
}

func TestWrap_ValidToken_NoAuditEvent(t *testing.T) {
	al := audit.NewAuditLog(nil)
	claims := &token.TknClaims{Sub: "agent-1", Scope: []string{"read:data:*"}}
	mw := NewValMw(&mockVerifier{claims: claims}, al, "")

	req := httptest.NewRequest("GET", "/test/path", nil)
	req.Header.Set("Authorization", "Bearer good-token")
	rec := httptest.NewRecorder()
	mw.Wrap(okHandler).ServeHTTP(rec, req)

	if rec.Code != 200 {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	if len(al.Events()) != 0 {
		t.Errorf("expected 0 audit events for valid request, got %d", len(al.Events()))
	}
}

func TestRequireScope_InsufficientScope_AuditsEvent(t *testing.T) {
	al := audit.NewAuditLog(nil)
	claims := &token.TknClaims{
		Sub:    "spiffe://test/agent/o/t/a1",
		TaskId: "task-1",
		OrchId: "orch-1",
		Scope:  []string{"read:data:*"},
	}
	mw := NewValMw(&mockVerifier{claims: claims}, al, "")
	handler := mw.Wrap(mw.RequireScope("write:data:*", okHandler))

	req := httptest.NewRequest("GET", "/test/path", nil)
	req.Header.Set("Authorization", "Bearer good-token")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != 403 {
		t.Fatalf("expected 403, got %d", rec.Code)
	}
	events := al.Events()
	if len(events) != 1 {
		t.Fatalf("expected 1 audit event, got %d", len(events))
	}
	if events[0].EventType != audit.EventScopeViolation {
		t.Errorf("expected event_type=%s, got %s", audit.EventScopeViolation, events[0].EventType)
	}
	if !strings.Contains(events[0].Detail, "write:data:*") {
		t.Errorf("expected detail to contain required scope, got %s", events[0].Detail)
	}
}

func TestRequireScope_SufficientScope_NoAuditEvent(t *testing.T) {
	al := audit.NewAuditLog(nil)
	claims := &token.TknClaims{Sub: "agent-1", Scope: []string{"read:data:*", "write:data:*"}}
	mw := NewValMw(&mockVerifier{claims: claims}, al, "")
	handler := mw.Wrap(mw.RequireScope("read:data:*", okHandler))

	req := httptest.NewRequest("GET", "/test/path", nil)
	req.Header.Set("Authorization", "Bearer good-token")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != 200 {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	if len(al.Events()) != 0 {
		t.Errorf("expected 0 audit events, got %d", len(al.Events()))
	}
}

func TestRequireScope_NilAuditLog_DoesNotPanic(t *testing.T) {
	claims := &token.TknClaims{Sub: "agent-1", Scope: []string{"read:data:*"}}
	mw := NewValMw(&mockVerifier{claims: claims}, nil, "")
	handler := mw.Wrap(mw.RequireScope("write:data:*", okHandler))

	req := httptest.NewRequest("GET", "/test/path", nil)
	req.Header.Set("Authorization", "Bearer good-token")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != 403 {
		t.Fatalf("expected 403, got %d", rec.Code)
	}
}

func TestWrap_AudienceRejectsWrongAud(t *testing.T) {
	claims := &token.TknClaims{
		Iss: "test-issuer", Sub: "agent-1", Jti: "jti-1",
		Exp: 9999999999, Nbf: 0, Iat: 0,
		Scope: []string{"read:data:*"},
		Aud:   []string{"other-service"},
	}
	al := audit.NewAuditLog(nil)
	mw := NewValMw(&mockVerifier{claims: claims}, al, "my-broker")
	handler := mw.Wrap(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Fatal("handler should not be called")
	}))

	req := httptest.NewRequest("GET", "/test", nil)
	req.Header.Set("Authorization", "Bearer fake-token")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != 401 {
		t.Fatalf("expected 401, got %d", rec.Code)
	}
	if e := al.Events(); len(e) != 1 || !strings.HasSuffix(e[0].Detail, " | path=/test | jti=jti-1") {
		t.Errorf("entries %+v, want one that names the token", e)
	}
}

func TestWrap_AudienceAcceptsCorrectAud(t *testing.T) {
	claims := &token.TknClaims{
		Iss: "test-issuer", Sub: "agent-1", Jti: "jti-1",
		Exp: 9999999999, Nbf: 0, Iat: 0,
		Scope: []string{"read:data:*"},
		Aud:   []string{"my-broker"},
	}
	mw := NewValMw(&mockVerifier{claims: claims}, nil, "my-broker")
	called := false
	handler := mw.Wrap(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		called = true
	}))

	req := httptest.NewRequest("GET", "/test", nil)
	req.Header.Set("Authorization", "Bearer fake-token")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if !called {
		t.Fatal("handler should have been called")
	}
}

func TestRequireAnyScope_PassesWhenTokenHasOneOfListedScopes(t *testing.T) {
	al := audit.NewAuditLog(nil)
	claims := &token.TknClaims{Sub: "app:app-1", Scope: []string{"app:launch-tokens:*"}}
	mw := NewValMw(&mockVerifier{claims: claims}, al, "")
	handler := mw.Wrap(mw.RequireAnyScope([]string{"admin:launch-tokens:*", "app:launch-tokens:*"}, okHandler))

	req := httptest.NewRequest("POST", "/v1/test/any-scope", nil)
	req.Header.Set("Authorization", "Bearer good-token")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != 200 {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	if len(al.Events()) != 0 {
		t.Errorf("expected 0 audit events, got %d", len(al.Events()))
	}
}

func TestRequireAnyScope_RejectsWhenTokenHasNone(t *testing.T) {
	al := audit.NewAuditLog(nil)
	claims := &token.TknClaims{
		Sub:    "app-1",
		TaskId: "task-1",
		OrchId: "orch-1",
		Scope:  []string{"app:agents:*"},
	}
	mw := NewValMw(&mockVerifier{claims: claims}, al, "")
	handler := mw.Wrap(mw.RequireAnyScope([]string{"admin:launch-tokens:*", "app:launch-tokens:*"}, okHandler))

	req := httptest.NewRequest("POST", "/v1/test/any-scope", nil)
	req.Header.Set("Authorization", "Bearer good-token")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != 403 {
		t.Fatalf("expected 403, got %d", rec.Code)
	}
	events := al.Events()
	if len(events) != 1 {
		t.Fatalf("expected 1 audit event, got %d", len(events))
	}
	if events[0].EventType != audit.EventScopeViolation {
		t.Errorf("expected event_type=%s, got %s", audit.EventScopeViolation, events[0].EventType)
	}
	if !strings.Contains(events[0].Detail, "admin:launch-tokens:*") {
		t.Errorf("expected detail to contain required scopes, got %s", events[0].Detail)
	}
}

func TestRequireAnyScope_AdminTokenAlsoPasses(t *testing.T) {
	al := audit.NewAuditLog(nil)
	claims := &token.TknClaims{Sub: "admin", Scope: []string{"admin:launch-tokens:*"}}
	mw := NewValMw(&mockVerifier{claims: claims}, al, "")
	handler := mw.Wrap(mw.RequireAnyScope([]string{"admin:launch-tokens:*", "app:launch-tokens:*"}, okHandler))

	req := httptest.NewRequest("POST", "/v1/test/any-scope", nil)
	req.Header.Set("Authorization", "Bearer good-token")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != 200 {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	if len(al.Events()) != 0 {
		t.Errorf("expected 0 audit events, got %d", len(al.Events()))
	}
}

func TestWrap_AudienceSkippedWhenEmpty(t *testing.T) {
	claims := &token.TknClaims{
		Iss: "test-issuer", Sub: "agent-1", Jti: "jti-1",
		Exp: 9999999999, Nbf: 0, Iat: 0,
		Scope: []string{"read:data:*"},
		Aud:   []string{},
	}
	mw := NewValMw(&mockVerifier{claims: claims}, nil, "")
	called := false
	handler := mw.Wrap(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		called = true
	}))

	req := httptest.NewRequest("GET", "/test", nil)
	req.Header.Set("Authorization", "Bearer fake-token")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if !called {
		t.Fatal("handler should have been called when audience is empty")
	}
}

// TestRequireScope_CallerKind pins P0-6 D2: a route guarded by an operator
// (admin:) permission opens only for the operator, a route guarded by an app
// (app:) permission only for an app. Holding the permission is not enough, so
// a token issued before P0-6 to an agent with such a permission is useless.
func TestRequireScope_CallerKind(t *testing.T) {
	const agent = "spiffe://test.local/agent/o/t/a1"
	cases := []struct {
		name     string
		sub      string
		held     []string
		required string
		wantCode int
	}{
		{"agent holding admin:revoke:*", agent, []string{"admin:revoke:*"}, "admin:revoke:*", 403},
		{"agent holding admin:audit:*", agent, []string{"admin:audit:*"}, "admin:audit:*", 403},
		{"agent holding admin:launch-tokens:*", agent, []string{"admin:launch-tokens:*"}, "admin:launch-tokens:*", 403},
		{"agent holding app:launch-tokens:*", agent, []string{"app:launch-tokens:*"}, "app:launch-tokens:*", 403},
		{"app holding admin:audit:*", "app:x", []string{"admin:audit:*"}, "admin:audit:*", 403},
		{"operator holding app:launch-tokens:*", "admin", []string{"app:launch-tokens:*"}, "app:launch-tokens:*", 403},
		{"operator at an operator route", "admin", []string{"admin:revoke:*"}, "admin:revoke:*", 200},
		{"app at an app route", "app:x", []string{"app:launch-tokens:*"}, "app:launch-tokens:*", 200},
		{"agent at a non-reserved route (unchanged)", agent, []string{"read:data:*"}, "read:data:*", 200},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			al := audit.NewAuditLog(nil)
			claims := &token.TknClaims{Sub: tc.sub, Scope: tc.held}
			mw := NewValMw(&mockVerifier{claims: claims}, al, "")
			handler := mw.Wrap(mw.RequireScope(tc.required, okHandler))

			req := httptest.NewRequest("POST", "/test/path", nil)
			req.Header.Set("Authorization", "Bearer good-token")
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, req)

			if rec.Code != tc.wantCode {
				t.Fatalf("status = %d, want %d; body %s", rec.Code, tc.wantCode, rec.Body.String())
			}
			if tc.wantCode == 200 {
				return
			}
			if !strings.Contains(rec.Body.String(), "insufficient_scope") {
				t.Errorf("want insufficient_scope, got %s", rec.Body.String())
			}
			events := al.Events()
			if len(events) != 1 || events[0].EventType != audit.EventScopeViolation || events[0].AgentID != tc.sub {
				t.Fatalf("want one scope_violation entry for %s, got %+v", tc.sub, events)
			}
			// Review fix F3: the operator can tell the permission was held and
			// the caller kind was the reason.
			if !strings.Contains(events[0].Detail, "reason=caller_kind") {
				t.Errorf("audit detail %q does not say the caller kind was the reason", events[0].Detail)
			}
		})
	}
}

// TestRequireAnyScope_CallerKind: the same rule for RequireAnyScope (P0-6 D2).
func TestRequireAnyScope_CallerKind(t *testing.T) {
	claims := &token.TknClaims{Sub: "spiffe://test.local/agent/o/t/a1", Scope: []string{"app:launch-tokens:*"}}
	mw := NewValMw(&mockVerifier{claims: claims}, audit.NewAuditLog(nil), "")
	handler := mw.Wrap(mw.RequireAnyScope([]string{"admin:launch-tokens:*", "app:launch-tokens:*"}, okHandler))

	req := httptest.NewRequest("POST", "/v1/app/launch-tokens", nil)
	req.Header.Set("Authorization", "Bearer good-token")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != 403 {
		t.Fatalf("agent holding app:launch-tokens:* got %d, want 403", rec.Code)
	}
}
