// SPDX-License-Identifier: LicenseRef-PolyForm-Internal-Use-1.0.0

package admin

import (
	"bytes"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/devonartis/agentwrit/internal/audit"
	"github.com/devonartis/agentwrit/internal/authz"
	"github.com/devonartis/agentwrit/internal/cfg"
	"github.com/devonartis/agentwrit/internal/store"
	"github.com/devonartis/agentwrit/internal/token"
)

func newTestHandler(t *testing.T) (*AdminHdl, *AdminSvc, *token.TknSvc) {
	t.Helper()
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatalf("generate key: %v", err)
	}
	tknSvc := token.NewTknSvc(priv, pub, cfg.Cfg{DefaultTTL: 300})
	st := store.NewSqlStore()
	adminSvc := NewAdminSvc(testSecretHash, tknSvc, st, nil, "", testAdminTokenTTL)
	valMw := authz.NewValMw(tknSvc, nil, "")
	hdl := NewAdminHdl(adminSvc, valMw, nil, nil, st)
	return hdl, adminSvc, tknSvc
}

func newTestMux(t *testing.T) (*http.ServeMux, *AdminSvc, *token.TknSvc) {
	t.Helper()
	hdl, svc, tknSvc := newTestHandler(t)
	mux := http.NewServeMux()
	hdl.RegisterRoutes(mux)
	return mux, svc, tknSvc
}

// --- POST /v1/admin/auth ---

func TestHandleAuth_Success(t *testing.T) {
	mux, _, _ := newTestMux(t)

	body, _ := json.Marshal(authReq{Secret: testSecret})
	req := httptest.NewRequest(http.MethodPost, "/v1/admin/auth", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}

	var resp authResp
	if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if resp.AccessToken == "" {
		t.Error("expected non-empty access_token")
	}
	if resp.TokenType != "Bearer" {
		t.Errorf("expected token_type=Bearer, got %s", resp.TokenType)
	}
	if resp.ExpiresIn != testAdminTokenTTL {
		t.Errorf("expected expires_in=%d, got %d", testAdminTokenTTL, resp.ExpiresIn)
	}
}

func TestHandleAuth_WrongSecret(t *testing.T) {
	mux, _, _ := newTestMux(t)

	body, _ := json.Marshal(authReq{Secret: "wrong"})
	req := httptest.NewRequest(http.MethodPost, "/v1/admin/auth", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", rec.Code)
	}

	ct := rec.Header().Get("Content-Type")
	if ct != "application/problem+json" {
		t.Errorf("expected problem+json content type, got %s", ct)
	}
}

func TestHandleAuth_MissingSecret(t *testing.T) {
	mux, _, _ := newTestMux(t)

	body, _ := json.Marshal(map[string]string{})
	req := httptest.NewRequest(http.MethodPost, "/v1/admin/auth", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}
}

func TestHandleAuth_LegacyShapeReturnsError(t *testing.T) {
	mux, _, _ := newTestMux(t)

	body, _ := json.Marshal(map[string]string{
		"client_id":     "admin",
		"client_secret": testSecret,
	})
	req := httptest.NewRequest(http.MethodPost, "/v1/admin/auth", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for legacy shape, got %d: %s", rec.Code, rec.Body.String())
	}
}

func TestHandleAuth_MalformedJSON(t *testing.T) {
	mux, _, _ := newTestMux(t)

	req := httptest.NewRequest(http.MethodPost, "/v1/admin/auth", bytes.NewReader([]byte("not-json")))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}
}

// --- Launch tokens: only apps create them (RM-ADMIN-LT) ---

