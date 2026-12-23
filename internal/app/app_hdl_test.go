// SPDX-License-Identifier: LicenseRef-PolyForm-Internal-Use-1.0.0

package app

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

	"github.com/devonartis/agentwrit/internal/admin"
	"github.com/devonartis/agentwrit/internal/audit"
	"github.com/devonartis/agentwrit/internal/authz"
	"github.com/devonartis/agentwrit/internal/cfg"
	"github.com/devonartis/agentwrit/internal/revoke"
	"github.com/devonartis/agentwrit/internal/store"
	"github.com/devonartis/agentwrit/internal/token"
	"golang.org/x/crypto/bcrypt"
)

const testAdminSecret = "test-admin-secret-32bytes-long!!"

var testAdminSecretHash string

func init() {
	hash, err := bcrypt.GenerateFromPassword([]byte(testAdminSecret), bcrypt.DefaultCost)
	if err != nil {
		panic("failed to hash test secret: " + err.Error())
	}
	testAdminSecretHash = string(hash)
}

// newTestAppMux sets up a mux with both AdminHdl (for auth) and AppHdl.
func newTestAppMux(t *testing.T) (*http.ServeMux, *AppSvc) {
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
	tknSvc := token.NewTknSvc(priv, pub, cfg.Cfg{DefaultTTL: 300, Issuer: "test-issuer", TrustDomain: "test.local"})
	al := audit.NewAuditLog(nil)
	revSvc := revoke.NewRevSvc(st)
	tknSvc.SetRevoker(revSvc)

	adminSvc := admin.NewAdminSvc(testAdminSecretHash, tknSvc, st, al, "", 300)
	valMw := authz.NewValMw(tknSvc, nil, "")

	appSvc := NewAppSvc(st, tknSvc, revSvc, al, "", 1800)
	appHdl := NewAppHdl(appSvc, valMw)
	adminHdl := admin.NewAdminHdl(adminSvc, valMw, al, nil, st)

	mux := http.NewServeMux()
	adminHdl.RegisterRoutes(mux)
	appHdl.RegisterRoutes(mux)

	return mux, appSvc
}

// getAdminToken obtains a valid admin Bearer token from the mux.
func getAdminToken(t *testing.T, mux *http.ServeMux) string {
	t.Helper()
	body, _ := json.Marshal(map[string]string{
		"secret": testAdminSecret,
	})
	req := httptest.NewRequest(http.MethodPost, "/v1/admin/auth", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("admin auth failed: %d %s", rec.Code, rec.Body.String())
	}
	var resp struct {
		AccessToken string `json:"access_token"`
	}
	if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
		t.Fatalf("decode admin token: %v", err)
	}
	return resp.AccessToken
}

// authReq fires an authenticated request and returns the recorder.
func authReq(t *testing.T, mux *http.ServeMux, method, path string, body any, token string) *httptest.ResponseRecorder {
	t.Helper()
	var bodyReader *bytes.Reader
	if body != nil {
		b, _ := json.Marshal(body)
		bodyReader = bytes.NewReader(b)
	} else {
		bodyReader = bytes.NewReader(nil)
	}
	req := httptest.NewRequest(method, path, bodyReader)
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	return rec
}

// ---------------------------------------------------------------------------
// POST /v1/admin/apps — register
// ---------------------------------------------------------------------------

func TestHandleRegisterApp_Success(t *testing.T) {
	mux, _ := newTestAppMux(t)
	tok := getAdminToken(t, mux)

	rec := authReq(t, mux, http.MethodPost, "/v1/admin/apps",
		map[string]any{"name": "weather-bot", "scopes": []string{"read:weather:*"}},
		tok)

	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", rec.Code, rec.Body.String())
	}

	var resp struct {
		AppID        string   `json:"app_id"`
		ClientID     string   `json:"client_id"`
		ClientSecret string   `json:"client_secret"`
		Scopes       []string `json:"scopes"`
	}
	if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if resp.AppID == "" {
		t.Error("expected non-empty app_id")
	}
	if resp.ClientID == "" {
		t.Error("expected non-empty client_id")
	}
	if resp.ClientSecret == "" {
		t.Error("expected non-empty client_secret")
	}
	if len(resp.Scopes) != 1 {
		t.Errorf("expected 1 scope, got %d", len(resp.Scopes))
	}
}

