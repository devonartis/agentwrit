// SPDX-License-Identifier: LicenseRef-PolyForm-Internal-Use-1.0.0

package identity

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/devonartis/agentwrit/internal/audit"
	"github.com/devonartis/agentwrit/internal/cfg"
	"github.com/devonartis/agentwrit/internal/store"
	"github.com/devonartis/agentwrit/internal/token"
	"github.com/prometheus/client_golang/prometheus"
)

func setupIdSvc(t *testing.T) (*IdSvc, *store.SqlStore, *audit.AuditLog) {
	t.Helper()

	sqlStore := store.NewSqlStore()
	// Registration checks that the launch token's app still exists.
	if err := sqlStore.InitDB(filepath.Join(t.TempDir(), "test.db")); err != nil {
		t.Fatalf("InitDB: %v", err)
	}
	t.Cleanup(func() { sqlStore.Close() })
	for _, id := range []string{"app-weather-bot-abc123", "app-old", "app-audit-test", "app-1"} {
		if err := sqlStore.SaveApp(store.AppRecord{AppID: id, Name: id, ClientID: id, ClientSecretHash: "h", Status: "active", ScopeCeiling: []string{"read:data:*", "write:data:*", "read:Customers:*", "read:Weather:*"}, TokenTTL: 1800}); err != nil {
			t.Fatalf("SaveApp: %v", err)
		}
	}
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatalf("generate key: %v", err)
	}

	// MaxSessionTTL: registration starts a session (P0-3) and refuses to
	// issue without a configured limit.
	c := cfg.Cfg{
		Port:          "8080",
		LogLevel:      "quiet",
		TrustDomain:   "test.local",
		Issuer:        "test-issuer",
		DefaultTTL:    300,
		MaxSessionTTL: 3600,
	}
	tknSvc := token.NewTknSvc(priv, pub, c)
	auditLog := audit.NewAuditLog(nil)
	idSvc := NewIdSvc(sqlStore, tknSvc, "test.local", auditLog, "")

	return idSvc, sqlStore, auditLog
}

func createLaunchToken(t *testing.T, s *store.SqlStore, allowedScope []string) string {
	t.Helper()

	tokenVal := make([]byte, 16)
	if _, err := rand.Read(tokenVal); err != nil {
		t.Fatal(err)
	}
	tok := hex.EncodeToString(tokenVal)

	err := s.SaveLaunchToken(store.LaunchTokenRecord{
		Token:        tok,
		AgentName:    "test-agent",
		OrchID:       "orch-lt",
		TaskID:       "task-lt",
		AllowedScope: allowedScope,
		MaxTTL:       300,
		SingleUse:    true,
		CreatedAt:    time.Now(),
		ExpiresAt:    time.Now().Add(30 * time.Second),
		CreatedBy:    "admin:orchestrator",
	})
	if err != nil {
		t.Fatalf("save launch token: %v", err)
	}

	return tok
}

func signNonce(t *testing.T, nonce string, privKey ed25519.PrivateKey) (pubB64, sigB64 string) {
	t.Helper()
	nonceBytes, err := hex.DecodeString(nonce)
	if err != nil {
		nonceBytes = []byte(nonce)
	}
	sig := ed25519.Sign(privKey, nonceBytes)
	pubB64 = base64.StdEncoding.EncodeToString(privKey.Public().(ed25519.PublicKey))
	sigB64 = base64.StdEncoding.EncodeToString(sig)
	return
}

func TestRegisterSuccess(t *testing.T) {
	idSvc, sqlStore, auditLog := setupIdSvc(t)

	// Create launch token and nonce
	lt := createLaunchToken(t, sqlStore, []string{"read:Customers:*"})
	nonce := sqlStore.CreateNonce()

	// Generate agent key pair
	_, agentPriv, _ := ed25519.GenerateKey(rand.Reader)
	pubB64, sigB64 := signNonce(t, nonce, agentPriv)

	resp, err := idSvc.Register(RegisterReq{
		LaunchToken:    lt,
		Nonce:          nonce,
		PublicKey:      pubB64,
		Signature:      sigB64,
		RequestedScope: []string{"read:Customers:12345"},
	})
	if err != nil {
		t.Fatalf("Register: %v", err)
	}

	if resp.AgentID == "" {
		t.Error("agent_id is empty")
	}
	if resp.AccessToken == "" {
		t.Error("access_token is empty")
	}
	if resp.ExpiresIn != 300 {
		t.Errorf("expires_in = %d, want 300", resp.ExpiresIn)
	}

	// Verify agent ID is a valid SPIFFE ID
	orchID, taskID, _, err := ParseSpiffeId(resp.AgentID)
	if err != nil {
		t.Fatalf("parse SPIFFE ID: %v", err)
	}
	if orchID != "orch-lt" {
		t.Errorf("orchID = %q, want orch-lt", orchID)
	}
	if taskID != "task-lt" {
		t.Errorf("taskID = %q, want task-lt", taskID)
	}

	// Verify audit events were recorded
	events := auditLog.Events()
	if len(events) < 2 {
		t.Fatalf("expected at least 2 audit events, got %d", len(events))
	}

	foundRegistered := false
	foundTokenIssued := false
	for _, e := range events {
		if e.EventType == "agent_registered" {
			foundRegistered = true
		}
		if e.EventType == "token_issued" {
			foundTokenIssued = true
		}
	}
	if !foundRegistered {
		t.Error("missing agent_registered audit event")
	}
	if !foundTokenIssued {
		t.Error("missing token_issued audit event")
	}
}

