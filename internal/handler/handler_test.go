// SPDX-License-Identifier: LicenseRef-PolyForm-Internal-Use-1.0.0

package handler_test

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/devonartis/agentwrit/internal/admin"
	"github.com/devonartis/agentwrit/internal/audit"
	"github.com/devonartis/agentwrit/internal/authz"
	"github.com/devonartis/agentwrit/internal/authz/keyprooftest"
	"github.com/devonartis/agentwrit/internal/cfg"
	"github.com/devonartis/agentwrit/internal/deleg"
	"github.com/devonartis/agentwrit/internal/handler"
	"github.com/devonartis/agentwrit/internal/identity"
	"github.com/devonartis/agentwrit/internal/problemdetails"
	"github.com/devonartis/agentwrit/internal/revoke"
	"github.com/devonartis/agentwrit/internal/store"
	"github.com/devonartis/agentwrit/internal/token"
	"golang.org/x/crypto/bcrypt"
)

// nopRevStore is a no-op RevocationStore for tests that don't need persistence.
type nopRevStore struct{}

func (nopRevStore) SaveRevocation(_, _ string) error { return nil }

const testAdminSecret = "integration-test-secret-32bytes!"

var testAdminSecretHash string

func init() {
	hash, err := bcrypt.GenerateFromPassword([]byte(testAdminSecret), bcrypt.DefaultCost)
	if err != nil {
		panic("failed to hash test secret: " + err.Error())
	}
	testAdminSecretHash = string(hash)
}

// testBroker sets up a full HTTP mux identical to cmd/broker/main.go,
// including RequestIDMiddleware wrapping.
type testBroker struct {
	handler  http.Handler
	tknSvc   *token.TknSvc
	store    *store.SqlStore
	auditLog *audit.AuditLog
	adminSvc *admin.AdminSvc
}

func newTestBroker(t *testing.T) *testBroker {
	t.Helper()

	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatalf("generate key: %v", err)
	}

	// MaxSessionTTL: agent registration starts a session (P0-3), as
	// cfg.Load's 3600 s default does in the real broker.
	c := cfg.Cfg{
		DefaultTTL:    300,
		TrustDomain:   "test.local",
		AdminSecret:   testAdminSecret,
		MaxSessionTTL: 3600,
	}

	sqlStore := store.NewSqlStore()
	auditLog := audit.NewAuditLog(nil)
	tknSvc := token.NewTknSvc(priv, pub, c)
	revSvc := revoke.NewRevSvc(nopRevStore{})
	tknSvc.SetRevoker(revSvc) // as main.go: Verify is the only revocation check
	idSvc := identity.NewIdSvc(sqlStore, tknSvc, c.TrustDomain, auditLog, "")
	delegSvc := deleg.NewDelegSvc(tknSvc, sqlStore, auditLog, priv)
	adminSvc := admin.NewAdminSvc(testAdminSecretHash, tknSvc, sqlStore, auditLog, "", 300)

	valMw := authz.NewValMw(tknSvc, auditLog, "")

	challengeHdl := handler.NewChallengeHdl(sqlStore)
	regHdl := handler.NewRegHdl(idSvc)
	keyProof := authz.NewKeyProofChecker(sqlStore, auditLog, time.Now, kpPublicURL()) // P0-2, as main.go
	valHdl := handler.NewValHdl(tknSvc, revSvc, keyProof)
	renewHdl := handler.NewRenewHdl(tknSvc, auditLog, keyProof)
	revokeHdl := handler.NewRevokeHdl(revSvc, auditLog)
	delegHdl := handler.NewDelegHdl(delegSvc, keyProof)
	auditHdl := handler.NewAuditHdl(auditLog)
	healthHdl := handler.NewHealthHdl("test", auditLog, sqlStore)
	metricsHdl := handler.NewMetricsHdl()
	adminHdl := admin.NewAdminHdl(adminSvc, valMw, auditLog, revSvc, sqlStore)

	mux := http.NewServeMux()
	mux.Handle("GET /v1/challenge", challengeHdl)
	mux.Handle("GET /v1/health", healthHdl)
	mux.Handle("GET /v1/metrics", metricsHdl)
	mux.Handle("POST /v1/token/validate", valHdl)
	mux.Handle("POST /v1/register", regHdl)
	mux.Handle("POST /v1/token/renew", valMw.Wrap(renewHdl))
	mux.Handle("POST /v1/delegate", valMw.Wrap(delegHdl))
	mux.Handle("POST /v1/revoke",
		valMw.Wrap(valMw.RequireScope("admin:revoke:*", revokeHdl)))
	mux.Handle("GET /v1/audit/events",
		valMw.Wrap(valMw.RequireScope("admin:audit:*", auditHdl)))
	adminHdl.RegisterRoutes(mux)

	// Wrap with global middleware matching cmd/broker/main.go ordering.
	var root http.Handler = mux
	root = handler.SecurityHeaders("none")(root)
	root = problemdetails.MaxBytesBody(root)
	root = handler.LoggingMiddleware(root)
	root = problemdetails.RequestIDMiddleware(root)

	return &testBroker{
		handler:  root,
		tknSvc:   tknSvc,
		store:    sqlStore,
		auditLog: auditLog,
		adminSvc: adminSvc,
	}
}

func (b *testBroker) do(req *http.Request) *httptest.ResponseRecorder {
	rr := httptest.NewRecorder()
	b.handler.ServeHTTP(rr, req)
	return rr
}

func jsonBody(t *testing.T, v any) *bytes.Buffer {
	t.Helper()
	buf := &bytes.Buffer{}
	if err := json.NewEncoder(buf).Encode(v); err != nil {
		t.Fatalf("marshal JSON: %v", err)
	}
	return buf
}

// --- Health ---

func TestHealth(t *testing.T) {
	b := newTestBroker(t)

	req := httptest.NewRequest("GET", "/v1/health", nil)
	rr := b.do(req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rr.Code)
	}

	var resp map[string]any
	_ = json.NewDecoder(rr.Body).Decode(&resp) //nolint:errcheck // test assertion
	if resp["status"] != "ok" {
		t.Errorf("expected status=ok, got %v", resp["status"])
	}
}

func TestHealth_DBConnectedAndAuditCount(t *testing.T) {
	b := newTestBroker(t)

	// Record a couple of audit events to verify audit_events_count
	b.auditLog.Record("test_event", "agent-1", "task-1", "orch-1", "detail 1")
	b.auditLog.Record("test_event", "agent-1", "task-1", "orch-1", "detail 2")

	req := httptest.NewRequest("GET", "/v1/health", nil)
	rr := b.do(req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rr.Code)
	}

	var resp map[string]any
	if err := json.NewDecoder(rr.Body).Decode(&resp); err != nil {
		t.Fatalf("decode response: %v", err)
	}

	// db_connected should be present
	if _, ok := resp["db_connected"]; !ok {
		t.Fatal("expected db_connected in health response")
	}
	// In test broker, store has no DB initialized, so db_connected should be false
	if resp["db_connected"] != false {
		t.Errorf("expected db_connected=false in test broker, got %v", resp["db_connected"])
	}

	// audit_events_count should be present and reflect recorded events
	rawCount, ok := resp["audit_events_count"]
	if !ok {
		t.Fatal("expected audit_events_count in health response")
	}
	count, ok := rawCount.(float64)
	if !ok {
		t.Fatalf("expected audit_events_count to be a number, got %T", rawCount)
	}
	if int(count) != 2 {
		t.Errorf("expected audit_events_count=2, got %v", count)
	}
}

// --- Challenge ---

func TestChallenge(t *testing.T) {
	b := newTestBroker(t)

	req := httptest.NewRequest("GET", "/v1/challenge", nil)
	rr := b.do(req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rr.Code)
	}

	var resp map[string]any
	_ = json.NewDecoder(rr.Body).Decode(&resp) //nolint:errcheck // test assertion
	nonce, ok := resp["nonce"].(string)
	if !ok || nonce == "" {
		t.Error("expected non-empty nonce in challenge response")
	}
	if resp["expires_in"] != float64(30) {
		t.Errorf("expected expires_in=30, got %v", resp["expires_in"])
	}
}