func TestHandleRegisterApp_Unauthenticated(t *testing.T) {
	mux, _ := newTestAppMux(t)

	rec := authReq(t, mux, http.MethodPost, "/v1/admin/apps",
		map[string]any{"name": "weather-bot", "scopes": []string{"read:weather:*"}},
		"") // no token

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", rec.Code)
	}
}

func TestHandleRegisterApp_InvalidName(t *testing.T) {
	mux, _ := newTestAppMux(t)
	tok := getAdminToken(t, mux)

	rec := authReq(t, mux, http.MethodPost, "/v1/admin/apps",
		map[string]any{"name": "Bad Name!", "scopes": []string{"read:data:*"}},
		tok)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d: %s", rec.Code, rec.Body.String())
	}
}

func TestHandleRegisterApp_MissingName(t *testing.T) {
	mux, _ := newTestAppMux(t)
	tok := getAdminToken(t, mux)

	rec := authReq(t, mux, http.MethodPost, "/v1/admin/apps",
		map[string]any{"scopes": []string{"read:data:*"}},
		tok)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d: %s", rec.Code, rec.Body.String())
	}
}

// ---------------------------------------------------------------------------
// GET /v1/admin/apps — list
// ---------------------------------------------------------------------------

func TestHandleListApps_Empty(t *testing.T) {
	mux, _ := newTestAppMux(t)
	tok := getAdminToken(t, mux)

	rec := authReq(t, mux, http.MethodGet, "/v1/admin/apps", nil, tok)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	var resp struct {
		Apps  []any `json:"apps"`
		Total int   `json:"total"`
	}
	if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if resp.Total != 0 {
		t.Errorf("expected total=0, got %d", resp.Total)
	}
}

func TestHandleListApps_AfterRegister(t *testing.T) {
	mux, appSvc := newTestAppMux(t)
	tok := getAdminToken(t, mux)

	if _, err := appSvc.RegisterApp("app-one", []string{"read:data:*"}, "admin", 0); err != nil {
		t.Fatalf("seed app: %v", err)
	}

	rec := authReq(t, mux, http.MethodGet, "/v1/admin/apps", nil, tok)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	var resp struct {
		Apps  []any `json:"apps"`
		Total int   `json:"total"`
	}
	if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if resp.Total != 1 {
		t.Errorf("expected total=1, got %d", resp.Total)
	}
}

func TestHandleListApps_NoSecretHashInResponse(t *testing.T) {
	mux, appSvc := newTestAppMux(t)
	tok := getAdminToken(t, mux)

	if _, err := appSvc.RegisterApp("secret-app", []string{"read:data:*"}, "admin", 0); err != nil {
		t.Fatalf("seed: %v", err)
	}

	rec := authReq(t, mux, http.MethodGet, "/v1/admin/apps", nil, tok)

	if strings.Contains(rec.Body.String(), "client_secret_hash") {
		t.Error("response must not contain client_secret_hash")
	}
}

// ---------------------------------------------------------------------------
// GET /v1/admin/apps/{id} — get
// ---------------------------------------------------------------------------

func TestHandleGetApp_Success(t *testing.T) {
	mux, appSvc := newTestAppMux(t)
	tok := getAdminToken(t, mux)

	reg, err := appSvc.RegisterApp("my-app", []string{"read:data:*"}, "admin", 0)
	if err != nil {
		t.Fatalf("seed: %v", err)
	}

	rec := authReq(t, mux, http.MethodGet, "/v1/admin/apps/"+reg.AppID, nil, tok)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	var resp struct {
		AppID  string `json:"app_id"`
		Status string `json:"status"`
	}
	if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if resp.AppID != reg.AppID {
		t.Errorf("app_id: want %q, got %q", reg.AppID, resp.AppID)
	}
	if resp.Status != "active" {
		t.Errorf("status: want %q, got %q", "active", resp.Status)
	}
}

func TestHandleGetApp_NotFound(t *testing.T) {
	mux, _ := newTestAppMux(t)
	tok := getAdminToken(t, mux)

	rec := authReq(t, mux, http.MethodGet, "/v1/admin/apps/app-nonexistent-000000", nil, tok)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", rec.Code)
	}
}

// ---------------------------------------------------------------------------
// PUT /v1/admin/apps/{id} — update
// ---------------------------------------------------------------------------