func TestRegisterScopeViolation(t *testing.T) {
	idSvc, sqlStore, _ := setupIdSvc(t)

	lt := createLaunchToken(t, sqlStore, []string{"read:Customers:12345"})
	nonce := sqlStore.CreateNonce()

	_, agentPriv, _ := ed25519.GenerateKey(rand.Reader)
	pubB64, sigB64 := signNonce(t, nonce, agentPriv)

	// Request broader scope than allowed (wildcard vs specific)
	_, err := idSvc.Register(RegisterReq{
		LaunchToken:    lt,
		Nonce:          nonce,
		PublicKey:      pubB64,
		Signature:      sigB64,
		RequestedScope: []string{"read:Customers:*"},
	})
	if err != ErrScopeViolation {
		t.Errorf("expected ErrScopeViolation, got %v", err)
	}

	// Verify launch token was NOT consumed
	_, err = sqlStore.GetLaunchToken(lt)
	if err != nil {
		t.Error("launch token should NOT be consumed after scope violation")
	}
}

func TestRegisterDifferentActionViolation(t *testing.T) {
	idSvc, sqlStore, _ := setupIdSvc(t)

	lt := createLaunchToken(t, sqlStore, []string{"read:Customers:*"})
	nonce := sqlStore.CreateNonce()

	_, agentPriv, _ := ed25519.GenerateKey(rand.Reader)
	pubB64, sigB64 := signNonce(t, nonce, agentPriv)

	_, err := idSvc.Register(RegisterReq{
		LaunchToken:    lt,
		Nonce:          nonce,
		PublicKey:      pubB64,
		Signature:      sigB64,
		RequestedScope: []string{"write:Customers:*"},
	})
	if err != ErrScopeViolation {
		t.Errorf("expected ErrScopeViolation, got %v", err)
	}
}

func TestRegisterInvalidSignature(t *testing.T) {
	idSvc, sqlStore, _ := setupIdSvc(t)

	lt := createLaunchToken(t, sqlStore, []string{"read:Customers:*"})
	nonce := sqlStore.CreateNonce()

	_, agentPriv, _ := ed25519.GenerateKey(rand.Reader)
	pubB64, _ := signNonce(t, nonce, agentPriv)

	// Use a different key to sign (wrong signature)
	_, wrongPriv, _ := ed25519.GenerateKey(rand.Reader)
	_, wrongSigB64 := signNonce(t, nonce, wrongPriv)

	_, err := idSvc.Register(RegisterReq{
		LaunchToken:    lt,
		Nonce:          nonce,
		PublicKey:      pubB64,
		Signature:      wrongSigB64,
		RequestedScope: []string{"read:Customers:12345"},
	})
	if err != ErrInvalidSignature {
		t.Errorf("expected ErrInvalidSignature, got %v", err)
	}
}

func TestRegisterMissingFields(t *testing.T) {
	idSvc, _, _ := setupIdSvc(t)

	_, err := idSvc.Register(RegisterReq{})
	if err == nil {
		t.Error("expected error for empty request")
	}
}

func TestRegister_AgentInheritsAppIDFromLaunchToken(t *testing.T) {
	idSvc, sqlStore, _ := setupIdSvc(t)

	// Create a launch token WITH an AppID (app-created)
	tokenVal := make([]byte, 16)
	if _, err := rand.Read(tokenVal); err != nil {
		t.Fatal(err)
	}
	tok := hex.EncodeToString(tokenVal)

	err := sqlStore.SaveLaunchToken(store.LaunchTokenRecord{
		OrchID: "orch-lt", TaskID: "task-lt",
		Token:        tok,
		AgentName:    "weather-agent",
		AllowedScope: []string{"read:Weather:*"},
		MaxTTL:       300,
		SingleUse:    true,
		CreatedAt:    time.Now(),
		ExpiresAt:    time.Now().Add(30 * time.Second),
		CreatedBy:    "app:app-weather-bot-abc123",
		AppID:        "app-weather-bot-abc123",
	})
	if err != nil {
		t.Fatalf("save launch token: %v", err)
	}

	nonce := sqlStore.CreateNonce()
	_, agentPriv, _ := ed25519.GenerateKey(rand.Reader)
	pubB64, sigB64 := signNonce(t, nonce, agentPriv)

	resp, err := idSvc.Register(RegisterReq{
		LaunchToken:    tok,
		Nonce:          nonce,
		PublicKey:      pubB64,
		Signature:      sigB64,
		RequestedScope: []string{"read:Weather:12345"},
	})
	if err != nil {
		t.Fatalf("Register: %v", err)
	}

	// Verify the agent record inherited the AppID
	agent, err := sqlStore.GetAgent(resp.AgentID)
	if err != nil {
		t.Fatalf("GetAgent: %v", err)
	}
	if agent.AppID != "app-weather-bot-abc123" {
		t.Errorf("agent.AppID = %q, want %q", agent.AppID, "app-weather-bot-abc123")
	}
}