// --- Admin Auth ---

func TestAdminAuth_Success(t *testing.T) {
	b := newTestBroker(t)

	body := jsonBody(t, map[string]string{
		"secret": testAdminSecret,
	})
	req := httptest.NewRequest("POST", "/v1/admin/auth", body)
	rr := b.do(req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rr.Code, rr.Body.String())
	}

	var resp map[string]any
	_ = json.NewDecoder(rr.Body).Decode(&resp) //nolint:errcheck // test assertion
	if resp["access_token"] == nil || resp["access_token"] == "" {
		t.Error("expected non-empty access_token")
	}
}

func TestAdminAuth_WrongSecret(t *testing.T) {
	b := newTestBroker(t)

	body := jsonBody(t, map[string]string{
		"secret": "wrong",
	})
	req := httptest.NewRequest("POST", "/v1/admin/auth", body)
	rr := b.do(req)

	if rr.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", rr.Code)
	}
}

func TestAdminAuth_LegacyShapeRejected(t *testing.T) {
	b := newTestBroker(t)

	body := jsonBody(t, map[string]string{
		"client_id":     "admin",
		"client_secret": testAdminSecret,
	})
	req := httptest.NewRequest("POST", "/v1/admin/auth", body)
	rr := b.do(req)

	if rr.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for legacy shape, got %d: %s", rr.Code, rr.Body.String())
	}
}

// --- Full registration flow ---

func getAdminToken(t *testing.T, b *testBroker) string {
	t.Helper()
	body := jsonBody(t, map[string]string{
		"secret": testAdminSecret,
	})
	req := httptest.NewRequest("POST", "/v1/admin/auth", body)
	rr := b.do(req)
	if rr.Code != http.StatusOK {
		t.Fatalf("admin auth failed: %d %s", rr.Code, rr.Body.String())
	}
	var resp map[string]any
	_ = json.NewDecoder(rr.Body).Decode(&resp) //nolint:errcheck // test helper
	return resp["access_token"].(string)
}

// testAppToken stores an app whose ceiling covers what these tests ask for and
// returns a token for it, as POST /v1/app/auth would. Launch tokens come only
// from a registered app (RM-ADMIN-LT).
func testAppToken(t *testing.T, b *testBroker) string {
	t.Helper()
	// App records need a database; the test broker otherwise runs without one
	// (TestHealth_DBConnectedAndAuditCount relies on that), so open it here.
	if !b.store.HasDB() {
		if err := b.store.InitDB(filepath.Join(t.TempDir(), "broker.db")); err != nil {
			t.Fatalf("init db: %v", err)
		}
		t.Cleanup(func() { b.store.Close() })
	}
	appID := "app-test-" + strings.ReplaceAll(t.Name(), "/", "-")
	if _, err := b.store.GetAppByID(appID); err != nil {
		now := time.Now().UTC()
		if err := b.store.SaveApp(store.AppRecord{
			AppID:            appID,
			Name:             appID,
			ClientID:         "cli-" + appID,
			ClientSecretHash: "unused",
			ScopeCeiling:     []string{"read:data:*", "write:data:*"},
			Status:           "active",
			CreatedAt:        now,
			UpdatedAt:        now,
			CreatedBy:        "admin",
			// The store's column default; 0 would refuse every launch token
			// (NEW-APP-N1).
			TokenTTL: 1800,
		}); err != nil {
			t.Fatalf("save app: %v", err)
		}
	}
	resp, err := b.tknSvc.Issue(token.IssueReq{
		Sub:   "app:" + appID,
		Scope: []string{"app:launch-tokens:*", "app:agents:*", "app:audit:read"},
		TTL:   300,
	})
	if err != nil {
		t.Fatalf("issue app token: %v", err)
	}
	return resp.AccessToken
}

// createLaunchToken creates a launch token the way production does: a
// registered app calls POST /v1/app/launch-tokens inside its ceiling.
func createLaunchToken(t *testing.T, b *testBroker) string {
	t.Helper()
	body := jsonBody(t, map[string]any{
		"agent_name":    "test-agent",
		"allowed_scope": []string{"read:data:*", "write:data:*"},
		"max_ttl":       300,
		"ttl":           30,
	})
	req := httptest.NewRequest("POST", "/v1/app/launch-tokens", body)
	req.Header.Set("Authorization", "Bearer "+testAppToken(t, b))
	rr := b.do(req)
	if rr.Code != http.StatusCreated {
		t.Fatalf("create launch token failed: %d %s", rr.Code, rr.Body.String())
	}
	var resp map[string]any
	_ = json.NewDecoder(rr.Body).Decode(&resp) //nolint:errcheck // test helper
	return resp["launch_token"].(string)
}

func getNonce(t *testing.T, b *testBroker) string {
	t.Helper()
	req := httptest.NewRequest("GET", "/v1/challenge", nil)
	rr := b.do(req)
	if rr.Code != http.StatusOK {
		t.Fatalf("challenge failed: %d", rr.Code)
	}
	var resp map[string]any
	_ = json.NewDecoder(rr.Body).Decode(&resp) //nolint:errcheck // test helper
	return resp["nonce"].(string)
}

func TestFullRegistrationFlow(t *testing.T) {
	b := newTestBroker(t)

	// Step 1: Admin auth.
	adminToken := getAdminToken(t, b)

	// Step 2: Create launch token.
	launchToken := createLaunchToken(t, b)

	// Step 3: Challenge.
	nonce := getNonce(t, b)

	// Step 4: Agent generates Ed25519 key pair and signs the nonce.
	agentPub, agentPriv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatalf("generate agent key: %v", err)
	}
	nonceBytes, err := hex.DecodeString(nonce)
	if err != nil {
		t.Fatalf("decode nonce hex: %v", err)
	}
	sig := ed25519.Sign(agentPriv, nonceBytes)

	// Step 5: Register.
	regBody := jsonBody(t, map[string]any{
		"launch_token":    launchToken,
		"nonce":           nonce,
		"public_key":      base64.StdEncoding.EncodeToString(agentPub),
		"signature":       base64.StdEncoding.EncodeToString(sig),
		"orch_id":         "orch-1",
		"task_id":         "task-1",
		"requested_scope": []string{"read:data:*"},
	})
	regReq := httptest.NewRequest("POST", "/v1/register", regBody)
	regRR := b.do(regReq)
	if regRR.Code != http.StatusOK {
		t.Fatalf("register failed: %d %s", regRR.Code, regRR.Body.String())
	}

	var regResp map[string]any
	_ = json.NewDecoder(regRR.Body).Decode(&regResp) //nolint:errcheck // test assertion
	agentToken := regResp["access_token"].(string)
	agentID := regResp["agent_id"].(string)
	if agentToken == "" {
		t.Fatal("expected non-empty agent access_token")
	}
	if agentID == "" {
		t.Fatal("expected non-empty agent_id")
	}

	// Step 6: Validate the agent token.
	valBody := validateBody(t, agentToken, agentPriv)
	valReq := httptest.NewRequest("POST", "/v1/token/validate", valBody)
	valRR := b.do(valReq)
	if valRR.Code != http.StatusOK {
		t.Fatalf("validate failed: %d %s", valRR.Code, valRR.Body.String())
	}
	var valResp map[string]any
	_ = json.NewDecoder(valRR.Body).Decode(&valResp) //nolint:errcheck // test assertion
	if valResp["valid"] != true {
		t.Errorf("expected valid=true, got %v", valResp["valid"])
	}

	// Step 7: Renew the agent token (requires Bearer auth and a proof of
	// the registered key, P0-2).
	renewReq := httptest.NewRequest("POST", "/v1/token/renew", nil)
	renewReq.Header.Set("Authorization", schemeFor(agentToken)+agentToken)
	withProof(renewReq, agentPriv, agentToken)
	renewRR := b.do(renewReq)
	if renewRR.Code != http.StatusOK {
		t.Fatalf("renew failed: %d %s", renewRR.Code, renewRR.Body.String())
	}
	var renewResp map[string]any
	_ = json.NewDecoder(renewRR.Body).Decode(&renewResp) //nolint:errcheck // test assertion
	if renewResp["access_token"] == nil || renewResp["access_token"] == "" {
		t.Error("expected non-empty renewed access_token")
	}

	// Step 8: Revoke (requires admin scope).
	revokeBody := jsonBody(t, map[string]string{
		"level":  "token",
		"target": "some-jti",
	})
	revokeReq := httptest.NewRequest("POST", "/v1/revoke", revokeBody)
	revokeReq.Header.Set("Authorization", schemeFor(adminToken)+adminToken)
	revokeRR := b.do(revokeReq)
	if revokeRR.Code != http.StatusOK {
		t.Fatalf("revoke failed: %d %s", revokeRR.Code, revokeRR.Body.String())
	}
	var revokeResp map[string]any
	_ = json.NewDecoder(revokeRR.Body).Decode(&revokeResp) //nolint:errcheck // test assertion
	if revokeResp["revoked"] != true {
		t.Errorf("expected revoked=true, got %v", revokeResp["revoked"])
	}

	// Step 9: Audit (requires admin scope).
	auditReq := httptest.NewRequest("GET", "/v1/audit/events", nil)
	auditReq.Header.Set("Authorization", schemeFor(adminToken)+adminToken)
	auditRR := b.do(auditReq)
	if auditRR.Code != http.StatusOK {
		t.Fatalf("audit failed: %d %s", auditRR.Code, auditRR.Body.String())
	}
	var auditResp map[string]any
	_ = json.NewDecoder(auditRR.Body).Decode(&auditResp) //nolint:errcheck // test assertion
	total, _ := auditResp["total"].(float64)
	if total == 0 {
		t.Error("expected audit events after registration flow")
	}
}