func TestHandleUpdateApp_Success(t *testing.T) {
	mux, appSvc := newTestAppMux(t)
	tok := getAdminToken(t, mux)

	reg, err := appSvc.RegisterApp("my-app", []string{"read:data:*"}, "admin", 0)
	if err != nil {
		t.Fatalf("seed: %v", err)
	}

	rec := authReq(t, mux, http.MethodPut, "/v1/admin/apps/"+reg.AppID,
		map[string]any{"scopes": []string{"read:data:*", "write:data:*"}},
		tok)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	var resp struct {
		AppID     string   `json:"app_id"`
		Scopes    []string `json:"scopes"`
		UpdatedAt string   `json:"updated_at"`
	}
	if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if len(resp.Scopes) != 2 {
		t.Errorf("expected 2 scopes, got %d", len(resp.Scopes))
	}
	if resp.UpdatedAt == "" {
		t.Error("expected non-empty updated_at")
	}
}

func TestHandleUpdateApp_NotFound(t *testing.T) {
	mux, _ := newTestAppMux(t)
	tok := getAdminToken(t, mux)

	rec := authReq(t, mux, http.MethodPut, "/v1/admin/apps/app-nonexistent-000000",
		map[string]any{"scopes": []string{"read:data:*"}},
		tok)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", rec.Code)
	}
}

// ---------------------------------------------------------------------------
// DELETE /v1/admin/apps/{id} — deregister
// ---------------------------------------------------------------------------

func TestHandleDeregisterApp_Success(t *testing.T) {
	mux, appSvc := newTestAppMux(t)
	tok := getAdminToken(t, mux)

	reg, err := appSvc.RegisterApp("my-app", []string{"read:data:*"}, "admin", 0)
	if err != nil {
		t.Fatalf("seed: %v", err)
	}

	rec := authReq(t, mux, http.MethodDelete, "/v1/admin/apps/"+reg.AppID, nil, tok)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	var resp struct {
		AppID          string `json:"app_id"`
		Status         string `json:"status"`
		DeregisteredAt string `json:"deregistered_at"`
	}
	if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if resp.Status != "inactive" {
		t.Errorf("status: want %q, got %q", "inactive", resp.Status)
	}
	if resp.DeregisteredAt == "" {
		t.Error("expected non-empty deregistered_at")
	}
}

func TestHandleDeregisterApp_NotFound(t *testing.T) {
	mux, _ := newTestAppMux(t)
	tok := getAdminToken(t, mux)

	rec := authReq(t, mux, http.MethodDelete, "/v1/admin/apps/app-nonexistent-000000", nil, tok)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", rec.Code)
	}
}

// ---------------------------------------------------------------------------
// POST /v1/app/auth — app authenticates (no Bearer required)
// ---------------------------------------------------------------------------

func TestHandleAppAuth_Success(t *testing.T) {
	mux, appSvc := newTestAppMux(t)

	reg, err := appSvc.RegisterApp("my-app", []string{"read:data:*"}, "admin", 0)
	if err != nil {
		t.Fatalf("seed: %v", err)
	}

	rec := authReq(t, mux, http.MethodPost, "/v1/app/auth",
		map[string]string{"client_id": reg.ClientID, "client_secret": reg.ClientSecret},
		"") // no Bearer token — this IS the auth endpoint

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	var resp struct {
		AccessToken string `json:"access_token"`
		ExpiresIn   int    `json:"expires_in"`
		TokenType   string `json:"token_type"`
	}
	if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if resp.AccessToken == "" {
		t.Error("expected non-empty access_token")
	}
	if resp.ExpiresIn != 1800 {
		t.Errorf("expires_in: want 1800, got %d", resp.ExpiresIn)
	}
	if resp.TokenType != "Bearer" {
		t.Errorf("token_type: want %q, got %q", "Bearer", resp.TokenType)
	}
}

func TestHandleAppAuth_WrongSecret(t *testing.T) {
	mux, appSvc := newTestAppMux(t)

	reg, err := appSvc.RegisterApp("my-app", []string{"read:data:*"}, "admin", 0)
	if err != nil {
		t.Fatalf("seed: %v", err)
	}

	rec := authReq(t, mux, http.MethodPost, "/v1/app/auth",
		map[string]string{"client_id": reg.ClientID, "client_secret": "wrong"},
		"")

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d: %s", rec.Code, rec.Body.String())
	}
}

func TestHandleAppAuth_UnknownClientID(t *testing.T) {
	mux, _ := newTestAppMux(t)

	rec := authReq(t, mux, http.MethodPost, "/v1/app/auth",
		map[string]string{"client_id": "nonexistent", "client_secret": "any"},
		"")

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", rec.Code)
	}
}