func TestRegister_AdminLaunchTokenAgentHasNoAppID(t *testing.T) {
	idSvc, sqlStore, _ := setupIdSvc(t)

	// Create a launch token WITHOUT an AppID (admin-created)
	lt := createLaunchToken(t, sqlStore, []string{"read:Customers:*"})

	nonce := sqlStore.CreateNonce()
	_, agentPriv, _ := ed25519.GenerateKey(rand.Reader)
	pubB64, sigB64 := signNonce(t, nonce, agentPriv)

	resp, err := idSvc.Register(RegisterReq{
		LaunchToken:    lt,
		Nonce:          nonce,
		PublicKey:      pubB64,
		Signature:      sigB64,
		RequestedScope: []string{"read:Customers:12345"},
	})
	if err != nil {
		t.Fatalf("Register: %v", err)
	}

	// Verify the agent record has empty AppID
	agent, err := sqlStore.GetAgent(resp.AgentID)
	if err != nil {
		t.Fatalf("GetAgent: %v", err)
	}
	if agent.AppID != "" {
		t.Errorf("agent.AppID = %q, want empty string", agent.AppID)
	}
}

func TestRegisterLaunchTokenConsumed(t *testing.T) {
	idSvc, sqlStore, _ := setupIdSvc(t)

	lt := createLaunchToken(t, sqlStore, []string{"read:Customers:*"})

	// Register first time
	nonce1 := sqlStore.CreateNonce()
	_, agentPriv, _ := ed25519.GenerateKey(rand.Reader)
	pubB64, sigB64 := signNonce(t, nonce1, agentPriv)

	_, err := idSvc.Register(RegisterReq{
		LaunchToken:    lt,
		Nonce:          nonce1,
		PublicKey:      pubB64,
		Signature:      sigB64,
		RequestedScope: []string{"read:Customers:12345"},
	})
	if err != nil {
		t.Fatalf("first Register: %v", err)
	}

	// Try to register again with same launch token
	nonce2 := sqlStore.CreateNonce()
	pubB64_2, sigB64_2 := signNonce(t, nonce2, agentPriv)

	_, err = idSvc.Register(RegisterReq{
		LaunchToken:    lt,
		Nonce:          nonce2,
		PublicKey:      pubB64_2,
		Signature:      sigB64_2,
		RequestedScope: []string{"read:Customers:12345"},
	})
	if err == nil {
		t.Error("expected error for consumed launch token")
	}
}

// TestRegister_StoredReusableLaunchTokenWorksOnce pins P3-2: every launch
// token is consumed on the first successful registration, whatever its stored
// single-use flag says. The app route no longer creates reusable launch tokens;
// this covers a record that carries SingleUse=false anyway (launch tokens live
// only in memory, so the only source is a direct store write, as here), so no
// code path honors "reusable".
func TestRegister_StoredReusableLaunchTokenWorksOnce(t *testing.T) {
	idSvc, sqlStore, _ := setupIdSvc(t)

	tokenVal := make([]byte, 16)
	if _, err := rand.Read(tokenVal); err != nil {
		t.Fatal(err)
	}
	lt := hex.EncodeToString(tokenVal)
	if err := sqlStore.SaveLaunchToken(store.LaunchTokenRecord{
		OrchID: "orch-lt", TaskID: "task-lt",
		Token:        lt,
		AgentName:    "old-reusable",
		AllowedScope: []string{"read:Customers:*"},
		MaxTTL:       300,
		SingleUse:    false,
		CreatedAt:    time.Now(),
		ExpiresAt:    time.Now().Add(30 * time.Second),
		CreatedBy:    "app:app-old",
		AppID:        "app-old",
	}); err != nil {
		t.Fatalf("save launch token: %v", err)
	}

	register := func(task string) error {
		nonce := sqlStore.CreateNonce()
		_, agentPriv, _ := ed25519.GenerateKey(rand.Reader)
		pubB64, sigB64 := signNonce(t, nonce, agentPriv)
		_, err := idSvc.Register(RegisterReq{
			LaunchToken: lt, Nonce: nonce, PublicKey: pubB64, Signature: sigB64, RequestedScope: []string{"read:Customers:12345"},
		})
		return err
	}

	if err := register("task-first"); err != nil {
		t.Fatalf("first registration: %v", err)
	}
	if err := register("task-second"); !errors.Is(err, store.ErrTokenConsumed) {
		t.Fatalf("second registration with the same launch token: err = %v, want store.ErrTokenConsumed", err)
	}
}