// TestRegister_AgentTokenWithinAppTokenTTL pins NEW-APP-N1 end to end: an app
// limited to 60 s that leaves max_ttl out gets a 60 s agent token, not the
// 300 s default.
func TestRegister_AgentTokenWithinAppTokenTTL(t *testing.T) {
	b := newTestBroker(t)
	appToken := testAppToken(t, b)
	if err := b.store.UpdateAppTTL("app-test-"+t.Name(), 60); err != nil {
		t.Fatalf("set app token_ttl: %v", err)
	}

	ltReq := httptest.NewRequest("POST", "/v1/app/launch-tokens", jsonBody(t, map[string]any{
		"agent_name":    "test-agent",
		"allowed_scope": []string{"read:data:*"},
	}))
	ltReq.Header.Set("Authorization", schemeFor(appToken)+appToken)
	ltRR := b.do(ltReq)
	if ltRR.Code != http.StatusCreated {
		t.Fatalf("create launch token failed: %d %s", ltRR.Code, ltRR.Body.String())
	}
	var ltResp map[string]any
	_ = json.NewDecoder(ltRR.Body).Decode(&ltResp) //nolint:errcheck // test assertion

	nonce := getNonce(t, b)
	agentPub, agentPriv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatalf("generate agent key: %v", err)
	}
	nonceBytes, err := hex.DecodeString(nonce)
	if err != nil {
		t.Fatalf("decode nonce hex: %v", err)
	}
	regRR := b.do(httptest.NewRequest("POST", "/v1/register", jsonBody(t, map[string]any{
		"launch_token":    ltResp["launch_token"],
		"nonce":           nonce,
		"public_key":      base64.StdEncoding.EncodeToString(agentPub),
		"signature":       base64.StdEncoding.EncodeToString(ed25519.Sign(agentPriv, nonceBytes)),
		"orch_id":         "orch-n1",
		"task_id":         "task-n1",
		"requested_scope": []string{"read:data:*"},
	})))
	if regRR.Code != http.StatusOK {
		t.Fatalf("register failed: %d %s", regRR.Code, regRR.Body.String())
	}
	var regResp map[string]any
	_ = json.NewDecoder(regRR.Body).Decode(&regResp) //nolint:errcheck // test assertion
	if regResp["expires_in"] != float64(60) {
		t.Errorf("agent expires_in = %v, want 60", regResp["expires_in"])
	}
}

// --- Token validate: invalid token ---

func TestValidate_InvalidToken(t *testing.T) {
	b := newTestBroker(t)

	body := jsonBody(t, map[string]string{"token": "not-a-valid-token"})
	req := httptest.NewRequest("POST", "/v1/token/validate", body)
	rr := b.do(req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200 (with valid=false), got %d", rr.Code)
	}
	var resp map[string]any
	_ = json.NewDecoder(rr.Body).Decode(&resp) //nolint:errcheck // test assertion
	if resp["valid"] != false {
		t.Errorf("expected valid=false for invalid token, got %v", resp["valid"])
	}
}

func TestValidate_ErrorMessageIsGeneric(t *testing.T) {
	b := newTestBroker(t)

	body := jsonBody(t, map[string]string{"token": "not-a-valid-token"})
	req := httptest.NewRequest("POST", "/v1/token/validate", body)
	rr := b.do(req)

	var resp map[string]any
	_ = json.NewDecoder(rr.Body).Decode(&resp)
	if resp["error"] != "token is invalid or expired" {
		t.Errorf("expected generic error message, got %q", resp["error"])
	}
}

func TestValidate_MissingToken(t *testing.T) {
	b := newTestBroker(t)

	body := jsonBody(t, map[string]string{"token": ""})
	req := httptest.NewRequest("POST", "/v1/token/validate", body)
	rr := b.do(req)

	if rr.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rr.Code)
	}
}

// --- Renew without auth ---

func TestRenew_NoAuth(t *testing.T) {
	b := newTestBroker(t)

	req := httptest.NewRequest("POST", "/v1/token/renew", nil)
	rr := b.do(req)

	if rr.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", rr.Code)
	}
}

// --- Revoke without admin scope ---

func TestRevoke_InsufficientScope(t *testing.T) {
	b := newTestBroker(t)

	// Issue a token with non-admin scope.
	issResp, _ := b.tknSvc.Issue(token.IssueReq{
		Sub:   "spiffe://test/agent/o/t/i",
		Scope: []string{"read:data:*"},
		TTL:   300,
	})

	body := jsonBody(t, map[string]string{"level": "token", "target": "jti"})
	req := httptest.NewRequest("POST", "/v1/revoke", body)
	req.Header.Set("Authorization", schemeFor(issResp.AccessToken)+issResp.AccessToken)
	rr := b.do(req)

	if rr.Code != http.StatusForbidden {
		t.Fatalf("expected 403, got %d: %s", rr.Code, rr.Body.String())
	}
}

// --- Audit without admin scope ---

func TestAudit_InsufficientScope(t *testing.T) {
	b := newTestBroker(t)

	issResp, _ := b.tknSvc.Issue(token.IssueReq{
		Sub:   "spiffe://test/agent/o/t/i",
		Scope: []string{"read:data:*"},
		TTL:   300,
	})

	req := httptest.NewRequest("GET", "/v1/audit/events", nil)
	req.Header.Set("Authorization", schemeFor(issResp.AccessToken)+issResp.AccessToken)
	rr := b.do(req)

	if rr.Code != http.StatusForbidden {
		t.Fatalf("expected 403, got %d: %s", rr.Code, rr.Body.String())
	}
}

// --- Delegation via HTTP ---