func TestHandleAppAuth_DeregisteredApp(t *testing.T) {
	mux, appSvc := newTestAppMux(t)

	reg, err := appSvc.RegisterApp("my-app", []string{"read:data:*"}, "admin", 0)
	if err != nil {
		t.Fatalf("seed: %v", err)
	}
	if err := appSvc.DeregisterApp(reg.AppID, "admin"); err != nil {
		t.Fatalf("deregister: %v", err)
	}

	rec := authReq(t, mux, http.MethodPost, "/v1/app/auth",
		map[string]string{"client_id": reg.ClientID, "client_secret": reg.ClientSecret},
		"")

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 after deregister, got %d", rec.Code)
	}
}

// A removed app's token is dead at once, and the launch-token route also
// refuses an app that is only marked inactive (removed before the upgrade).
func TestRemovedApp_CannotCreateLaunchTokens(t *testing.T) {
	cases := []struct {
		name   string
		remove func(*AppSvc, string) error
		want   int
	}{
		{"removed", func(s *AppSvc, id string) error { return s.DeregisterApp(id, "admin") }, http.StatusUnauthorized},
		{"inactive without revocation", func(s *AppSvc, id string) error { return s.store.UpdateAppStatus(id, "inactive") }, http.StatusForbidden},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			mux, appSvc := newTestAppMux(t)
			reg, err := appSvc.RegisterApp("my-app", []string{"read:data:*"}, "admin", 0)
			if err != nil {
				t.Fatalf("seed: %v", err)
			}
			tok, err := appSvc.AuthenticateApp(reg.ClientID, reg.ClientSecret)
			if err != nil {
				t.Fatalf("auth: %v", err)
			}
			create := func() int {
				return authReq(t, mux, http.MethodPost, "/v1/app/launch-tokens", map[string]any{
					"agent_name": "a", "orch_id": "o", "task_id": "t", "allowed_scope": []string{"read:data:x"},
				}, tok.AccessToken).Code
			}
			if code := create(); code != http.StatusCreated {
				t.Fatalf("before removal: %d", code)
			}
			if err := tc.remove(appSvc, reg.AppID); err != nil {
				t.Fatalf("remove: %v", err)
			}
			if code := create(); code != tc.want {
				t.Errorf("after removal: got %d, want %d", code, tc.want)
			}
		})
	}
}

// failingRevoker stands for a revocation the database would not save.
type failingRevoker struct{ fail bool }

func (f *failingRevoker) Revoke(_, _ string) (int, error) {
	if f.fail {
		return 0, fmt.Errorf("%w: disk busy", revoke.ErrNotSaved)
	}
	return 1, nil
}

// The operator is told when the cancel is not permanent, and can send it again.
func TestHandleDeregisterApp_RevocationNotSaved(t *testing.T) {
	mux, appSvc := newTestAppMux(t)
	tok := getAdminToken(t, mux)
	rev := &failingRevoker{fail: true}
	appSvc.rev = rev
	reg, err := appSvc.RegisterApp("my-app", []string{"read:data:*"}, "admin", 0)
	if err != nil {
		t.Fatalf("seed: %v", err)
	}
	remove := func() int {
		return authReq(t, mux, http.MethodDelete, "/v1/admin/apps/"+reg.AppID, nil, tok).Code
	}
	if code := remove(); code != http.StatusServiceUnavailable {
		t.Fatalf("not saved: got %d, want 503", code)
	}
	rev.fail = false
	if code := remove(); code != http.StatusOK {
		t.Errorf("retry: got %d, want 200", code)
	}
}