func getAdminToken(t *testing.T, mux *http.ServeMux) string {
	t.Helper()
	body, _ := json.Marshal(authReq{Secret: testSecret})
	req := httptest.NewRequest(http.MethodPost, "/v1/admin/auth", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	var resp authResp
	_ = json.NewDecoder(rec.Body).Decode(&resp) //nolint:errcheck // test helper
	return resp.AccessToken
}

// TestOperatorLaunchTokenRoute_Removed pins RM-ADMIN-LT spec §3 rows 1-2:
// the operator's route is gone, so every caller and every method gets the
// router's own 404 and nothing is created. Before the change an operator token
// got 201 and a launch token that no app limit had checked (TD-013).
func TestOperatorLaunchTokenRoute_Removed(t *testing.T) {
	mux, _, tknSvc := newTestMux(t)
	adminToken := getAdminToken(t, mux)
	agentResp, err := tknSvc.Issue(token.IssueReq{
		Sub:   "spiffe://test.local/agent/orch/task/inst",
		Scope: []string{"read:Customers:*"},
		TTL:   300,
	})
	if err != nil {
		t.Fatalf("issue agent token: %v", err)
	}
	body := `{"agent_name":"data-reader","orch_id":"orch-t","task_id":"task-t","allowed_scope":["read:Customers:*"],"max_ttl":300,"ttl":30}`

	cases := []struct {
		name   string
		method string
		token  string
	}{
		{"operator token, POST", http.MethodPost, adminToken},
		{"agent token, POST", http.MethodPost, agentResp.AccessToken},
		{"no token, POST", http.MethodPost, ""},
		{"operator token, GET", http.MethodGet, adminToken},
		{"operator token, DELETE", http.MethodDelete, adminToken},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(tc.method, "/v1/admin/launch-tokens", strings.NewReader(body))
			req.Header.Set("Content-Type", "application/json")
			if tc.token != "" {
				req.Header.Set("Authorization", "Bearer "+tc.token)
			}
			rec := httptest.NewRecorder()
			mux.ServeHTTP(rec, req)

			if rec.Code != http.StatusNotFound {
				t.Fatalf("expected 404, got %d: %s", rec.Code, rec.Body.String())
			}
			if strings.Contains(rec.Body.String(), "launch_token") {
				t.Errorf("404 answer carries a launch token: %s", rec.Body.String())
			}
		})
	}
}

// TestAppLaunchTokenRoute_CallerChecks covers who may reach the one remaining
// route, POST /v1/app/launch-tokens, before any launch token is made.
func TestAppLaunchTokenRoute_CallerChecks(t *testing.T) {
	mux, _, tknSvc := newTestMux(t)
	adminToken := getAdminToken(t, mux)
	agentResp, err := tknSvc.Issue(token.IssueReq{
		Sub:   "spiffe://test.local/agent/orch/task/inst",
		Scope: []string{"read:Customers:*"},
		TTL:   300,
	})
	if err != nil {
		t.Fatalf("issue agent token: %v", err)
	}
	body := `{"agent_name":"data-reader","orch_id":"orch-t","task_id":"task-t","allowed_scope":["read:Customers:*"]}`

	cases := []struct {
		name     string
		token    string
		wantCode int
	}{
		{"no token", "", http.StatusUnauthorized},
		{"agent token without the permission", agentResp.AccessToken, http.StatusForbidden},
		{"operator token (spec §3: unchanged 403)", adminToken, http.StatusForbidden},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/v1/app/launch-tokens", strings.NewReader(body))
			req.Header.Set("Content-Type", "application/json")
			if tc.token != "" {
				req.Header.Set("Authorization", "Bearer "+tc.token)
			}
			rec := httptest.NewRecorder()
			mux.ServeHTTP(rec, req)

			if rec.Code != tc.wantCode {
				t.Fatalf("expected %d, got %d: %s", tc.wantCode, rec.Code, rec.Body.String())
			}
		})
	}
}

// --- App scope ceiling enforcement on POST /v1/app/launch-tokens ---

