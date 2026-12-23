// SPDX-License-Identifier: LicenseRef-PolyForm-Internal-Use-1.0.0

package admin

import (
	"crypto/ed25519"
	"crypto/rand"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/devonartis/agentwrit/internal/audit"
	"github.com/devonartis/agentwrit/internal/cfg"
	"github.com/devonartis/agentwrit/internal/store"
	"github.com/devonartis/agentwrit/internal/token"
	"golang.org/x/crypto/bcrypt"
)

const (
	testSecret        = "test-admin-secret-32bytes-long!"
	testAdminTokenTTL = 300 // seconds — test-local value so tests don't depend on prod default
)

var testSecretHash string

func init() {
	hash, err := bcrypt.GenerateFromPassword([]byte(testSecret), bcrypt.DefaultCost)
	if err != nil {
		panic("failed to hash test secret: " + err.Error())
	}
	testSecretHash = string(hash)
}

func newTestAdminSvc(t *testing.T) *AdminSvc {
	t.Helper()
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatalf("generate key: %v", err)
	}
	tknSvc := token.NewTknSvc(priv, pub, cfg.Cfg{DefaultTTL: 300, Issuer: "test-issuer", TrustDomain: "test.local"})
	st := store.NewSqlStore()
	return NewAdminSvc(testSecretHash, tknSvc, st, nil, "", testAdminTokenTTL)
}

func newTestAdminSvcWithAudit(t *testing.T) (*AdminSvc, *audit.AuditLog) {
	t.Helper()
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatalf("generate key: %v", err)
	}
	tknSvc := token.NewTknSvc(priv, pub, cfg.Cfg{DefaultTTL: 300, Issuer: "test-issuer", TrustDomain: "test.local"})
	st := store.NewSqlStore()
	al := audit.NewAuditLog(nil)
	return NewAdminSvc(testSecretHash, tknSvc, st, al, "", testAdminTokenTTL), al
}

// --- Authenticate ---

func TestAuthenticate_Success(t *testing.T) {
	svc := newTestAdminSvc(t)

	resp, err := svc.Authenticate(testSecret)
	if err != nil {
		t.Fatalf("expected success, got err: %v", err)
	}
	if resp == nil {
		t.Fatal("expected non-nil response")
	}
	if resp.AccessToken == "" {
		t.Fatal("expected non-empty access_token")
	}
	if resp.ExpiresIn != testAdminTokenTTL {
		t.Errorf("expected expires_in=%d, got %d", testAdminTokenTTL, resp.ExpiresIn)
	}

	// Verify the issued token has correct claims.
	claims, err := svc.tknSvc.Verify(resp.AccessToken)
	if err != nil {
		t.Fatalf("issued token should be valid: %v", err)
	}
	if claims.Sub != adminSub {
		t.Errorf("expected sub=%q, got %q", adminSub, claims.Sub)
	}
	if len(claims.Scope) != 3 {
		t.Errorf("expected 3 scopes, got %d", len(claims.Scope))
	}
}

func TestAuthenticate_WrongSecret(t *testing.T) {
	svc := newTestAdminSvc(t)

	_, err := svc.Authenticate("wrong-secret")
	if err == nil {
		t.Fatal("expected error for wrong secret")
	}
	if err != ErrInvalidSecret {
		t.Errorf("expected ErrInvalidSecret, got: %v", err)
	}
}

func TestAuthenticate_EmptySecret(t *testing.T) {
	svc := newTestAdminSvc(t)

	_, err := svc.Authenticate("")
	if err == nil {
		t.Fatal("expected error for empty secret")
	}
	if err != ErrInvalidSecret {
		t.Errorf("expected ErrInvalidSecret, got: %v", err)
	}
}

func TestAuthenticate_DifferentLengthSecret(t *testing.T) {
	svc := newTestAdminSvc(t)

	// Different-length secret should also fail (constant-time compare handles this).
	_, err := svc.Authenticate("short")
	if err != ErrInvalidSecret {
		t.Errorf("expected ErrInvalidSecret for different-length secret, got: %v", err)
	}

	_, err = svc.Authenticate(testSecret + "extra-long-suffix-that-should-fail")
	if err != ErrInvalidSecret {
		t.Errorf("expected ErrInvalidSecret for longer secret, got: %v", err)
	}
}