// --- Audit: app_id in registration events ---

func TestRegister_AuditIncludesAppID(t *testing.T) {
	idSvc, sqlStore, auditLog := setupIdSvc(t)

	// Create a launch token WITH an AppID (app-created)
	tokenVal := make([]byte, 16)
	if _, err := rand.Read(tokenVal); err != nil {
		t.Fatal(err)
	}
	tok := hex.EncodeToString(tokenVal)

	err := sqlStore.SaveLaunchToken(store.LaunchTokenRecord{
		OrchID: "orch-lt", TaskID: "task-lt",
		Token:        tok,
		AgentName:    "audit-agent",
		AllowedScope: []string{"read:Customers:*"},
		MaxTTL:       300,
		SingleUse:    true,
		CreatedAt:    time.Now(),
		ExpiresAt:    time.Now().Add(30 * time.Second),
		CreatedBy:    "app:app-audit-test",
		AppID:        "app-audit-test",
	})
	if err != nil {
		t.Fatalf("save launch token: %v", err)
	}

	nonce := sqlStore.CreateNonce()
	_, agentPriv, _ := ed25519.GenerateKey(rand.Reader)
	pubB64, sigB64 := signNonce(t, nonce, agentPriv)

	_, err = idSvc.Register(RegisterReq{
		LaunchToken:    tok,
		Nonce:          nonce,
		PublicKey:      pubB64,
		Signature:      sigB64,
		RequestedScope: []string{"read:Customers:12345"},
	})
	if err != nil {
		t.Fatalf("Register: %v", err)
	}

	events := auditLog.Events()
	foundRegistered := false
	foundTokenIssued := false
	for _, e := range events {
		if e.EventType == "agent_registered" {
			foundRegistered = true
			if !strings.Contains(e.Detail, "app_id=app-audit-test") {
				t.Errorf("agent_registered detail should contain app_id=app-audit-test, got: %s", e.Detail)
			}
		}
		if e.EventType == "token_issued" {
			foundTokenIssued = true
			if !strings.Contains(e.Detail, "app_id=app-audit-test") {
				t.Errorf("token_issued detail should contain app_id=app-audit-test, got: %s", e.Detail)
			}
		}
	}
	if !foundRegistered {
		t.Fatal("missing agent_registered audit event")
	}
	if !foundTokenIssued {
		t.Fatal("missing token_issued audit event")
	}
}

func TestRegister_AuditNoAppIDForAdminToken(t *testing.T) {
	idSvc, sqlStore, auditLog := setupIdSvc(t)

	// Create a launch token WITHOUT an AppID (admin-created)
	lt := createLaunchToken(t, sqlStore, []string{"read:Customers:*"})

	nonce := sqlStore.CreateNonce()
	_, agentPriv, _ := ed25519.GenerateKey(rand.Reader)
	pubB64, sigB64 := signNonce(t, nonce, agentPriv)

	_, err := idSvc.Register(RegisterReq{
		LaunchToken:    lt,
		Nonce:          nonce,
		PublicKey:      pubB64,
		Signature:      sigB64,
		RequestedScope: []string{"read:Customers:12345"},
	})
	if err != nil {
		t.Fatalf("Register: %v", err)
	}

	events := auditLog.Events()
	for _, e := range events {
		if e.EventType == "agent_registered" || e.EventType == "token_issued" {
			if strings.Contains(e.Detail, "app_id=") {
				t.Errorf("admin-created token audit event should NOT contain app_id=, got: %s", e.Detail)
			}
		}
	}
}

// TestRegister_ReservedScope pins P0-6 (AC-06 and the contract): an agent can
// never register with an operator (admin:) or app (app:) permission, even
// when a launch token made before P0-6 allows it, and the refused attempt does
// not use up the launch token.
func TestRegister_ReservedScope(t *testing.T) {
	idSvc, sqlStore, auditLog := setupIdSvc(t)
	lt := createLaunchToken(t, sqlStore, []string{"read:data:*", "admin:revoke:*"})

	register := func(scope []string) error {
		nonce := sqlStore.CreateNonce()
		_, agentPriv, _ := ed25519.GenerateKey(rand.Reader)
		pubB64, sigB64 := signNonce(t, nonce, agentPriv)
		_, err := idSvc.Register(RegisterReq{
			LaunchToken: lt, Nonce: nonce, PublicKey: pubB64, Signature: sigB64, RequestedScope: scope,
		})
		return err
	}

	if err := register([]string{"admin:revoke:*"}); !errors.Is(err, ErrReservedScope) {
		t.Fatalf("reserved request: err = %v, want ErrReservedScope", err)
	}
	if _, err := sqlStore.GetLaunchToken(lt); err != nil {
		t.Fatal("launch token must not be used up by a refused registration")
	}
	found := false
	for _, e := range auditLog.Events() {
		if e.EventType == "registration_policy_violation" && e.Outcome == "denied" {
			found = true
		}
	}
	if !found {
		t.Error("want a registration_policy_violation/denied audit entry")
	}
	if err := register([]string{"read:data:*"}); err != nil {
		t.Errorf("the same launch token for an allowed request: %v", err)
	}
}