// newAppTestMux builds a mux with a SQLite-backed store so that app records
// can be persisted and looked up by the handler during ceiling enforcement.
func newAppTestMux(t *testing.T) (*http.ServeMux, *AdminSvc, *token.TknSvc, *store.SqlStore, *audit.AuditLog) {
	t.Helper()
	dbPath := filepath.Join(t.TempDir(), "test.db")
	st := store.NewSqlStore()
	if err := st.InitDB(dbPath); err != nil {
		t.Fatalf("InitDB: %v", err)
	}
	t.Cleanup(func() { st.Close() })

	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatalf("generate key: %v", err)
	}
	tknSvc := token.NewTknSvc(priv, pub, cfg.Cfg{DefaultTTL: 300})
	al := audit.NewAuditLog(st)
	adminSvc := NewAdminSvc(testSecretHash, tknSvc, st, al, "", testAdminTokenTTL)
	valMw := authz.NewValMw(tknSvc, al, "")
	hdl := NewAdminHdl(adminSvc, valMw, al, nil, st)

	mux := http.NewServeMux()
	hdl.RegisterRoutes(mux)
	return mux, adminSvc, tknSvc, st, al
}

// seedApp inserts an app record into the store and returns an app JWT.
func seedApp(t *testing.T, tknSvc *token.TknSvc, st *store.SqlStore, appID string, ceiling []string) string {
	t.Helper()
	now := time.Now().UTC()
	rec := store.AppRecord{
		AppID:            appID,
		Name:             "test-app-" + appID,
		ClientID:         "cli-" + appID,
		ClientSecretHash: "unused",
		ScopeCeiling:     ceiling,
		Status:           "active",
		CreatedAt:        now,
		UpdatedAt:        now,
		CreatedBy:        "admin",
		// What the store's column default gives a real app. A 0 here would refuse
		// every launch token (NEW-APP-N1).
		TokenTTL: 1800,
	}
	if err := st.SaveApp(rec); err != nil {
		t.Fatalf("save app: %v", err)
	}

	resp, err := tknSvc.Issue(token.IssueReq{
		Sub:   "app:" + appID,
		Scope: []string{"app:launch-tokens:*", "app:agents:*", "app:audit:read"},
		TTL:   300,
	})
	if err != nil {
		t.Fatalf("issue app token: %v", err)
	}
	return resp.AccessToken
}

func TestCreateLaunchToken_AppCallerWithinCeiling(t *testing.T) {
	mux, _, tknSvc, st, _ := newAppTestMux(t)
	appToken := seedApp(t, tknSvc, st, "app-weather-bot-a1b2c3", []string{"read:weather:*"})

	body, _ := json.Marshal(CreateLaunchTokenReq{
		AgentName:    "weather-agent",
		OrchID:       "orch-t",
		TaskID:       "task-t",
		AllowedScope: []string{"read:weather:current"},
		TTL:          ttlOf(30),
	})
	req := httptest.NewRequest(http.MethodPost, "/v1/app/launch-tokens", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+appToken)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", rec.Code, rec.Body.String())
	}

	var resp CreateLaunchTokenResp
	if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if resp.LaunchToken == "" {
		t.Error("expected non-empty launch_token")
	}
	if resp.ExpiresAt == "" {
		t.Error("expected non-empty expires_at")
	}
	if len(resp.Policy.AllowedScope) != 1 || resp.Policy.AllowedScope[0] != "read:weather:current" {
		t.Errorf("unexpected policy scope: %v", resp.Policy.AllowedScope)
	}
}

func TestCreateLaunchToken_AppCallerExceedsCeiling(t *testing.T) {
	mux, _, tknSvc, st, _ := newAppTestMux(t)
	appToken := seedApp(t, tknSvc, st, "app-weather-bot-c3d4e5", []string{"read:weather:*"})

	body, _ := json.Marshal(CreateLaunchTokenReq{
		AgentName:    "data-writer",
		AllowedScope: []string{"write:data:all"},
		TTL:          ttlOf(30),
	})
	req := httptest.NewRequest(http.MethodPost, "/v1/app/launch-tokens", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+appToken)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusForbidden {
		t.Fatalf("expected 403, got %d: %s", rec.Code, rec.Body.String())
	}

	// Verify the error message mentions the ceiling.
	respBody := rec.Body.String()
	if !strings.Contains(respBody, "ceiling") {
		t.Errorf("expected error message to mention ceiling, got: %s", respBody)
	}
}