func TestHandleRegisterApp_WithTTL(t *testing.T) {
	mux, _ := newTestAppMux(t)
	adminToken := getAdminToken(t, mux)

	body := `{"name":"ttl-app","scopes":["read:data:*"],"token_ttl":3600}`
	req := httptest.NewRequest("POST", "/v1/admin/apps", strings.NewReader(body))
	req.Header.Set("Authorization", "Bearer "+adminToken)
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)

	if w.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", w.Code, w.Body.String())
	}

	var resp struct {
		TokenTTL int `json:"token_ttl"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if resp.TokenTTL != 3600 {
		t.Fatalf("expected token_ttl 3600, got %d", resp.TokenTTL)
	}
}

func TestHandleRegisterApp_TTLOutOfBounds(t *testing.T) {
	mux, _ := newTestAppMux(t)
	adminToken := getAdminToken(t, mux)

	body := `{"name":"ttl-bad","scopes":["read:data:*"],"token_ttl":30}`
	req := httptest.NewRequest("POST", "/v1/admin/apps", strings.NewReader(body))
	req.Header.Set("Authorization", "Bearer "+adminToken)
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d: %s", w.Code, w.Body.String())
	}
}

func TestHandleRegisterApp_TTLZeroRejected(t *testing.T) {
	mux, _ := newTestAppMux(t)
	adminToken := getAdminToken(t, mux)

	body := `{"name":"ttl-zero","scopes":["read:data:*"],"token_ttl":0}`
	req := httptest.NewRequest("POST", "/v1/admin/apps", strings.NewReader(body))
	req.Header.Set("Authorization", "Bearer "+adminToken)
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for token_ttl:0, got %d: %s", w.Code, w.Body.String())
	}
}

func TestHandleRegisterApp_TTLNegativeRejected(t *testing.T) {
	mux, _ := newTestAppMux(t)
	adminToken := getAdminToken(t, mux)

	body := `{"name":"ttl-neg","scopes":["read:data:*"],"token_ttl":-1}`
	req := httptest.NewRequest("POST", "/v1/admin/apps", strings.NewReader(body))
	req.Header.Set("Authorization", "Bearer "+adminToken)
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for token_ttl:-1, got %d: %s", w.Code, w.Body.String())
	}
}

func TestHandleUpdateApp_TTLOnly(t *testing.T) {
	mux, appSvc := newTestAppMux(t)
	adminToken := getAdminToken(t, mux)

	reg, err := appSvc.RegisterApp("my-app", []string{"read:data:*"}, "admin", 0)
	if err != nil {
		t.Fatalf("seed: %v", err)
	}

	body := `{"token_ttl":7200}`
	req := httptest.NewRequest("PUT", "/v1/admin/apps/"+reg.AppID, strings.NewReader(body))
	req.Header.Set("Authorization", "Bearer "+adminToken)
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", w.Code, w.Body.String())
	}

	var resp struct {
		TokenTTL int `json:"token_ttl"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if resp.TokenTTL != 7200 {
		t.Fatalf("expected token_ttl 7200, got %d", resp.TokenTTL)
	}
}

func TestHandleUpdateApp_TTLOutOfBounds(t *testing.T) {
	mux, appSvc := newTestAppMux(t)
	adminToken := getAdminToken(t, mux)

	reg, err := appSvc.RegisterApp("my-app", []string{"read:data:*"}, "admin", 0)
	if err != nil {
		t.Fatalf("seed: %v", err)
	}

	body := `{"token_ttl":5}`
	req := httptest.NewRequest("PUT", "/v1/admin/apps/"+reg.AppID, strings.NewReader(body))
	req.Header.Set("Authorization", "Bearer "+adminToken)
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d: %s", w.Code, w.Body.String())
	}
}

// TestHandleApps_ReservedScope_400 pins the P0-6 contract for the operator's
// app routes: a reserved permission in the limit is 400 invalid_request with
// the agreed wording, on register and on update.
func TestHandleApps_ReservedScope_400(t *testing.T) {
	mux, appSvc := newTestAppMux(t)
	tok := getAdminToken(t, mux)
	reg, err := appSvc.RegisterApp("plain-app", []string{"read:data:*"}, "admin", 0)
	if err != nil {
		t.Fatalf("seed: %v", err)
	}

	cases := []struct {
		name   string
		method string
		path   string
		body   map[string]any
	}{
		{"register", http.MethodPost, "/v1/admin/apps", map[string]any{"name": "bad-app", "scopes": []string{"admin:revoke:*"}}},
		{"update", http.MethodPut, "/v1/admin/apps/" + reg.AppID, map[string]any{"scopes": []string{"read:data:*", "admin:revoke:*"}}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rec := authReq(t, mux, tc.method, tc.path, tc.body, tok)
			if rec.Code != http.StatusBadRequest {
				t.Fatalf("status = %d, want 400; body %s", rec.Code, rec.Body.String())
			}
			var p struct {
				Type   string `json:"type"`
				Detail string `json:"detail"`
			}
			if err := json.NewDecoder(rec.Body).Decode(&p); err != nil {
				t.Fatalf("decode: %v", err)
			}
			if !strings.HasSuffix(p.Type, "invalid_request") || p.Detail != "admin and app permissions cannot be in an app's limit" {
				t.Errorf("type %q detail %q, want invalid_request and the agreed wording", p.Type, p.Detail)
			}
		})
	}
}