// --- NEW-BP-A8: a reused launch token is logged as a security event ---
// v1.4 C1: "Any attempt to reuse the launch token is rejected and logged as a
// security event." These tests use the event name as a literal so a renamed
// constant cannot silently change what operators filter on.

const reusedEvent = "launch_token_reused"

// saveAppLaunchToken stores a launch token that belongs to appID, as
// POST /v1/app/launch-tokens would.
func saveAppLaunchToken(t *testing.T, s *store.SqlStore, appID string, rec store.LaunchTokenRecord) string {
	t.Helper()
	if rec.Token == "" {
		b := make([]byte, 32)
		if _, err := rand.Read(b); err != nil {
			t.Fatal(err)
		}
		rec.Token = hex.EncodeToString(b)
	}
	rec.AppID = appID
	// Saved once per app; a second launch token of the same app finds it there.
	if _, err := s.GetAppByID(appID); err != nil {
		if err := s.SaveApp(store.AppRecord{AppID: appID, Name: appID, ClientID: appID, ClientSecretHash: "h", Status: "active", ScopeCeiling: []string{"read:data:*", "write:data:*", "read:Customers:*", "read:Weather:*"}, TokenTTL: 1800}); err != nil {
			t.Fatalf("SaveApp: %v", err)
		}
	}
	rec.AgentName = "a8-agent"
	rec.AllowedScope = []string{"read:data:*"}
	rec.MaxTTL = 300
	rec.SingleUse = true
	rec.CreatedBy = "app:" + appID
	if rec.ExpiresAt.IsZero() {
		rec.ExpiresAt = time.Now().Add(30 * time.Second)
	}
	rec.OrchID, rec.TaskID = "orch-lt", "task-lt"
	if err := s.SaveLaunchToken(rec); err != nil {
		t.Fatalf("save launch token: %v", err)
	}
	return rec.Token
}

// registerWith registers a new agent (fresh key and nonce) with lt.
func registerWith(t *testing.T, idSvc *IdSvc, s *store.SqlStore, lt string) error {
	t.Helper()
	nonce := s.CreateNonce()
	_, priv, _ := ed25519.GenerateKey(rand.Reader)
	pubB64, sigB64 := signNonce(t, nonce, priv)
	_, err := idSvc.Register(RegisterReq{
		LaunchToken: lt, Nonce: nonce, PublicKey: pubB64, Signature: sigB64, RequestedScope: []string{"read:data:*"},
	})
	return err
}

func reuseEvents(al *audit.AuditLog) []audit.AuditEvent {
	var out []audit.AuditEvent
	for _, e := range al.Events() {
		if e.EventType == reusedEvent {
			out = append(out, e)
		}
	}
	return out
}

// checkReuseEvent asserts the shape operators rely on: denied, the app named,
// when the token was first used, no caller text and never the token value.
func checkReuseEvent(t *testing.T, e audit.AuditEvent, appID, lt string) {
	t.Helper()
	if e.Outcome != "denied" {
		t.Errorf("outcome = %q, want denied", e.Outcome)
	}
	if e.AgentID != "" || e.TaskID != "" || e.OrchID != "" {
		t.Errorf("agent/task/orch must be empty (caller text), got %q/%q/%q", e.AgentID, e.TaskID, e.OrchID)
	}
	if !strings.Contains(e.Detail, "app_id="+appID) {
		t.Errorf("detail %q does not name app_id=%s", e.Detail, appID)
	}
	if !strings.Contains(e.Detail, "first_used_at=") {
		t.Errorf("detail %q has no first_used_at", e.Detail)
	}
	if !strings.Contains(e.Detail, "suppressed=") {
		t.Errorf("detail %q has no suppressed count", e.Detail)
	}
	if strings.Contains(e.Detail, lt) {
		t.Errorf("detail contains the launch token value")
	}
}

func TestRegister_ReusedLaunchTokenIsAudited(t *testing.T) {
	idSvc, s, al := setupIdSvc(t)
	lt := saveAppLaunchToken(t, s, "app-a8", store.LaunchTokenRecord{})

	if err := registerWith(t, idSvc, s, lt); err != nil {
		t.Fatalf("first registration: %v", err)
	}
	if n := len(reuseEvents(al)); n != 0 {
		t.Fatalf("a normal registration wrote %d reuse entries", n)
	}
	err := registerWith(t, idSvc, s, lt)
	if !errors.Is(err, store.ErrTokenConsumed) {
		t.Fatalf("reuse: err = %v, want ErrTokenConsumed (answer unchanged)", err)
	}
	evts := reuseEvents(al)
	if len(evts) != 1 {
		t.Fatalf("reuse entries = %d, want 1", len(evts))
	}
	checkReuseEvent(t, evts[0], "app-a8", lt)
}