func TestDelegateHTTP_Success(t *testing.T) {
	b := newTestBroker(t)

	// Register two agents via the full flow.

	// Register agent 1 (delegator).
	lt1 := createLaunchToken(t, b)
	nonce1 := getNonce(t, b)
	pub1, priv1, _ := ed25519.GenerateKey(rand.Reader)
	nonceBytes1, _ := hex.DecodeString(nonce1)
	sig1 := ed25519.Sign(priv1, nonceBytes1)
	regBody1 := jsonBody(t, map[string]any{
		"launch_token":    lt1,
		"nonce":           nonce1,
		"public_key":      base64.StdEncoding.EncodeToString(pub1),
		"signature":       base64.StdEncoding.EncodeToString(sig1),
		"orch_id":         "orch-1",
		"task_id":         "task-1",
		"requested_scope": []string{"read:data:*", "write:data:*"},
	})
	regReq1 := httptest.NewRequest("POST", "/v1/register", regBody1)
	regRR1 := b.do(regReq1)
	if regRR1.Code != http.StatusOK {
		t.Fatalf("register agent 1: %d %s", regRR1.Code, regRR1.Body.String())
	}
	var regResp1 map[string]any
	_ = json.NewDecoder(regRR1.Body).Decode(&regResp1) //nolint:errcheck // test setup
	agent1Token := regResp1["access_token"].(string)

	// Register agent 2 (delegate).
	lt2 := createLaunchToken(t, b)
	nonce2 := getNonce(t, b)
	pub2, priv2, _ := ed25519.GenerateKey(rand.Reader)
	nonceBytes2, _ := hex.DecodeString(nonce2)
	sig2 := ed25519.Sign(priv2, nonceBytes2)
	regBody2 := jsonBody(t, map[string]any{
		"launch_token":    lt2,
		"nonce":           nonce2,
		"public_key":      base64.StdEncoding.EncodeToString(pub2),
		"signature":       base64.StdEncoding.EncodeToString(sig2),
		"orch_id":         "orch-1",
		"task_id":         "task-1",
		"requested_scope": []string{"read:data:*"},
	})
	regReq2 := httptest.NewRequest("POST", "/v1/register", regBody2)
	regRR2 := b.do(regReq2)
	if regRR2.Code != http.StatusOK {
		t.Fatalf("register agent 2: %d %s", regRR2.Code, regRR2.Body.String())
	}
	var regResp2 map[string]any
	_ = json.NewDecoder(regRR2.Body).Decode(&regResp2) //nolint:errcheck // test setup
	agent2ID := regResp2["agent_id"].(string)

	// Agent 1 delegates to agent 2.
	delegBody := jsonBody(t, map[string]any{
		"delegate_to": agent2ID,
		"scope":       []string{"read:data:*"},
		"ttl":         60,
	})
	delegReq := httptest.NewRequest("POST", "/v1/delegate", delegBody)
	delegReq.Header.Set("Authorization", schemeFor(agent1Token)+agent1Token)
	withProof(delegReq, priv1, agent1Token) // P0-2: agent 1 proves its key
	delegRR := b.do(delegReq)
	if delegRR.Code != http.StatusOK {
		t.Fatalf("delegate: %d %s", delegRR.Code, delegRR.Body.String())
	}

	var delegResp map[string]any
	_ = json.NewDecoder(delegRR.Body).Decode(&delegResp) //nolint:errcheck // test assertion
	if delegResp["access_token"] == nil || delegResp["access_token"] == "" {
		t.Error("expected non-empty delegated access_token")
	}
	chain, ok := delegResp["delegation_chain"].([]any)
	if !ok || len(chain) == 0 {
		t.Error("expected non-empty delegation_chain")
	}
}

// --- Metrics endpoint ---

func TestMetrics(t *testing.T) {
	b := newTestBroker(t)

	req := httptest.NewRequest("GET", "/v1/metrics", nil)
	rr := b.do(req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rr.Code)
	}
	ct := rr.Header().Get("Content-Type")
	if ct == "" {
		t.Error("expected Content-Type header on metrics response")
	}
}

// --- Register with bad nonce ---

func TestRegister_BadNonce(t *testing.T) {
	b := newTestBroker(t)

	lt := createLaunchToken(t, b)

	pub, _, _ := ed25519.GenerateKey(rand.Reader)
	regBody := jsonBody(t, map[string]any{
		"launch_token":    lt,
		"nonce":           "bad-nonce-not-in-store",
		"public_key":      base64.StdEncoding.EncodeToString(pub),
		"signature":       base64.StdEncoding.EncodeToString([]byte("fake-sig")),
		"orch_id":         "orch-1",
		"task_id":         "task-1",
		"requested_scope": []string{"read:data:*"},
	})
	req := httptest.NewRequest("POST", "/v1/register", regBody)
	rr := b.do(req)

	if rr.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d: %s", rr.Code, rr.Body.String())
	}
}

// --- Audit query params ---

func TestAudit_QueryParams(t *testing.T) {
	b := newTestBroker(t)

	// Record some events directly.
	b.auditLog.Record(audit.EventTokenIssued, "agent-x", "task-1", "orch-1", "issued")
	b.auditLog.Record(audit.EventTokenRevoked, "agent-y", "task-2", "orch-2", "revoked")

	adminToken := getAdminToken(t, b)

	// Query by event_type.
	req := httptest.NewRequest("GET", "/v1/audit/events?event_type=token_issued", nil)
	req.Header.Set("Authorization", schemeFor(adminToken)+adminToken)
	rr := b.do(req)
	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rr.Code)
	}

	var resp map[string]any
	_ = json.NewDecoder(rr.Body).Decode(&resp) //nolint:errcheck // test assertion
	events, _ := resp["events"].([]any)
	// Should include the token_issued event and possibly events from admin auth.
	found := false
	for _, e := range events {
		evt := e.(map[string]any)
		if evt["event_type"] == "token_issued" {
			found = true
		}
	}
	if !found {
		t.Error("expected to find token_issued event in filtered results")
	}

	// Query by agent_id.
	req2 := httptest.NewRequest("GET", "/v1/audit/events?agent_id=agent-x", nil)
	req2.Header.Set("Authorization", schemeFor(adminToken)+adminToken)
	rr2 := b.do(req2)
	if rr2.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rr2.Code)
	}
	var resp2 map[string]any
	_ = json.NewDecoder(rr2.Body).Decode(&resp2) //nolint:errcheck // test assertion
	total2, _ := resp2["total"].(float64)
	if total2 < 1 {
		t.Errorf("expected at least 1 event for agent-x, got %.0f", total2)
	}

	// Query with time range (since far future should return 0 matching events).
	future := time.Now().Add(24 * time.Hour).Format(time.RFC3339)
	req3 := httptest.NewRequest("GET", "/v1/audit/events?since="+future, nil)
	req3.Header.Set("Authorization", schemeFor(adminToken)+adminToken)
	rr3 := b.do(req3)
	if rr3.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rr3.Code)
	}
	var resp3 map[string]any
	_ = json.NewDecoder(rr3.Body).Decode(&resp3) //nolint:errcheck // test assertion
	total3, _ := resp3["total"].(float64)
	if total3 != 0 {
		t.Errorf("expected 0 events in far future, got %.0f", total3)
	}

	// Query by outcome.
	b.auditLog.Record(audit.EventScopeViolation, "agent-z", "task-3", "orch-3", "denied access",
		audit.WithOutcome("denied"))
	b.auditLog.Record(audit.EventTokenIssued, "agent-z", "task-3", "orch-3", "issued ok",
		audit.WithOutcome("success"))

	req4 := httptest.NewRequest("GET", "/v1/audit/events?outcome=denied", nil)
	req4.Header.Set("Authorization", schemeFor(adminToken)+adminToken)
	rr4 := b.do(req4)
	if rr4.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rr4.Code)
	}
	var resp4 map[string]any
	_ = json.NewDecoder(rr4.Body).Decode(&resp4) //nolint:errcheck // test assertion
	events4, _ := resp4["events"].([]any)
	for _, e := range events4 {
		evt := e.(map[string]any)
		if outcome, ok := evt["outcome"].(string); ok && outcome != "denied" {
			t.Errorf("expected only denied events, got outcome=%s", outcome)
		}
	}
	total4, _ := resp4["total"].(float64)
	if total4 < 1 {
		t.Errorf("expected at least 1 denied event, got %.0f", total4)
	}
}