// --- CreateLaunchToken ---

func TestCreateLaunchToken_Success(t *testing.T) {
	svc := newTestAdminSvc(t)

	singleUse := true
	req := CreateLaunchTokenReq{
		AgentName: "data-reader",
		OrchID:    "orch-t", TaskID: "task-t",
		AllowedScope: []string{"read:Customers:*"},
		MaxTTL:       ttlOf(300),
		SingleUse:    &singleUse,
		TTL:          ttlOf(30),
	}

	resp, err := svc.CreateLaunchToken(req, adminSub, "", 1800)
	if err != nil {
		t.Fatalf("expected success, got err: %v", err)
	}
	if resp.LaunchToken == "" {
		t.Fatal("expected non-empty launch_token")
	}
	// Token should be 64 hex chars (32 bytes).
	if len(resp.LaunchToken) != 64 {
		t.Errorf("expected 64-char hex token, got %d chars", len(resp.LaunchToken))
	}
	if resp.ExpiresAt == "" {
		t.Fatal("expected non-empty expires_at")
	}
	if len(resp.Policy.AllowedScope) != 1 || resp.Policy.AllowedScope[0] != "read:Customers:*" {
		t.Errorf("unexpected policy scope: %v", resp.Policy.AllowedScope)
	}
	if resp.Policy.MaxTTL != 300 {
		t.Errorf("expected max_ttl=300, got %d", resp.Policy.MaxTTL)
	}
}

func TestCreateLaunchToken_Defaults(t *testing.T) {
	svc := newTestAdminSvc(t)

	// No MaxTTL, no TTL, no SingleUse — should get defaults.
	req := CreateLaunchTokenReq{
		AgentName: "agent-x",
		OrchID:    "orch-t", TaskID: "task-t",
		AllowedScope: []string{"read:Orders:*"},
	}

	resp, err := svc.CreateLaunchToken(req, adminSub, "", 1800)
	if err != nil {
		t.Fatalf("expected success, got err: %v", err)
	}
	if resp.Policy.MaxTTL != defaultMaxTTL {
		t.Errorf("expected default max_ttl=%d, got %d", defaultMaxTTL, resp.Policy.MaxTTL)
	}

	// Verify the token record has SingleUse=true by default.
	rec, err := svc.ValidateLaunchToken(resp.LaunchToken)
	if err != nil {
		t.Fatalf("validate: %v", err)
	}
	if !rec.SingleUse {
		t.Error("expected SingleUse=true by default")
	}
}

// ttlOf gives the pointer form of CreateLaunchTokenReq.TTL, which tells an
// explicit value apart from an omitted one (P3-2).
func ttlOf(n int) *int { return &n }