// A used launch token presented after its lifetime gets ErrTokenExpired
// (GetLaunchToken checks expiry first) but is still a reuse.
func TestRegister_LateReuseIsAudited(t *testing.T) {
	idSvc, s, al := setupIdSvc(t)
	usedAt := time.Now().Add(-40 * time.Second)
	lt := saveAppLaunchToken(t, s, "app-late", store.LaunchTokenRecord{
		ExpiresAt:  time.Now().Add(-10 * time.Second),
		ConsumedAt: &usedAt,
	})

	err := registerWith(t, idSvc, s, lt)
	if !errors.Is(err, store.ErrTokenExpired) {
		t.Fatalf("late reuse: err = %v, want ErrTokenExpired (answer unchanged)", err)
	}
	evts := reuseEvents(al)
	if len(evts) != 1 {
		t.Fatalf("reuse entries = %d, want 1", len(evts))
	}
	checkReuseEvent(t, evts[0], "app-late", lt)
	if !strings.Contains(evts[0].Detail, "first_used_at="+usedAt.UTC().Format(time.RFC3339)) {
		t.Errorf("detail %q does not carry first_used_at=%s", evts[0].Detail, usedAt.UTC().Format(time.RFC3339))
	}
}

// Refusals that are not reuse write nothing: an unused token that ran out is
// usually a slow agent, and an unknown string needs no secret to send, so
// logging it would let anyone add entries.
func TestRegister_NonReuseRefusalsNotAudited(t *testing.T) {
	tests := []struct {
		name    string
		setup   func(t *testing.T, s *store.SqlStore) string
		wantErr error
	}{
		{
			name: "expired, never used",
			setup: func(t *testing.T, s *store.SqlStore) string {
				return saveAppLaunchToken(t, s, "app-u", store.LaunchTokenRecord{ExpiresAt: time.Now().Add(-1 * time.Second)})
			},
			wantErr: store.ErrTokenExpired,
		},
		{
			name:    "never a launch token",
			setup:   func(t *testing.T, s *store.SqlStore) string { return strings.Repeat("ab", 32) },
			wantErr: store.ErrTokenNotFound,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			idSvc, s, al := setupIdSvc(t)
			lt := tc.setup(t, s)
			before := len(al.Events())
			attemptsBefore := reuseAttempts(t)
			err := registerWith(t, idSvc, s, lt)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("err = %v, want %v", err, tc.wantErr)
			}
			if after := len(al.Events()); after != before {
				t.Errorf("audit entries %d -> %d, want no new entry", before, after)
			}
			if d := reuseAttempts(t) - attemptsBefore; d != 0 {
				t.Errorf("reuse attempts counter rose by %v, want 0", d)
			}
		})
	}
}

// Every loser of a race with one launch token counts as a reuse, whether it
// was refused by the first lookup or by the consume step: one entry is
// written for the token and every other loser is counted as suppressed. The
// race repeats with a fresh token each round until at least one loser was
// refused at the consume step, so that path is always exercised; the
// accounting is checked every round.
func TestRegister_ConcurrentSameLaunchTokenAuditsEveryLoser(t *testing.T) {
	idSvc, s, al := setupIdSvc(t)
	const n, maxRounds = 20, 50

	sawConsumeLoser := false
	for round := 0; round < maxRounds && !sawConsumeLoser; round++ {
		lt := saveAppLaunchToken(t, s, "app-race", store.LaunchTokenRecord{})
		before := len(reuseEvents(al))
		attemptsBefore := reuseAttempts(t)

		errs := make([]error, n)
		var start, done sync.WaitGroup
		start.Add(1)
		for i := 0; i < n; i++ {
			done.Add(1)
			go func(i int) {
				defer done.Done()
				start.Wait()
				errs[i] = registerWith(t, idSvc, s, lt)
			}(i)
		}
		start.Done()
		done.Wait()

		wins, losers := 0, 0
		for _, err := range errs {
			switch {
			case err == nil:
				wins++
			case errors.Is(err, store.ErrTokenConsumed):
				losers++
				if strings.HasPrefix(err.Error(), "consume launch token:") {
					sawConsumeLoser = true
				}
			default:
				t.Fatalf("round %d: unexpected error: %v", round, err)
			}
		}
		if wins != 1 || losers != n-1 {
			t.Fatalf("round %d: wins=%d losers=%d, want 1 and %d", round, wins, losers, n-1)
		}
		evts := reuseEvents(al)[before:]
		if len(evts) != 1 {
			t.Fatalf("round %d: reuse entries = %d, want 1 (the rest suppressed)", round, len(evts))
		}
		checkReuseEvent(t, evts[0], "app-race", lt)
		if d := reuseAttempts(t) - attemptsBefore; d != float64(losers) {
			t.Fatalf("round %d: reuse attempts counter rose by %v, want %d", round, d, losers)
		}
		// Ask the store as if the interval had passed: the count it reports is
		// every loser that was not logged, from both refusal points.
		r, ok := s.RecordLaunchTokenReuse(lt, time.Now().Add(launchTokenReuseLogEvery+time.Second), launchTokenReuseLogEvery)
		if !ok || r.Suppressed != losers-1 {
			t.Fatalf("round %d: suppressed = %d (ok=%v), want %d", round, r.Suppressed, ok, losers-1)
		}
	}
	if !sawConsumeLoser {
		t.Fatalf("no loser was refused at the consume step in %d rounds", maxRounds)
	}
}