// --- Layer 1 Security: Nonce replay rejected (HTTP level) ---

func TestRegister_NonceReplay(t *testing.T) {
	b := newTestBroker(t)

	// Get a nonce and register an agent successfully.
	lt1 := createLaunchToken(t, b)
	nonce := getNonce(t, b)
	pub, priv, _ := ed25519.GenerateKey(rand.Reader)
	nonceBytes, _ := hex.DecodeString(nonce)
	sig := ed25519.Sign(priv, nonceBytes)

	regBody := jsonBody(t, map[string]any{
		"launch_token":    lt1,
		"nonce":           nonce,
		"public_key":      base64.StdEncoding.EncodeToString(pub),
		"signature":       base64.StdEncoding.EncodeToString(sig),
		"orch_id":         "orch-1",
		"task_id":         "task-1",
		"requested_scope": []string{"read:data:*"},
	})
	regReq := httptest.NewRequest("POST", "/v1/register", regBody)
	regRR := b.do(regReq)
	if regRR.Code != http.StatusOK {
		t.Fatalf("first register: %d %s", regRR.Code, regRR.Body.String())
	}

	// Replay the same nonce with a new launch token.
	lt2 := createLaunchToken(t, b)
	pub2, priv2, _ := ed25519.GenerateKey(rand.Reader)
	sig2 := ed25519.Sign(priv2, nonceBytes)
	regBody2 := jsonBody(t, map[string]any{
		"launch_token":    lt2,
		"nonce":           nonce,
		"public_key":      base64.StdEncoding.EncodeToString(pub2),
		"signature":       base64.StdEncoding.EncodeToString(sig2),
		"orch_id":         "orch-1",
		"task_id":         "task-2",
		"requested_scope": []string{"read:data:*"},
	})
	replayReq := httptest.NewRequest("POST", "/v1/register", regBody2)
	replayRR := b.do(replayReq)

	if replayRR.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 for nonce replay, got %d: %s", replayRR.Code, replayRR.Body.String())
	}
}

// --- Layer 1 Security: Launch token replay rejected (HTTP level) ---

func TestRegister_LaunchTokenReplay(t *testing.T) {
	b := newTestBroker(t)

	// Create a single-use launch token and register with it.
	lt := createLaunchToken(t, b)
	nonce1 := getNonce(t, b)
	pub1, priv1, _ := ed25519.GenerateKey(rand.Reader)
	nonceBytes1, _ := hex.DecodeString(nonce1)
	sig1 := ed25519.Sign(priv1, nonceBytes1)
	regBody1 := jsonBody(t, map[string]any{
		"launch_token":    lt,
		"nonce":           nonce1,
		"public_key":      base64.StdEncoding.EncodeToString(pub1),
		"signature":       base64.StdEncoding.EncodeToString(sig1),
		"orch_id":         "orch-1",
		"task_id":         "task-1",
		"requested_scope": []string{"read:data:*"},
	})
	regReq1 := httptest.NewRequest("POST", "/v1/register", regBody1)
	regRR1 := b.do(regReq1)
	if regRR1.Code != http.StatusOK {
		t.Fatalf("first register: %d %s", regRR1.Code, regRR1.Body.String())
	}

	// Try to reuse the same launch token with a new nonce.
	nonce2 := getNonce(t, b)
	pub2, priv2, _ := ed25519.GenerateKey(rand.Reader)
	nonceBytes2, _ := hex.DecodeString(nonce2)
	sig2 := ed25519.Sign(priv2, nonceBytes2)
	regBody2 := jsonBody(t, map[string]any{
		"launch_token":    lt,
		"nonce":           nonce2,
		"public_key":      base64.StdEncoding.EncodeToString(pub2),
		"signature":       base64.StdEncoding.EncodeToString(sig2),
		"orch_id":         "orch-1",
		"task_id":         "task-2",
		"requested_scope": []string{"read:data:*"},
	})
	replayReq := httptest.NewRequest("POST", "/v1/register", regBody2)
	replayRR := b.do(replayReq)

	if replayRR.Code == http.StatusOK {
		t.Fatal("expected non-200 for launch token replay, but got 200")
	}
}

// TestRegister_LaunchTokenReplayAnswerUnchangedAndAudited pins NEW-BP-A8 at
// the route: the caller's answer to a reused launch token is exactly what it
// was before (401, same type and detail), and the reuse is in the audit log
// as launch_token_reused/denied.
func TestRegister_LaunchTokenReplayAnswerUnchangedAndAudited(t *testing.T) {
	b := newTestBroker(t)
	lt := createLaunchToken(t, b)

	register := func(task string) *httptest.ResponseRecorder {
		nonce := getNonce(t, b)
		pub, priv, _ := ed25519.GenerateKey(rand.Reader)
		nb, _ := hex.DecodeString(nonce)
		body := jsonBody(t, map[string]any{
			"launch_token":    lt,
			"nonce":           nonce,
			"public_key":      base64.StdEncoding.EncodeToString(pub),
			"signature":       base64.StdEncoding.EncodeToString(ed25519.Sign(priv, nb)),
			"orch_id":         "orch-1",
			"task_id":         task,
			"requested_scope": []string{"read:data:*"},
		})
		return b.do(httptest.NewRequest("POST", "/v1/register", body))
	}

	if rr := register("task-1"); rr.Code != http.StatusOK {
		t.Fatalf("first register: %d %s", rr.Code, rr.Body.String())
	}
	rr := register("task-2")
	if rr.Code != http.StatusUnauthorized {
		t.Fatalf("reuse: status %d, want 401", rr.Code)
	}
	var prob map[string]any
	if err := json.Unmarshal(rr.Body.Bytes(), &prob); err != nil {
		t.Fatalf("decode problem: %v", err)
	}
	if prob["type"] != "urn:agentwrit:error:unauthorized" {
		t.Errorf("type = %v, want urn:agentwrit:error:unauthorized", prob["type"])
	}
	if prob["detail"] != "launch token: launch token already consumed" {
		t.Errorf("detail = %v, want the unchanged text", prob["detail"])
	}
	n := 0
	for _, e := range b.auditLog.Events() {
		if e.EventType == "launch_token_reused" && e.Outcome == "denied" {
			n++
		}
	}
	if n != 1 {
		t.Errorf("launch_token_reused/denied entries = %d, want 1", n)
	}
}

// --- Layer 1 Security: RFC 7807 problem response format ---

func TestProblemResponseFormat(t *testing.T) {
	b := newTestBroker(t)

	// Trigger a 400 by sending an empty token to validate.
	body := jsonBody(t, map[string]string{"token": ""})
	req := httptest.NewRequest("POST", "/v1/token/validate", body)
	rr := b.do(req)

	if rr.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rr.Code)
	}

	ct := rr.Header().Get("Content-Type")
	if ct != "application/problem+json" {
		t.Errorf("expected Content-Type=application/problem+json, got %s", ct)
	}

	var problem map[string]any
	if err := json.NewDecoder(rr.Body).Decode(&problem); err != nil {
		t.Fatalf("decode problem response: %v", err)
	}

	// Verify required RFC 7807 fields.
	for _, field := range []string{"type", "title", "status", "detail", "instance"} {
		if problem[field] == nil {
			t.Errorf("RFC 7807: missing required field %q", field)
		}
	}
	if status, ok := problem["status"].(float64); !ok || int(status) != http.StatusBadRequest {
		t.Errorf("expected status=400 in body, got %v", problem["status"])
	}
}

// --- Layer 2: Delegation rejected for over-scope (HTTP) ---