// TestCreateLaunchToken_Limits pins P3-2 at the service: ttl 1 to 30 seconds
// (omitted = 30) and single use (omitted or true) are accepted and stored as
// single use; anything else is refused with a sentinel and no launch token is
// returned (the handler tests check that nothing is issued).
// Before the fix any ttl and single_use:false were accepted.
func TestCreateLaunchToken_Limits(t *testing.T) {
	no, yes := false, true
	cases := []struct {
		name      string
		ttl       *int
		singleUse *bool
		wantErr   error
		wantLife  time.Duration // for accepted requests
	}{
		{"all omitted", nil, nil, nil, 30 * time.Second},
		{"ttl 1", ttlOf(1), nil, nil, 1 * time.Second},
		{"ttl 30", ttlOf(30), nil, nil, 30 * time.Second},
		{"single_use true", nil, &yes, nil, 30 * time.Second},
		{"ttl 31", ttlOf(31), nil, ErrLaunchTokenTTL, 0},
		{"ttl 300", ttlOf(300), nil, ErrLaunchTokenTTL, 0},
		{"ttl one year", ttlOf(31536000), nil, ErrLaunchTokenTTL, 0},
		{"ttl 0", ttlOf(0), nil, ErrLaunchTokenTTL, 0},
		{"ttl negative", ttlOf(-5), nil, ErrLaunchTokenTTL, 0},
		{"single_use false", nil, &no, ErrLaunchTokenReusable, 0},
		{"ttl 300 and single_use false: ttl reported first", ttlOf(300), &no, ErrLaunchTokenTTL, 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			svc := newTestAdminSvc(t)
			before := time.Now().UTC()
			resp, err := svc.CreateLaunchToken(CreateLaunchTokenReq{
				AgentName: "agent-p32",
				OrchID:    "orch-t", TaskID: "task-t",
				AllowedScope: []string{"read:Customers:*"},
				TTL:          tc.ttl,
				SingleUse:    tc.singleUse,
			}, "app:app-p32", "app-p32", 1800)

			if tc.wantErr != nil {
				if !errors.Is(err, tc.wantErr) {
					t.Fatalf("err = %v, want %v", err, tc.wantErr)
				}
				if resp != nil {
					t.Fatalf("refused request returned a launch token")
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			rec, err := svc.ValidateLaunchToken(resp.LaunchToken)
			if err != nil {
				t.Fatalf("validate: %v", err)
			}
			if !rec.SingleUse {
				t.Error("stored launch token is not single use")
			}
			life := rec.ExpiresAt.Sub(before)
			if life > tc.wantLife+time.Second || life < tc.wantLife-time.Second {
				t.Errorf("lifetime = %s, want about %s", life, tc.wantLife)
			}
		})
	}
}

// TestCreateLaunchToken_AppTokenTTL pins NEW-APP-N1 at the service: max_ttl is
// 1 to the app's token_ttl; omitted is 300 cut to it; an app with no stored
// lifetime gets nothing (fail closed). The P3-2 rules are still reported first.
func TestCreateLaunchToken_AppTokenTTL(t *testing.T) {
	no := false
	cases := []struct {
		name      string
		appTTL    int
		maxTTL    *int
		ttl       *int
		singleUse *bool
		wantErr   error
		want      int
	}{
		{"60s app, omitted", 60, nil, nil, nil, nil, 60},
		{"60s app, 30", 60, ttlOf(30), nil, nil, nil, 30},
		{"60s app, 60", 60, ttlOf(60), nil, nil, nil, 60},
		{"60s app, 61", 60, ttlOf(61), nil, nil, ErrLaunchTokenMaxTTL, 0},
		{"60s app, 86400", 60, ttlOf(86400), nil, nil, ErrLaunchTokenMaxTTL, 0},
		{"60s app, 0", 60, ttlOf(0), nil, nil, ErrLaunchTokenMaxTTL, 0},
		{"60s app, -5", 60, ttlOf(-5), nil, nil, ErrLaunchTokenMaxTTL, 0},
		{"1800s app, omitted", 1800, nil, nil, nil, nil, 300},
		{"1800s app, 900", 1800, ttlOf(900), nil, nil, nil, 900},
		{"1800s app, 1800", 1800, ttlOf(1800), nil, nil, nil, 1800},
		{"1800s app, 1801", 1800, ttlOf(1801), nil, nil, ErrLaunchTokenMaxTTL, 0},
		{"app with no lifetime, omitted", 0, nil, nil, nil, ErrAppTokenTTLNotSet, 0},
		{"app with no lifetime, 30", 0, ttlOf(30), nil, nil, ErrAppTokenTTLNotSet, 0},
		{"app with negative lifetime", -1, nil, nil, nil, ErrAppTokenTTLNotSet, 0},
		{"ttl 31 reported before max_ttl", 60, ttlOf(86400), ttlOf(31), nil, ErrLaunchTokenTTL, 0},
		{"single_use false reported before max_ttl", 60, ttlOf(86400), nil, &no, ErrLaunchTokenReusable, 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			svc, al := newTestAdminSvcWithAudit(t)
			resp, err := svc.CreateLaunchToken(CreateLaunchTokenReq{
				AgentName: "agent-n1",
				OrchID:    "orch-t", TaskID: "task-t",
				AllowedScope: []string{"read:Customers:*"},
				MaxTTL:       tc.maxTTL,
				TTL:          tc.ttl,
				SingleUse:    tc.singleUse,
			}, "app:app-n1", "app-n1", tc.appTTL)

			if tc.wantErr != nil {
				if !errors.Is(err, tc.wantErr) {
					t.Fatalf("err = %v, want %v", err, tc.wantErr)
				}
				if resp != nil {
					t.Fatal("refused request returned a launch token")
				}
				for _, e := range al.Events() {
					if e.EventType == audit.EventLaunchTokenIssued {
						t.Errorf("refused request issued a launch token: %s", e.Detail)
					}
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			rec, err := svc.ValidateLaunchToken(resp.LaunchToken)
			if err != nil {
				t.Fatalf("validate: %v", err)
			}
			if rec.MaxTTL != tc.want || resp.Policy.MaxTTL != tc.want {
				t.Errorf("max_ttl stored %d, returned %d, want %d", rec.MaxTTL, resp.Policy.MaxTTL, tc.want)
			}
		})
	}
}

func TestCreateLaunchToken_MissingAgentName(t *testing.T) {
	svc := newTestAdminSvc(t)

	req := CreateLaunchTokenReq{
		AllowedScope: []string{"read:Customers:*"},
	}

	_, err := svc.CreateLaunchToken(req, adminSub, "", 1800)
	if err != ErrAgentNameEmpty {
		t.Errorf("expected ErrAgentNameEmpty, got: %v", err)
	}
}

func TestCreateLaunchToken_EmptyScope(t *testing.T) {
	svc := newTestAdminSvc(t)

	req := CreateLaunchTokenReq{
		AgentName: "agent-x",
		OrchID:    "orch-t", TaskID: "task-t",
		AllowedScope: []string{},
	}

	_, err := svc.CreateLaunchToken(req, adminSub, "", 1800)
	if err != ErrScopeEmpty {
		t.Errorf("expected ErrScopeEmpty, got: %v", err)
	}
}

// --- ValidateLaunchToken & ConsumeLaunchToken ---

func TestValidateLaunchToken_Success(t *testing.T) {
	svc := newTestAdminSvc(t)

	resp, err := svc.CreateLaunchToken(CreateLaunchTokenReq{
		AgentName: "agent-a",
		OrchID:    "orch-t", TaskID: "task-t",
		AllowedScope: []string{"read:Customers:*"},
		TTL:          ttlOf(30),
	}, adminSub, "", 1800)
	if err != nil {
		t.Fatalf("create: %v", err)
	}

	rec, err := svc.ValidateLaunchToken(resp.LaunchToken)
	if err != nil {
		t.Fatalf("validate: %v", err)
	}
	if rec.AgentName != "agent-a" {
		t.Errorf("expected agent_name=agent-a, got %s", rec.AgentName)
	}
}

func TestValidateLaunchToken_NotFound(t *testing.T) {
	svc := newTestAdminSvc(t)

	_, err := svc.ValidateLaunchToken("nonexistent-token")
	if err != store.ErrTokenNotFound {
		t.Errorf("expected store.ErrTokenNotFound, got: %v", err)
	}
}

func TestValidateLaunchToken_Expired(t *testing.T) {
	svc := newTestAdminSvc(t)

	// Create a token, then overwrite it in the store with a backdated expiry.
	resp, err := svc.CreateLaunchToken(CreateLaunchTokenReq{
		AgentName: "agent-exp",
		OrchID:    "orch-t", TaskID: "task-t",
		AllowedScope: []string{"read:Customers:*"},
		TTL:          ttlOf(1),
	}, adminSub, "", 1800)
	if err != nil {
		t.Fatalf("create: %v", err)
	}

	// Overwrite in the store with an already-expired record.
	past := time.Now().UTC().Add(-1 * time.Second)
	err = svc.store.SaveLaunchToken(store.LaunchTokenRecord{
		Token:     resp.LaunchToken,
		AgentName: "agent-exp",
		OrchID:    "orch-t", TaskID: "task-t",
		AllowedScope: []string{"read:Customers:*"},
		MaxTTL:       defaultMaxTTL,
		SingleUse:    true,
		CreatedAt:    past.Add(-30 * time.Second),
		ExpiresAt:    past,
		CreatedBy:    adminSub,
	})
	if err != nil {
		t.Fatalf("save backdated token: %v", err)
	}

	_, err = svc.ValidateLaunchToken(resp.LaunchToken)
	if err != store.ErrTokenExpired {
		t.Errorf("expected store.ErrTokenExpired, got: %v", err)
	}
}

func TestConsumeLaunchToken_SingleUse(t *testing.T) {
	svc := newTestAdminSvc(t)

	singleUse := true
	resp, err := svc.CreateLaunchToken(CreateLaunchTokenReq{
		AgentName: "agent-single",
		OrchID:    "orch-t", TaskID: "task-t",
		AllowedScope: []string{"read:Customers:*"},
		SingleUse:    &singleUse,
		TTL:          ttlOf(30),
	}, adminSub, "", 1800)
	if err != nil {
		t.Fatalf("create: %v", err)
	}

	// First validation should succeed.
	_, err = svc.ValidateLaunchToken(resp.LaunchToken)
	if err != nil {
		t.Fatalf("first validate: %v", err)
	}

	// Consume the token.
	if err := svc.ConsumeLaunchToken(resp.LaunchToken); err != nil {
		t.Fatalf("consume: %v", err)
	}

	// Second validation should fail — token consumed.
	_, err = svc.ValidateLaunchToken(resp.LaunchToken)
	if err != store.ErrTokenConsumed {
		t.Errorf("expected store.ErrTokenConsumed after consumption, got: %v", err)
	}
}

// TestConsumeLaunchToken_StoredMultiUseIsConsumed pins P3-2: a stored record
// that says SingleUse=false is consumed like any other. Launch tokens live only
// in memory, so none survive an upgrade; the only source of such a record is a
// direct store write, as here. Before P3-2 consume skipped it, so it
// stayed valid after use.
func TestConsumeLaunchToken_StoredMultiUseIsConsumed(t *testing.T) {
	svc := newTestAdminSvc(t)

	now := time.Now().UTC()
	if err := svc.store.SaveLaunchToken(store.LaunchTokenRecord{
		Token:     "stored-multi-use",
		AgentName: "agent-multi",
		OrchID:    "orch-t", TaskID: "task-t",
		AllowedScope: []string{"read:Customers:*"},
		MaxTTL:       defaultMaxTTL,
		SingleUse:    false,
		CreatedAt:    now,
		ExpiresAt:    now.Add(30 * time.Second),
		CreatedBy:    "app:app-old",
	}); err != nil {
		t.Fatalf("save: %v", err)
	}

	if err := svc.ConsumeLaunchToken("stored-multi-use"); err != nil {
		t.Fatalf("consume: %v", err)
	}
	if _, err := svc.ValidateLaunchToken("stored-multi-use"); err != store.ErrTokenConsumed {
		t.Errorf("expected store.ErrTokenConsumed after consume, got: %v", err)
	}
}

func TestConsumeLaunchToken_NotFound(t *testing.T) {
	svc := newTestAdminSvc(t)

	err := svc.ConsumeLaunchToken("nonexistent")
	if err != store.ErrTokenNotFound {
		t.Errorf("expected store.ErrTokenNotFound, got: %v", err)
	}
}

// --- Token uniqueness ---

func TestCreateLaunchToken_UniqueTokens(t *testing.T) {
	svc := newTestAdminSvc(t)

	seen := make(map[string]bool)
	for i := 0; i < 100; i++ {
		resp, err := svc.CreateLaunchToken(CreateLaunchTokenReq{
			AgentName: "agent",
			OrchID:    "orch-t", TaskID: "task-t",
			AllowedScope: []string{"read:Customers:*"},
		}, adminSub, "", 1800)
		if err != nil {
			t.Fatalf("iteration %d: %v", i, err)
		}
		if seen[resp.LaunchToken] {
			t.Fatalf("duplicate token at iteration %d", i)
		}
		seen[resp.LaunchToken] = true
	}
}

// --- Token format ---

func TestCreateLaunchToken_HexFormat(t *testing.T) {
	svc := newTestAdminSvc(t)

	resp, err := svc.CreateLaunchToken(CreateLaunchTokenReq{
		AgentName: "agent",
		OrchID:    "orch-t", TaskID: "task-t",
		AllowedScope: []string{"read:Customers:*"},
	}, adminSub, "", 1800)
	if err != nil {
		t.Fatalf("create: %v", err)
	}

	// Should be lowercase hex.
	if strings.ToLower(resp.LaunchToken) != resp.LaunchToken {
		t.Error("expected lowercase hex token")
	}
	for _, c := range resp.LaunchToken {
		if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f')) {
			t.Errorf("non-hex character in token: %c", c)
			break
		}
	}
}

// Compile-time check: LaunchTokenRecord fields match spec. The purpose of
// this test is that every field in the literal below MUST exist on the type.
// If a field is renamed or removed upstream, this test fails to compile —
// which is the point. Do not "simplify" by removing fields.
func TestLaunchTokenRecord_SpecCompliance(t *testing.T) {
	rec := store.LaunchTokenRecord{
		Token:     "abc",
		AgentName: "agent",
		OrchID:    "orch-t", TaskID: "task-t",
		AllowedScope: []string{"read:Customers:*"},
		MaxTTL:       300,
		SingleUse:    true,
		CreatedAt:    time.Now(),
		ExpiresAt:    time.Now(),
		CreatedBy:    adminSub,
	}
	// Silence govet unusedwrite: the writes above are *intentional* — the
	// literal is exhaustive on purpose to lock the struct's field set.
	_ = rec
	// ConsumedAt is a pointer — nil means not consumed.
	if rec.ConsumedAt != nil {
		t.Error("new record should have nil ConsumedAt")
	}
}

// --- Audit: app_id in launch token events ---

func TestCreateLaunchToken_AuditIncludesAppID(t *testing.T) {
	svc, al := newTestAdminSvcWithAudit(t)

	req := CreateLaunchTokenReq{
		AgentName: "data-reader",
		OrchID:    "orch-t", TaskID: "task-t",
		AllowedScope: []string{"read:Customers:*"},
	}

	_, err := svc.CreateLaunchToken(req, adminSub, "app-xyz-123", 1800)
	if err != nil {
		t.Fatalf("CreateLaunchToken: %v", err)
	}

	events := al.Events()
	found := false
	for _, e := range events {
		if e.EventType == audit.EventLaunchTokenIssued {
			found = true
			if !strings.Contains(e.Detail, "app_id=app-xyz-123") {
				t.Errorf("expected detail to contain app_id=app-xyz-123, got: %s", e.Detail)
			}
		}
	}
	if !found {
		t.Fatal("expected launch_token_issued audit event")
	}
}

func TestCreateLaunchToken_AuditNoAppIDForAdmin(t *testing.T) {
	svc, al := newTestAdminSvcWithAudit(t)

	req := CreateLaunchTokenReq{
		AgentName: "data-reader",
		OrchID:    "orch-t", TaskID: "task-t",
		AllowedScope: []string{"read:Customers:*"},
	}

	_, err := svc.CreateLaunchToken(req, adminSub, "", 1800)
	if err != nil {
		t.Fatalf("CreateLaunchToken: %v", err)
	}

	events := al.Events()
	for _, e := range events {
		if e.EventType == audit.EventLaunchTokenIssued {
			if strings.Contains(e.Detail, "app_id=") {
				t.Errorf("admin-created token should NOT have app_id in detail, got: %s", e.Detail)
			}
		}
	}
}