// One used token presented thousands of times in a row writes one entry: the
// first reuse is always logged, the rest within the interval are counted.
func TestRegister_ReuseFloodLogsOnce(t *testing.T) {
	idSvc, s, al := setupIdSvc(t)
	lt := saveAppLaunchToken(t, s, "app-flood", store.LaunchTokenRecord{})
	if err := registerWith(t, idSvc, s, lt); err != nil {
		t.Fatalf("first registration: %v", err)
	}
	attemptsBefore := reuseAttempts(t)
	for i := 0; i < 3000; i++ {
		if err := registerWith(t, idSvc, s, lt); !errors.Is(err, store.ErrTokenConsumed) {
			t.Fatalf("reuse %d: err = %v, want ErrTokenConsumed", i, err)
		}
	}
	evts := reuseEvents(al)
	if len(evts) != 1 {
		t.Fatalf("reuse entries = %d, want 1", len(evts))
	}
	checkReuseEvent(t, evts[0], "app-flood", lt)
	if !strings.Contains(evts[0].Detail, "suppressed=0") {
		t.Errorf("first entry detail %q, want suppressed=0", evts[0].Detail)
	}
	// The log is bounded, but every attempt is still counted (v1.4: any
	// attempt is logged as a security event).
	if d := reuseAttempts(t) - attemptsBefore; d != 3000 {
		t.Errorf("reuse attempts counter rose by %v, want 3000", d)
	}
}

// reuseAttempts reads agentwrit_launch_token_reuse_attempts_total from the
// default Prometheus registry, where obs registers it. Tests use the change
// across a step, since the counter is shared by the whole test binary.
func reuseAttempts(t *testing.T) float64 {
	t.Helper()
	mfs, err := prometheus.DefaultGatherer.Gather()
	if err != nil {
		t.Fatalf("gather metrics: %v", err)
	}
	for _, mf := range mfs {
		if mf.GetName() != "agentwrit_launch_token_reuse_attempts_total" {
			continue
		}
		ms := mf.GetMetric()
		if len(ms) != 1 || len(ms[0].GetLabel()) != 0 {
			t.Fatalf("reuse attempts counter: %d series, want exactly one with no labels", len(ms))
		}
		return ms[0].GetCounter().GetValue()
	}
	t.Fatal("metric agentwrit_launch_token_reuse_attempts_total not registered")
	return 0
}

// After the interval the next reuse is logged again and says how many were
// not logged since the previous entry.
func TestRegister_ReuseAfterIntervalCarriesSuppressedCount(t *testing.T) {
	idSvc, s, al := setupIdSvc(t)
	usedAt := time.Now().Add(-90 * time.Second)
	lt := saveAppLaunchToken(t, s, "app-later", store.LaunchTokenRecord{
		ConsumedAt:      &usedAt,
		ReuseLoggedAt:   time.Now().Add(-launchTokenReuseLogEvery - time.Second),
		ReuseSuppressed: 7,
	})
	for i := 0; i < 2; i++ {
		_ = registerWith(t, idSvc, s, lt)
	}
	evts := reuseEvents(al)
	if len(evts) != 1 {
		t.Fatalf("reuse entries = %d, want 1", len(evts))
	}
	checkReuseEvent(t, evts[0], "app-later", lt)
	if !strings.Contains(evts[0].Detail, "suppressed=7") {
		t.Errorf("detail %q, want suppressed=7", evts[0].Detail)
	}
}

// The limit is per launch token: a flood with one used token never hides the
// reuse of another.
func TestRegister_ReuseLimitIsPerToken(t *testing.T) {
	idSvc, s, al := setupIdSvc(t)
	usedAt := time.Now().Add(-time.Second)
	ltA := saveAppLaunchToken(t, s, "app-a", store.LaunchTokenRecord{ConsumedAt: &usedAt})
	ltB := saveAppLaunchToken(t, s, "app-b", store.LaunchTokenRecord{ConsumedAt: &usedAt})
	for i := 0; i < 50; i++ {
		_ = registerWith(t, idSvc, s, ltA)
	}
	_ = registerWith(t, idSvc, s, ltB)
	evts := reuseEvents(al)
	if len(evts) != 2 {
		t.Fatalf("reuse entries = %d, want 2 (one per token)", len(evts))
	}
	checkReuseEvent(t, evts[0], "app-a", ltA)
	checkReuseEvent(t, evts[1], "app-b", ltB)
}