func TestDelegateHTTP_OverScope(t *testing.T) {
	b := newTestBroker(t)
	adminToken := getAdminToken(t, b)

	// Register agent 1 with read:data:* scope only.
	agent1Token, _ := registerAgentHTTP(t, b, adminToken, []string{"read:data:*"})

	// Register agent 2.
	_, agent2ID := registerAgentHTTP(t, b, adminToken, []string{"read:data:*"})

	// Try to delegate write:data:* (agent 1 only has read:data:*).
	delegBody := jsonBody(t, map[string]any{
		"delegate_to": agent2ID,
		"scope":       []string{"write:data:*"},
		"ttl":         60,
	})
	delegReq := httptest.NewRequest("POST", "/v1/delegate", delegBody)
	delegReq.Header.Set("Authorization", schemeFor(agent1Token)+agent1Token)
	withProof(delegReq, fixtureAgentPriv, agent1Token) // P0-2
	delegRR := b.do(delegReq)

	if delegRR.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for over-scope delegation, got %d: %s", delegRR.Code, delegRR.Body.String())
	}
}

// --- Layer 2: Delegation rejected for over-depth (HTTP) ---

func TestDelegateHTTP_OverDepth(t *testing.T) {
	b := newTestBroker(t)
	adminToken := getAdminToken(t, b)

	// Register 7 agents (we need initial + 5 delegates to hit depth 5, then one more).
	agents := make([]struct {
		token string
		id    string
	}, 7)

	for i := range agents {
		token, id := registerAgentHTTP(t, b, adminToken, []string{"read:data:*"})
		agents[i].token = token
		agents[i].id = id
	}

	// Chain: agent0 -> agent1 -> agent2 -> agent3 -> agent4 -> agent5
	// Max depth is 5, so delegation from agent4 to agent5 should succeed
	// but agent5 to agent6 should fail.
	currentToken := agents[0].token
	for i := 0; i < 5; i++ {
		delegBody := jsonBody(t, map[string]any{
			"delegate_to": agents[i+1].id,
			"scope":       []string{"read:data:*"},
			"ttl":         60,
		})
		delegReq := httptest.NewRequest("POST", "/v1/delegate", delegBody)
		delegReq.Header.Set("Authorization", schemeFor(currentToken)+currentToken)
		withProof(delegReq, fixtureAgentPriv, currentToken) // P0-2
		delegRR := b.do(delegReq)
		if delegRR.Code != http.StatusOK {
			t.Fatalf("delegation %d->%d failed: %d %s", i, i+1, delegRR.Code, delegRR.Body.String())
		}
		var delegResp map[string]any
		_ = json.NewDecoder(delegRR.Body).Decode(&delegResp) //nolint:errcheck // test setup
		currentToken = delegResp["access_token"].(string)
	}

	// This delegation (depth=6) should fail.
	delegBody := jsonBody(t, map[string]any{
		"delegate_to": agents[6].id,
		"scope":       []string{"read:data:*"},
		"ttl":         60,
	})
	delegReq := httptest.NewRequest("POST", "/v1/delegate", delegBody)
	delegReq.Header.Set("Authorization", schemeFor(currentToken)+currentToken)
	withProof(delegReq, fixtureAgentPriv, currentToken) // P0-2
	delegRR := b.do(delegReq)

	if delegRR.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for over-depth delegation, got %d: %s", delegRR.Code, delegRR.Body.String())
	}
}

// --- Layer 2: Revocation at all 4 levels + denial on protected endpoints ---

func TestRevocation_TokenLevel_DeniesAccess(t *testing.T) {
	b := newTestBroker(t)
	adminToken := getAdminToken(t, b)

	// Register an agent.
	agentToken, _ := registerAgentHTTP(t, b, adminToken, []string{"read:data:*"})

	// Get the agent's JTI by validating the token.
	valBody := validateBody(t, agentToken, fixtureAgentPriv)
	valReq := httptest.NewRequest("POST", "/v1/token/validate", valBody)
	valRR := b.do(valReq)
	var valResp map[string]any
	_ = json.NewDecoder(valRR.Body).Decode(&valResp) //nolint:errcheck // test setup
	claims := valResp["claims"].(map[string]any)
	jti := claims["jti"].(string)

	// Revoke the token by JTI.
	revokeBody := jsonBody(t, map[string]string{"level": "token", "target": jti})
	revokeReq := httptest.NewRequest("POST", "/v1/revoke", revokeBody)
	revokeReq.Header.Set("Authorization", schemeFor(adminToken)+adminToken)
	revokeRR := b.do(revokeReq)
	if revokeRR.Code != http.StatusOK {
		t.Fatalf("revoke failed: %d %s", revokeRR.Code, revokeRR.Body.String())
	}

	// Revoked token should be denied on protected endpoint (renew).
	renewReq := httptest.NewRequest("POST", "/v1/token/renew", nil)
	renewReq.Header.Set("Authorization", schemeFor(agentToken)+agentToken)
	renewRR := b.do(renewReq)
	if renewRR.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 after token revocation, got %d", renewRR.Code)
	}

	// Validate endpoint should also report revoked token as invalid.
	valBody2 := validateBody(t, agentToken, fixtureAgentPriv)
	valReq2 := httptest.NewRequest("POST", "/v1/token/validate", valBody2)
	valRR2 := b.do(valReq2)
	var valResp2 map[string]any
	_ = json.NewDecoder(valRR2.Body).Decode(&valResp2) //nolint:errcheck // test assertion
	if valResp2["valid"] != false {
		t.Errorf("expected valid=false after revocation, got %v", valResp2["valid"])
	}
	assertRevokedUseAudited(t, b, claims["sub"].(string), "/v1/token/renew")
}

func TestRevocation_AgentLevel_DeniesAccess(t *testing.T) {
	b := newTestBroker(t)
	adminToken := getAdminToken(t, b)

	agentToken, agentID := registerAgentHTTP(t, b, adminToken, []string{"read:data:*"})

	// Revoke at agent level.
	revokeBody := jsonBody(t, map[string]string{"level": "agent", "target": agentID})
	revokeReq := httptest.NewRequest("POST", "/v1/revoke", revokeBody)
	revokeReq.Header.Set("Authorization", schemeFor(adminToken)+adminToken)
	b.do(revokeReq)

	// Agent's token should now be denied.
	renewReq := httptest.NewRequest("POST", "/v1/token/renew", nil)
	renewReq.Header.Set("Authorization", schemeFor(agentToken)+agentToken)
	renewRR := b.do(renewReq)
	if renewRR.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 after agent-level revocation, got %d", renewRR.Code)
	}
	assertRevokedUseAudited(t, b, agentID, "/v1/token/renew")
}

func TestRevocation_TaskLevel_DeniesAccess(t *testing.T) {
	b := newTestBroker(t)
	adminToken := getAdminToken(t, b)

	agentToken, _ := registerAgentHTTP(t, b, adminToken, []string{"read:data:*"})

	// Get the task_id from the token claims.
	valBody := validateBody(t, agentToken, fixtureAgentPriv)
	valReq := httptest.NewRequest("POST", "/v1/token/validate", valBody)
	valRR := b.do(valReq)
	var valResp map[string]any
	_ = json.NewDecoder(valRR.Body).Decode(&valResp) //nolint:errcheck // test setup
	claims := valResp["claims"].(map[string]any)
	taskID := claims["task_id"].(string)

	// Revoke at task level.
	revokeBody := jsonBody(t, map[string]string{"level": "task", "target": taskID})
	revokeReq := httptest.NewRequest("POST", "/v1/revoke", revokeBody)
	revokeReq.Header.Set("Authorization", schemeFor(adminToken)+adminToken)
	b.do(revokeReq)

	renewReq := httptest.NewRequest("POST", "/v1/token/renew", nil)
	renewReq.Header.Set("Authorization", schemeFor(agentToken)+agentToken)
	renewRR := b.do(renewReq)
	if renewRR.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 after task-level revocation, got %d", renewRR.Code)
	}
	assertRevokedUseAudited(t, b, claims["sub"].(string), "/v1/token/renew")
}