func TestCreateLaunchToken_AppCallerTokenCarriesAppID(t *testing.T) {
	mux, adminSvc, tknSvc, st, _ := newAppTestMux(t)
	appID := "app-weather-bot-f6g7h8"
	appToken := seedApp(t, tknSvc, st, appID, []string{"read:weather:*"})

	body, _ := json.Marshal(CreateLaunchTokenReq{
		AgentName:    "weather-agent",
		OrchID:       "orch-t",
		TaskID:       "task-t",
		AllowedScope: []string{"read:weather:current"},
		TTL:          ttlOf(30),
	})
	req := httptest.NewRequest(http.MethodPost, "/v1/app/launch-tokens", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+appToken)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", rec.Code, rec.Body.String())
	}

	var resp CreateLaunchTokenResp
	if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
		t.Fatalf("decode: %v", err)
	}

	// Verify the launch token record carries the app ID.
	tokenRec, err := adminSvc.ValidateLaunchToken(resp.LaunchToken)
	if err != nil {
		t.Fatalf("validate launch token: %v", err)
	}
	if tokenRec.AppID != appID {
		t.Errorf("expected AppID=%q, got %q", appID, tokenRec.AppID)
	}
}

// TestCreateLaunchToken_NonAppCallerRefused pins RM-ADMIN-LT spec §3's "only
// apps" row: a token that holds app:launch-tokens:* but whose subject is not
// an app is refused with 403 and audited, so the app route cannot stand in for
// the removed operator route. Through the real route the first refusal comes
// from authz.ValMw.RequireScope's caller-kind lock (P0-6), which runs before
// the handler's own check (see TestHandleCreateLaunchToken_GuardWithoutMiddleware).
// Since P0-6 no agent can be given an app: permission at all, so the test
// forges such a token directly.
func TestCreateLaunchToken_NonAppCallerRefused(t *testing.T) {
	mux, _, tknSvc, _, al := newAppTestMux(t)
	sub := "spiffe://test.local/agent/orch/task/inst"
	forged, err := tknSvc.Issue(token.IssueReq{
		Sub:   sub,
		Scope: []string{"app:launch-tokens:*"},
		TTL:   300,
	})
	if err != nil {
		t.Fatalf("issue token: %v", err)
	}

	body := `{"agent_name":"by-agent","orch_id":"orch-t","task_id":"task-t","allowed_scope":["read:data:*"],"max_ttl":300,"ttl":60}`
	req := httptest.NewRequest(http.MethodPost, "/v1/app/launch-tokens", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+forged.AccessToken)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusForbidden {
		t.Fatalf("expected 403, got %d: %s", rec.Code, rec.Body.String())
	}
	var p struct {
		Type   string `json:"type"`
		Detail string `json:"detail"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &p); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if !strings.HasSuffix(p.Type, "insufficient_scope") {
		t.Errorf("type %q, want insufficient_scope", p.Type)
	}
	if strings.Contains(rec.Body.String(), "launch_token\"") {
		t.Errorf("refusal carries a launch token: %s", rec.Body.String())
	}
	found := 0
	for _, e := range al.Events() {
		if e.EventType == audit.EventScopeViolation && e.Outcome == "denied" && e.AgentID == sub &&
			strings.Contains(e.Detail, "reason=caller_kind") {
			found++
		}
	}
	if found != 1 {
		t.Errorf("want one scope_violation/denied caller_kind entry for %s, got %d", sub, found)
	}
}

// TestHandleCreateLaunchToken_GuardWithoutMiddleware pins the handler's own
// "only an app" check (RM-ADMIN-LT spec §3 row 6, §4): called with a non-app
// subject and no middleware in front (as if the handler were ever mounted on
// another route), it refuses with 403 forbidden and a launch_token_denied
// audit entry, before reading the body. Nothing is created.
func TestHandleCreateLaunchToken_GuardWithoutMiddleware(t *testing.T) {
	for _, sub := range []string{"admin", "spiffe://test.local/agent/orch/task/inst"} {
		t.Run(sub, func(t *testing.T) {
			_, adminSvc, tknSvc, st, al := newAppTestMux(t)
			hdl := NewAdminHdl(adminSvc, authz.NewValMw(tknSvc, al, ""), al, nil, st)

			body := `{"agent_name":"by-non-app","orch_id":"orch-t","task_id":"task-t","allowed_scope":["read:data:*"],"max_ttl":300,"ttl":60}`
			req := httptest.NewRequest(http.MethodPost, "/v1/app/launch-tokens", strings.NewReader(body))
			req = req.WithContext(authz.ContextWithClaims(req.Context(), &token.TknClaims{
				Sub:   sub,
				Scope: []string{"app:launch-tokens:*"},
			}))
			rec := httptest.NewRecorder()
			hdl.handleCreateLaunchToken(rec, req)

			if rec.Code != http.StatusForbidden {
				t.Fatalf("expected 403, got %d: %s", rec.Code, rec.Body.String())
			}
			var p struct {
				Type   string `json:"type"`
				Detail string `json:"detail"`
			}
			if err := json.Unmarshal(rec.Body.Bytes(), &p); err != nil {
				t.Fatalf("decode: %v", err)
			}
			if !strings.HasSuffix(p.Type, "forbidden") || p.Detail != "launch tokens can only be created by an app" {
				t.Errorf("type %q detail %q, want forbidden and the spec wording", p.Type, p.Detail)
			}
			found := 0
			for _, e := range al.Events() {
				if e.EventType == audit.EventLaunchTokenDenied && e.Outcome == "denied" && e.AgentID == sub {
					found++
				}
			}
			if found != 1 {
				t.Errorf("want one launch_token_denied/denied entry for %s, got %d", sub, found)
			}
		})
	}
}

// TestCreateLaunchToken_AppRequestValidation keeps the request checks that used
// to be proven on the operator route, now on the app route.
func TestCreateLaunchToken_AppRequestValidation(t *testing.T) {
	cases := []struct {
		name string
		body string
	}{
		{"missing agent name", `{"orch_id":"orch-t","task_id":"task-t","allowed_scope":["read:weather:current"]}`},
		{"empty scope", `{"agent_name":"agent-x","orch_id":"orch-t","task_id":"task-t","allowed_scope":[]}`},
		{"malformed JSON", `not-json`},
	}
	for i, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			mux, _, tknSvc, st, _ := newAppTestMux(t)
			appToken := seedApp(t, tknSvc, st, fmt.Sprintf("app-validate-%d", i), []string{"read:weather:*"})
			req := httptest.NewRequest(http.MethodPost, "/v1/app/launch-tokens", strings.NewReader(tc.body))
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("Authorization", "Bearer "+appToken)
			rec := httptest.NewRecorder()
			mux.ServeHTTP(rec, req)

			if rec.Code != http.StatusBadRequest {
				t.Fatalf("expected 400, got %d: %s", rec.Code, rec.Body.String())
			}
		})
	}
}

// TestCreateLaunchToken_LifetimeAndReuseLimits pins P3-2 (v1.4 conformance
// A3, owner decision 16 Dec: refuse with 400, never cap silently). An app may
// ask for a launch token that lives 1 to 30 seconds (omitted = 30) and is
// single use (omitted or true). Anything else is refused with 400
// invalid_request, nothing is created, and the refusal is audited as
// launch_token_denied for the app. Before the fix a one-year, reusable launch
// token was accepted (review 16 Dec, repros/p23/live1.out).
func TestCreateLaunchToken_LifetimeAndReuseLimits(t *testing.T) {
	const ttlDetail = "ttl must be between 1 and 30 seconds"
	const reuseDetail = "launch tokens are single use; single_use:false is not allowed"
	cases := []struct {
		name       string
		extra      string // JSON fields appended to a valid body
		wantCode   int
		wantDetail string
		maxLife    time.Duration // for 201: expires_at no later than request time + this
	}{
		{"ttl omitted", ``, http.StatusCreated, "", 30 * time.Second},
		{"ttl 1", `,"ttl":1`, http.StatusCreated, "", 1 * time.Second},
		{"ttl 30", `,"ttl":30`, http.StatusCreated, "", 30 * time.Second},
		{"single_use true", `,"single_use":true`, http.StatusCreated, "", 30 * time.Second},
		{"ttl 31", `,"ttl":31`, http.StatusBadRequest, ttlDetail, 0},
		{"ttl 300", `,"ttl":300`, http.StatusBadRequest, ttlDetail, 0},
		{"ttl one year (16 Dec repro)", `,"ttl":31536000`, http.StatusBadRequest, ttlDetail, 0},
		{"ttl 0", `,"ttl":0`, http.StatusBadRequest, ttlDetail, 0},
		{"ttl negative", `,"ttl":-5`, http.StatusBadRequest, ttlDetail, 0},
		{"single_use false", `,"single_use":false`, http.StatusBadRequest, reuseDetail, 0},
		{"one year and reusable", `,"ttl":31536000,"single_use":false`, http.StatusBadRequest, ttlDetail, 0},
	}
	for i, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			mux, _, tknSvc, st, al := newAppTestMux(t)
			appID := fmt.Sprintf("app-p32-%d", i)
			appToken := seedApp(t, tknSvc, st, appID, []string{"read:data:*"})

			body := `{"agent_name":"p32-agent","orch_id":"orch-t","task_id":"task-t","allowed_scope":["read:data:*"]` + tc.extra + `}`
			req := httptest.NewRequest(http.MethodPost, "/v1/app/launch-tokens", strings.NewReader(body))
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("Authorization", "Bearer "+appToken)
			rec := httptest.NewRecorder()
			sent := time.Now().UTC()
			mux.ServeHTTP(rec, req)

			if rec.Code != tc.wantCode {
				t.Fatalf("status = %d, want %d; body %s", rec.Code, tc.wantCode, rec.Body.String())
			}
			if tc.wantCode == http.StatusCreated {
				var resp CreateLaunchTokenResp
				if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
					t.Fatalf("decode: %v", err)
				}
				exp, err := time.Parse(time.RFC3339, resp.ExpiresAt)
				if err != nil {
					t.Fatalf("parse expires_at %q: %v", resp.ExpiresAt, err)
				}
				// RFC3339 drops sub-seconds, so allow one second of rounding.
				if exp.After(sent.Add(tc.maxLife + time.Second)) {
					t.Errorf("expires_at %s is more than %s after the request (%s)", exp, tc.maxLife, sent)
				}
				return
			}

			var p struct {
				Type   string `json:"type"`
				Detail string `json:"detail"`
			}
			if err := json.Unmarshal(rec.Body.Bytes(), &p); err != nil {
				t.Fatalf("decode: %v", err)
			}
			if !strings.HasSuffix(p.Type, "invalid_request") || p.Detail != tc.wantDetail {
				t.Errorf("type %q detail %q, want invalid_request and %q", p.Type, p.Detail, tc.wantDetail)
			}
			if strings.Contains(rec.Body.String(), "launch_token\"") {
				t.Errorf("refusal carries a launch token: %s", rec.Body.String())
			}
			denied := 0
			for _, e := range al.Events() {
				if e.EventType == audit.EventLaunchTokenIssued {
					t.Errorf("refused request still issued a launch token: %s", e.Detail)
				}
				if e.EventType == audit.EventLaunchTokenDenied && e.Outcome == "denied" && e.AgentID == "app:"+appID {
					denied++
				}
			}
			if denied != 1 {
				t.Errorf("want one launch_token_denied/denied entry for app:%s, got %d", appID, denied)
			}
		})
	}
}

func TestCreateLaunchToken_AppCallerAuditOnCeilingExceeded(t *testing.T) {
	mux, _, tknSvc, st, al := newAppTestMux(t)
	appToken := seedApp(t, tknSvc, st, "app-audit-test-d4e5f6", []string{"read:weather:*"})

	body, _ := json.Marshal(CreateLaunchTokenReq{
		AgentName:    "bad-agent",
		AllowedScope: []string{"write:data:all"},
		TTL:          ttlOf(30),
	})
	req := httptest.NewRequest(http.MethodPost, "/v1/app/launch-tokens", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+appToken)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusForbidden {
		t.Fatalf("expected 403, got %d: %s", rec.Code, rec.Body.String())
	}

	// Verify audit event was recorded.
	events := al.Events()
	found := false
	for _, e := range events {
		if e.EventType == audit.EventScopeCeilingExceeded {
			found = true
			break
		}
	}
	if !found {
		t.Fatal("expected audit event EventScopeCeilingExceeded")
	}
}

// TestCreateLaunchToken_AppTokenTTLCeiling pins NEW-APP-N1 (owner decision 16
// Dec: refuse with 400): a launch token's max_ttl may not exceed the app's
// token_ttl, read from the app record on every request, and an omitted max_ttl
// is cut to it. Before the fix an app set to 60 s got 86400 s agent tokens.
func TestCreateLaunchToken_AppTokenTTLCeiling(t *testing.T) {
	const detail60 = "max_ttl must be between 1 and 60 seconds (the app's token_ttl)"
	const detail120 = "max_ttl must be between 1 and 120 seconds (the app's token_ttl)"
	const detailUnset = "this app has no token lifetime set; the operator must set token_ttl"
	cases := []struct {
		name       string
		appTTL     int    // stored token_ttl when the request arrives
		extra      string // JSON fields appended to a valid body
		wantCode   int
		wantDetail string
		wantMaxTTL int
	}{
		{"86400 over a 60 s app (16 Dec repro)", 60, `,"max_ttl":86400`, http.StatusBadRequest, detail60, 0},
		{"one over", 60, `,"max_ttl":61`, http.StatusBadRequest, detail60, 0},
		{"at the limit", 60, `,"max_ttl":60`, http.StatusCreated, "", 60},
		{"omitted is cut", 60, ``, http.StatusCreated, "", 60},
		{"null is the same as omitted", 60, `,"max_ttl":null`, http.StatusCreated, "", 60},
		{"zero", 60, `,"max_ttl":0`, http.StatusBadRequest, detail60, 0},
		{"limit lowered after the app signed in", 120, `,"max_ttl":900`, http.StatusBadRequest, detail120, 0},
		{"app with no lifetime stored", 0, ``, http.StatusBadRequest, detailUnset, 0},
	}
	for i, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			mux, _, tknSvc, st, al := newAppTestMux(t)
			appID := fmt.Sprintf("app-n1-%d", i)
			appToken := seedApp(t, tknSvc, st, appID, []string{"read:data:*"})
			if err := st.UpdateAppTTL(appID, tc.appTTL); err != nil {
				t.Fatalf("set app token_ttl: %v", err)
			}

			body := `{"agent_name":"n1-agent","orch_id":"orch-t","task_id":"task-t","allowed_scope":["read:data:*"]` + tc.extra + `}`
			req := httptest.NewRequest(http.MethodPost, "/v1/app/launch-tokens", strings.NewReader(body))
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("Authorization", "Bearer "+appToken)
			rec := httptest.NewRecorder()
			mux.ServeHTTP(rec, req)

			if rec.Code != tc.wantCode {
				t.Fatalf("status = %d, want %d; body %s", rec.Code, tc.wantCode, rec.Body.String())
			}
			if tc.wantCode == http.StatusCreated {
				var resp CreateLaunchTokenResp
				if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
					t.Fatalf("decode: %v", err)
				}
				if resp.Policy.MaxTTL != tc.wantMaxTTL {
					t.Errorf("policy.max_ttl = %d, want %d", resp.Policy.MaxTTL, tc.wantMaxTTL)
				}
				want := fmt.Sprintf("max_ttl=%d ", tc.wantMaxTTL)
				audited := false
				for _, e := range al.Events() {
					if e.EventType == audit.EventLaunchTokenIssued && strings.Contains(e.Detail, want) {
						audited = true
					}
				}
				if !audited {
					t.Errorf("no launch_token_issued entry with %q", want)
				}
				return
			}

			var p struct {
				Type   string `json:"type"`
				Detail string `json:"detail"`
			}
			if err := json.Unmarshal(rec.Body.Bytes(), &p); err != nil {
				t.Fatalf("decode: %v", err)
			}
			if !strings.HasSuffix(p.Type, "invalid_request") || p.Detail != tc.wantDetail {
				t.Errorf("type %q detail %q, want invalid_request and %q", p.Type, p.Detail, tc.wantDetail)
			}
			if strings.Contains(rec.Body.String(), "launch_token\"") {
				t.Errorf("refusal carries a launch token: %s", rec.Body.String())
			}
			denied := 0
			for _, e := range al.Events() {
				if e.EventType == audit.EventLaunchTokenIssued {
					t.Errorf("refused request still issued a launch token: %s", e.Detail)
				}
				if e.EventType == audit.EventLaunchTokenDenied && e.Outcome == "denied" &&
					e.AgentID == "app:"+appID && strings.Contains(e.Detail, tc.wantDetail) {
					denied++
				}
			}
			if denied != 1 {
				t.Errorf("want one launch_token_denied/denied entry with the reason, got %d", denied)
			}
		})
	}
}

// TestCreateLaunchToken_ReservedScope pins P0-6 (AC-05 and the contract):
// no launch token may carry an operator (admin:) or app (app:) permission,
// whoever asks, and an app stored before P0-6 with one in its limit is
// refused at use (D3). The refusal is audited as launch_token_denied.
func TestCreateLaunchToken_ReservedScope(t *testing.T) {
	cases := []struct {
		name     string
		path     string
		caller   string // "app" or "admin"
		ceiling  []string
		allowed  []string
		wantCode int
	}{
		{"pre-upgrade app with a reserved limit uses it", "/v1/app/launch-tokens", "app", []string{"admin:revoke:*"}, []string{"admin:revoke:*"}, http.StatusForbidden},
		{"app asks for app:launch-tokens:*", "/v1/app/launch-tokens", "app", []string{"read:data:*", "app:launch-tokens:*"}, []string{"app:launch-tokens:*"}, http.StatusForbidden},
		{"app inside a plain limit (unchanged)", "/v1/app/launch-tokens", "app", []string{"read:data:*"}, []string{"read:data:*"}, http.StatusCreated},
	}
	for i, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			mux, _, tknSvc, st, al := newAppTestMux(t)
			var tok string
			var sub string
			if tc.caller == "app" {
				appID := fmt.Sprintf("app-reserved-%d", i)
				tok = seedApp(t, tknSvc, st, appID, tc.ceiling)
				sub = "app:" + appID
			} else {
				tok = getAdminToken(t, mux)
				sub = "admin"
			}

			body, _ := json.Marshal(CreateLaunchTokenReq{AgentName: "agent-x", OrchID: "orch-t", TaskID: "task-t", AllowedScope: tc.allowed, MaxTTL: ttlOf(300), TTL: ttlOf(30)})
			req := httptest.NewRequest(http.MethodPost, tc.path, bytes.NewReader(body))
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("Authorization", "Bearer "+tok)
			rec := httptest.NewRecorder()
			mux.ServeHTTP(rec, req)

			if rec.Code != tc.wantCode {
				t.Fatalf("status = %d, want %d; body %s", rec.Code, tc.wantCode, rec.Body.String())
			}
			if tc.wantCode == http.StatusCreated {
				return
			}
			var p struct {
				Type   string `json:"type"`
				Detail string `json:"detail"`
			}
			if err := json.Unmarshal(rec.Body.Bytes(), &p); err != nil {
				t.Fatalf("decode: %v", err)
			}
			if !strings.HasSuffix(p.Type, "forbidden") || p.Detail != "admin and app permissions cannot be given to agents" {
				t.Errorf("type %q detail %q, want forbidden and the agreed wording", p.Type, p.Detail)
			}
			if strings.Contains(rec.Body.String(), "launch_token\"") {
				t.Errorf("refusal carries a launch token: %s", rec.Body.String())
			}
			found := 0
			for _, e := range al.Events() {
				if e.EventType == audit.EventLaunchTokenDenied && e.Outcome == "denied" && e.AgentID == sub {
					found++
				}
			}
			if found != 1 {
				t.Errorf("want one launch_token_denied/denied entry for %s, got %d", sub, found)
			}
		})
	}
}