// A used launch token stored with no app still produces an entry, naming
// app_id=none rather than an empty value.
func TestRegister_ReuseWithoutAppIDNamesNone(t *testing.T) {
	idSvc, s, al := setupIdSvc(t)
	usedAt := time.Now().Add(-time.Second)
	lt := saveAppLaunchToken(t, s, "", store.LaunchTokenRecord{ConsumedAt: &usedAt})
	_ = registerWith(t, idSvc, s, lt)
	evts := reuseEvents(al)
	if len(evts) != 1 {
		t.Fatalf("reuse entries = %d, want 1", len(evts))
	}
	checkReuseEvent(t, evts[0], "none", lt)
}

// TestRegister_BindsKey pins P0-2: the registered token names the key whose
// signature registration just verified (cnf.jkt = RFC 7638 thumbprint), so
// only the holder of that key can later renew, release or delegate it.
// Security review M1: a key with no real private key behind it (small-order
// points) can make a fixed signature verify, so the token's key binding would
// mean nothing. Registration refuses such keys with the existing bad-key error.
func TestRegister_RefusesUnusableKey(t *testing.T) {
	idSvc, sqlStore, _ := setupIdSvc(t)
	identityKey := append([]byte{1}, make([]byte, 31)...)
	zeroKey := make([]byte, 32)
	fixedSig := append(append([]byte{}, identityKey...), make([]byte, 32)...)
	for _, tc := range []struct {
		name string
		key  []byte
	}{{"identity key", identityKey}, {"all-zero key", zeroKey}} {
		t.Run(tc.name, func(t *testing.T) {
			// Find a nonce the fixed signature verifies for with this key,
			// so the refusal comes from the key check, not the signature.
			var nonce string
			for i := 0; i < 256 && nonce == ""; i++ {
				n := sqlStore.CreateNonce()
				nb, _ := hex.DecodeString(n)
				if ed25519.Verify(tc.key, nb, fixedSig) {
					nonce = n
				}
			}
			if nonce == "" {
				t.Fatal("no nonce verified the fixed signature; test setup broken")
			}
			lt := createLaunchToken(t, sqlStore, []string{"read:Customers:*"})
			resp, err := idSvc.Register(RegisterReq{
				LaunchToken: lt, Nonce: nonce,
				PublicKey: base64.StdEncoding.EncodeToString(tc.key),
				Signature: base64.StdEncoding.EncodeToString(fixedSig), RequestedScope: []string{"read:Customers:1"},
			})
			if !errors.Is(err, ErrInvalidPublicKey) || resp != nil {
				t.Fatalf("Register = %v, %v; want nil, ErrInvalidPublicKey", resp != nil, err)
			}
		})
	}
}

func TestRegister_BindsKey(t *testing.T) {
	idSvc, sqlStore, _ := setupIdSvc(t)
	cases := []struct {
		name      string
		badSig    bool
		wantError error
	}{
		{name: "first key"},
		{name: "second key"},
		{name: "signature from another key: no token", badSig: true, wantError: ErrInvalidSignature},
	}
	seen := map[string]bool{}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			lt := createLaunchToken(t, sqlStore, []string{"read:Customers:*"})
			nonce := sqlStore.CreateNonce()
			agentPub, agentPriv, _ := ed25519.GenerateKey(rand.Reader)
			pubB64, sigB64 := signNonce(t, nonce, agentPriv)
			if tc.badSig {
				_, otherPriv, _ := ed25519.GenerateKey(rand.Reader)
				_, sigB64 = signNonce(t, nonce, otherPriv)
			}
			resp, err := idSvc.Register(RegisterReq{
				LaunchToken: lt, Nonce: nonce, PublicKey: pubB64, Signature: sigB64, RequestedScope: []string{"read:Customers:1"},
			})
			if tc.wantError != nil {
				if !errors.Is(err, tc.wantError) || resp != nil {
					t.Fatalf("Register = %v, %v; want nil, %v", resp, err, tc.wantError)
				}
				return
			}
			if err != nil {
				t.Fatalf("Register: %v", err)
			}
			claims, err := idSvc.tknSvc.Verify(resp.AccessToken)
			if err != nil {
				t.Fatalf("Verify: %v", err)
			}
			want := token.Thumbprint(agentPub)
			if claims.Cnf == nil || claims.Cnf.Jkt != want {
				t.Fatalf("cnf = %+v, want jkt %q", claims.Cnf, want)
			}
			if seen[want] {
				t.Errorf("two keys gave the same fingerprint %q", want)
			}
			seen[want] = true
		})
	}
}