func TestRevocation_ChainLevel_DeniesAccess(t *testing.T) {
	b := newTestBroker(t)
	adminToken := getAdminToken(t, b)

	// Register two agents, delegate from agent1 to agent2.
	agent1Token, agent1ID := registerAgentHTTP(t, b, adminToken, []string{"read:data:*"})
	_, agent2ID := registerAgentHTTP(t, b, adminToken, []string{"read:data:*"})

	delegBody := jsonBody(t, map[string]any{
		"delegate_to": agent2ID,
		"scope":       []string{"read:data:*"},
		"ttl":         60,
	})
	delegReq := httptest.NewRequest("POST", "/v1/delegate", delegBody)
	delegReq.Header.Set("Authorization", schemeFor(agent1Token)+agent1Token)
	withProof(delegReq, fixtureAgentPriv, agent1Token) // P0-2
	delegRR := b.do(delegReq)
	if delegRR.Code != http.StatusOK {
		t.Fatalf("delegate: %d %s", delegRR.Code, delegRR.Body.String())
	}
	var delegResp map[string]any
	_ = json.NewDecoder(delegRR.Body).Decode(&delegResp) //nolint:errcheck // test setup
	delegatedToken := delegResp["access_token"].(string)

	// Revoke the chain by root delegator (agent1ID).
	revokeBody := jsonBody(t, map[string]string{"level": "chain", "target": agent1ID})
	revokeReq := httptest.NewRequest("POST", "/v1/revoke", revokeBody)
	revokeReq.Header.Set("Authorization", schemeFor(adminToken)+adminToken)
	b.do(revokeReq)

	// The delegated token should be denied by the revocation check itself.
	// Renew answers 403 to every delegated token (P0-7 D3), so the audit
	// event is what proves the middleware refused it as revoked.
	renewReq := httptest.NewRequest("POST", "/v1/token/renew", nil)
	renewReq.Header.Set("Authorization", schemeFor(delegatedToken)+delegatedToken)
	renewRR := b.do(renewReq)
	if renewRR.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 after chain-level revocation, got %d", renewRR.Code)
	}
	assertRevokedUseAudited(t, b, agent2ID, "/v1/token/renew")
}

// assertRevokedUseAudited checks that the audit log names whose revoked token
// was presented, once, and does not also file it as an ordinary failure.
func assertRevokedUseAudited(t *testing.T, b *testBroker, agentID, path string) {
	t.Helper()
	var revoked int
	for _, e := range b.auditLog.Events() {
		if e.Resource != path {
			continue
		}
		switch e.EventType {
		case audit.EventTokenRevokedAccess:
			revoked++
			if e.AgentID != agentID {
				t.Errorf("event names %q, want %q", e.AgentID, agentID)
			}
		case audit.EventTokenAuthFailed:
			t.Errorf("revoked use also logged as %s: %s", e.EventType, e.Detail)
		}
	}
	if revoked != 1 {
		t.Errorf("%d token_revoked_access events for %s, want 1", revoked, path)
	}
}

// --- Layer 2: Metrics endpoint exposes counters after flows ---

func TestMetrics_AfterExercisedFlows(t *testing.T) {
	b := newTestBroker(t)
	adminToken := getAdminToken(t, b)

	// Exercise: registration flow.
	registerAgentHTTP(t, b, adminToken, []string{"read:data:*"})

	// Exercise: revocation.
	revokeBody := jsonBody(t, map[string]string{"level": "token", "target": "test-jti-metrics"})
	revokeReq := httptest.NewRequest("POST", "/v1/revoke", revokeBody)
	revokeReq.Header.Set("Authorization", schemeFor(adminToken)+adminToken)
	b.do(revokeReq)

	// Fetch metrics.
	metricsReq := httptest.NewRequest("GET", "/v1/metrics", nil)
	metricsRR := b.do(metricsReq)
	if metricsRR.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", metricsRR.Code)
	}

	body := metricsRR.Body.String()

	// Check for expected Prometheus metric names.
	expectedMetrics := []string{
		"agentwrit_tokens_issued_total",
		"agentwrit_tokens_revoked_total",
		"agentwrit_registrations_total",
		"agentwrit_admin_auth_total",
	}
	for _, metric := range expectedMetrics {
		if !strings.Contains(body, metric) {
			t.Errorf("expected metric %q in metrics output", metric)
		}
	}
}

// --- Layer 2: Scope escalation rejected at registration HTTP level ---

func TestRegister_ScopeEscalation(t *testing.T) {
	b := newTestBroker(t)

	// Create a launch token that only allows read:data:*
	body := jsonBody(t, map[string]any{
		"agent_name":    "limited-agent",
		"allowed_scope": []string{"read:data:*"},
		"max_ttl":       300,
		"ttl":           30,
	})
	req := httptest.NewRequest("POST", "/v1/app/launch-tokens", body)
	req.Header.Set("Authorization", "Bearer "+testAppToken(t, b))
	rr := b.do(req)
	if rr.Code != http.StatusCreated {
		t.Fatalf("create launch token: %d %s", rr.Code, rr.Body.String())
	}
	var ltResp map[string]any
	_ = json.NewDecoder(rr.Body).Decode(&ltResp) //nolint:errcheck // test setup
	lt := ltResp["launch_token"].(string)

	// Try to register requesting write:data:* (escalation).
	nonce := getNonce(t, b)
	pub, priv, _ := ed25519.GenerateKey(rand.Reader)
	nonceBytes, _ := hex.DecodeString(nonce)
	sig := ed25519.Sign(priv, nonceBytes)

	regBody := jsonBody(t, map[string]any{
		"launch_token":    lt,
		"nonce":           nonce,
		"public_key":      base64.StdEncoding.EncodeToString(pub),
		"signature":       base64.StdEncoding.EncodeToString(sig),
		"orch_id":         "orch-1",
		"task_id":         "task-1",
		"requested_scope": []string{"write:data:*"},
	})
	regReq := httptest.NewRequest("POST", "/v1/register", regBody)
	regRR := b.do(regReq)

	if regRR.Code == http.StatusOK {
		t.Fatal("expected non-200 for scope escalation, but got 200")
	}
}

// --- Helper: register an agent through the full HTTP flow ---

func registerAgentHTTP(t *testing.T, b *testBroker, _ string, scope []string) (agentToken, agentID string) {
	t.Helper()

	lt := createLaunchToken(t, b)
	nonce := getNonce(t, b)
	// Every agent registered here uses the fixture key, so a test can sign
	// a proof (P0-2) for any agent's token, delegated ones included, with
	// fixtureAgentPriv.
	priv := fixtureAgentPriv
	pub := priv.Public().(ed25519.PublicKey)
	nonceBytes, _ := hex.DecodeString(nonce)
	sig := ed25519.Sign(priv, nonceBytes)

	regBody := jsonBody(t, map[string]any{
		"launch_token":    lt,
		"nonce":           nonce,
		"public_key":      base64.StdEncoding.EncodeToString(pub),
		"signature":       base64.StdEncoding.EncodeToString(sig),
		"orch_id":         "orch-1",
		"task_id":         "task-1",
		"requested_scope": scope,
	})
	regReq := httptest.NewRequest("POST", "/v1/register", regBody)
	regRR := b.do(regReq)
	if regRR.Code != http.StatusOK {
		t.Fatalf("register agent: %d %s", regRR.Code, regRR.Body.String())
	}
	var regResp map[string]any
	_ = json.NewDecoder(regRR.Body).Decode(&regResp) //nolint:errcheck // test helper
	return regResp["access_token"].(string), regResp["agent_id"].(string)
}

// --- Middleware integration ---

func TestRequestIDPropagation(t *testing.T) {
	b := newTestBroker(t)

	t.Run("auto-generated when absent", func(t *testing.T) {
		req := httptest.NewRequest("GET", "/v1/health", nil)
		rr := b.do(req)
		if rr.Code != http.StatusOK {
			t.Fatalf("health: %d", rr.Code)
		}
		rid := rr.Header().Get("X-Request-ID")
		if rid == "" {
			t.Fatal("expected X-Request-ID header in response")
		}
	})

	t.Run("echoed when provided", func(t *testing.T) {
		req := httptest.NewRequest("GET", "/v1/health", nil)
		req.Header.Set("X-Request-ID", "client-trace-42")
		rr := b.do(req)
		if rr.Code != http.StatusOK {
			t.Fatalf("health: %d", rr.Code)
		}
		if got := rr.Header().Get("X-Request-ID"); got != "client-trace-42" {
			t.Fatalf("X-Request-ID = %q, want %q", got, "client-trace-42")
		}
	})

	t.Run("present in RFC7807 error response", func(t *testing.T) {
		// Use /v1/token/validate (no auth required) with invalid body to trigger 400.
		req := httptest.NewRequest("POST", "/v1/token/validate", strings.NewReader("not-json"))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-Request-ID", "err-trace-99")
		rr := b.do(req)
		if rr.Code != http.StatusBadRequest {
			t.Fatalf("expected 400, got %d: %s", rr.Code, rr.Body.String())
		}
		var prob map[string]any
		if err := json.NewDecoder(rr.Body).Decode(&prob); err != nil {
			t.Fatalf("decode problem: %v", err)
		}
		if rid, ok := prob["request_id"].(string); !ok || rid != "err-trace-99" {
			t.Fatalf("problem request_id = %v, want %q", prob["request_id"], "err-trace-99")
		}
	})
}

func TestMethodRestriction(t *testing.T) {
	b := newTestBroker(t)

	tests := []struct {
		method string
		path   string
	}{
		{"DELETE", "/v1/register"},
		{"PATCH", "/v1/token/renew"},
		{"GET", "/v1/revoke"},
	}

	for _, tc := range tests {
		t.Run(tc.method+" "+tc.path, func(t *testing.T) {
			req := httptest.NewRequest(tc.method, tc.path, nil)
			rr := b.do(req)
			if rr.Code != http.StatusMethodNotAllowed {
				t.Fatalf("%s %s: got %d, want 405", tc.method, tc.path, rr.Code)
			}
		})
	}
}

// --- SEC-L2b H4: Renew error response must be generic ---

func TestRenew_ErrorMessageIsGeneric(t *testing.T) {
	b := newTestBroker(t)

	adminToken := getAdminToken(t, b)
	_, _ = registerAgentHTTP(t, b, adminToken, []string{"read:data:foo"})

	// Tamper the token to force a rejection
	tamperedToken := "eyJhbGciOiJIUzI1NiJ9.tampered.signature"

	req := httptest.NewRequest("POST", "/v1/token/renew", nil)
	req.Header.Set("Authorization", schemeFor(tamperedToken)+tamperedToken)
	rr := b.do(req)

	// ValMw rejects before RenewHdl — must be 401
	if rr.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", rr.Code)
	}
	body := rr.Body.String()
	// Response must not leak internal error details
	if strings.Contains(body, "signature") || strings.Contains(body, "segment") {
		t.Errorf("response leaks error details: %s", body)
	}
}

func TestRenew_DirectErrorMessageIsGeneric(t *testing.T) {
	// Build a tknSvc and issue a valid token so we have a real JWT to present.
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatalf("generate key: %v", err)
	}
	c := cfg.Cfg{DefaultTTL: 300, TrustDomain: "test.local", MaxSessionTTL: 3600}
	tknSvc := token.NewTknSvc(priv, pub, c)

	// StartSession so Renew reaches the failing revoker instead of stopping
	// at the no-session check (P0-3), which would also answer 401.
	issueResp, err := tknSvc.Issue(token.IssueReq{
		Sub:          "spiffe://test.local/agent/orch-1/task-1/abc",
		Scope:        []string{"read:data:*"},
		TaskId:       "task-1",
		OrchId:       "orch-1",
		StartSession: true,
		// Bound, with a proof below, so the request reaches Renew (P0-2).
		Cnf: fixtureCnf(),
	})
	if err != nil {
		t.Fatalf("Issue: %v", err)
	}

	// Install a revoker whose RevokeByJTI always fails.
	// This causes tknSvc.Renew() to return an error even for a valid token,
	// which forces RenewHdl's error branch to execute.
	tknSvc.SetRevoker(&failingRevoker{})

	// Construct RenewHdl directly — bypassing ValMw so we reach RenewHdl's
	// own error handling (not ValMw's).
	hdl := handler.NewRenewHdl(tknSvc, nil, fixtureKeyProof())

	// Verify the token with a fresh svc (no failing revoker) to get valid claims.
	// ValMw normally injects claims into context; we replicate that here directly.
	verifyOnlySvc := token.NewTknSvc(priv, pub, c)
	claims, err := verifyOnlySvc.Verify(issueResp.AccessToken)
	if err != nil {
		t.Fatalf("Verify: %v", err)
	}

	req := httptest.NewRequest("POST", "/v1/token/renew", nil)
	req.Header.Set("Authorization", schemeFor(issueResp.AccessToken)+issueResp.AccessToken)
	withProof(req, fixtureAgentPriv, issueResp.AccessToken)
	ctx := authz.ContextWithClaims(context.Background(), claims)
	req = req.WithContext(ctx)

	w := httptest.NewRecorder()
	hdl.ServeHTTP(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 from RenewHdl error branch, got %d (body: %s)", w.Code, w.Body.String())
	}

	var pd map[string]any
	if err := json.NewDecoder(w.Body).Decode(&pd); err != nil {
		t.Fatalf("decode problem-details: %v", err)
	}
	detail, _ := pd["detail"].(string)
	if detail != "token renewal failed" {
		t.Errorf("RenewHdl error branch: expected generic detail %q, got %q", "token renewal failed", detail)
	}
}

// failingRevoker is a token.Revoker whose RevokeByJTI always returns an error,
// forcing tknSvc.Renew() to fail and exercising RenewHdl's error branch.
type failingRevoker struct{}

func (failingRevoker) RevokeByJTI(_ string) error        { return errors.New("simulated store failure") }
func (failingRevoker) IsRevoked(_ *token.TknClaims) bool { return false }

// --- SEC-L2b H1/H7: Security headers present on all responses ---

func TestSecurityHeaders_PresentOnAllResponses(t *testing.T) {
	b := newTestBroker(t)

	endpoints := []struct {
		method string
		path   string
	}{
		{"GET", "/v1/health"},
		{"GET", "/v1/metrics"},
		{"POST", "/v1/token/validate"},
	}
	for _, ep := range endpoints {
		req := httptest.NewRequest(ep.method, ep.path, nil)
		rr := b.do(req)
		for _, h := range []string{"X-Content-Type-Options", "X-Frame-Options"} {
			if rr.Header().Get(h) == "" {
				t.Errorf("%s %s: missing header %s", ep.method, ep.path, h)
			}
		}
	}
}

func TestGlobalBodyLimit_OversizedPayload(t *testing.T) {
	b := newTestBroker(t)

	// 1MB + 1 byte body
	oversized := make([]byte, 1<<20+1)
	req := httptest.NewRequest("POST", "/v1/token/validate", bytes.NewReader(oversized))
	rr := b.do(req)

	if rr.Code != http.StatusRequestEntityTooLarge {
		t.Errorf("expected 413, got %d", rr.Code)
	}
}

// validateBody is what an outside service sends to validate for a key-bound
// token (P2-1): the token, the agent's proof and the request it served.
func validateBody(t *testing.T, tok string, priv ed25519.PrivateKey) *bytes.Buffer {
	t.Helper()
	const svc = "https://service.test/data"
	return jsonBody(t, map[string]string{
		"token": tok, "method": "GET", "url": svc,
		"proof": keyprooftest.New(priv, "GET", svc, tok, time.Now()),
	})
}
