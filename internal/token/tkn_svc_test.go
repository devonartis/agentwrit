// SPDX-License-Identifier: LicenseRef-PolyForm-Internal-Use-1.0.0

package token

import (
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/devonartis/agentwrit/internal/cfg"
)

// mockRevoker implements Revoker for testing.
type mockRevoker struct {
	revokeErr error
	revoked   map[string]bool
}

func (m *mockRevoker) RevokeByJTI(jti string) error {
	if m.revoked == nil {
		m.revoked = make(map[string]bool)
	}
	if m.revokeErr != nil {
		return m.revokeErr
	}
	m.revoked[jti] = true
	return nil
}

func (m *mockRevoker) IsRevoked(claims *TknClaims) bool {
	if m.revoked == nil {
		return false
	}
	return m.revoked[claims.Jti]
}

func (m *mockRevoker) CanceledTasks(*TknClaims) []string { return nil }

func testKeyPair(t *testing.T) (ed25519.PublicKey, ed25519.PrivateKey) {
	t.Helper()
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatalf("generate key pair: %v", err)
	}
	return pub, priv
}

// testCfg sets a 24 h session limit so the renewal tests below, which issue
// with StartSession (P0-3: only a token with a session can be renewed), are
// never cut short by the session end.
func testCfg() cfg.Cfg {
	return cfg.Cfg{
		Port:          "8080",
		LogLevel:      "quiet",
		TrustDomain:   "test.local",
		Issuer:        "test-issuer",
		DefaultTTL:    300,
		MaxSessionTTL: 86400,
	}
}

func TestIssueAndVerify(t *testing.T) {
	pub, priv := testKeyPair(t)
	svc := NewTknSvc(priv, pub, testCfg())

	resp, err := svc.Issue(IssueReq{
		Sub:    "spiffe://test.local/agent/orch-1/task-1/abc123",
		Scope:  []string{"read:Customers:*"},
		TaskId: "task-1",
		OrchId: "orch-1",
	})
	if err != nil {
		t.Fatalf("Issue: %v", err)
	}

	if resp.TokenType != "Bearer" {
		t.Errorf("token type = %q, want Bearer", resp.TokenType)
	}
	if resp.ExpiresIn != 300 {
		t.Errorf("expires_in = %d, want 300", resp.ExpiresIn)
	}

	// Verify the token
	claims, err := svc.Verify(resp.AccessToken)
	if err != nil {
		t.Fatalf("Verify: %v", err)
	}

	if claims.Sub != "spiffe://test.local/agent/orch-1/task-1/abc123" {
		t.Errorf("sub = %q", claims.Sub)
	}
	if claims.Iss != "test-issuer" {
		t.Errorf("iss = %q", claims.Iss)
	}
	if len(claims.Scope) != 1 || claims.Scope[0] != "read:Customers:*" {
		t.Errorf("scope = %v", claims.Scope)
	}
	if claims.TaskId != "task-1" {
		t.Errorf("task_id = %q", claims.TaskId)
	}
	if claims.OrchId != "orch-1" {
		t.Errorf("orch_id = %q", claims.OrchId)
	}
	if claims.Jti == "" {
		t.Error("jti is empty")
	}
}

func TestVerifyTamperedSignature(t *testing.T) {
	pub, priv := testKeyPair(t)
	svc := NewTknSvc(priv, pub, testCfg())

	resp, err := svc.Issue(IssueReq{
		Sub:   "spiffe://test.local/agent/orch-1/task-1/abc123",
		Scope: []string{"read:Customers:*"},
	})
	if err != nil {
		t.Fatalf("Issue: %v", err)
	}

	// Tamper with the signature by decoding, flipping a byte, re-encoding
	parts := strings.SplitN(resp.AccessToken, ".", 3)
	sigBytes, _ := base64.RawURLEncoding.DecodeString(parts[2])
	sigBytes[0] ^= 0xFF
	tampered := parts[0] + "." + parts[1] + "." + base64.RawURLEncoding.EncodeToString(sigBytes)

	_, err = svc.Verify(tampered)
	if err != ErrSignatureInvalid {
		t.Errorf("expected ErrSignatureInvalid, got %v", err)
	}
}

func TestVerifyTamperedPayload(t *testing.T) {
	pub, priv := testKeyPair(t)
	svc := NewTknSvc(priv, pub, testCfg())

	resp, err := svc.Issue(IssueReq{
		Sub:   "spiffe://test.local/agent/orch-1/task-1/abc123",
		Scope: []string{"read:Customers:*"},
	})
	if err != nil {
		t.Fatalf("Issue: %v", err)
	}

	// Tamper with the payload by decoding, flipping a byte, re-encoding
	parts := strings.SplitN(resp.AccessToken, ".", 3)
	payloadBytes, _ := base64.RawURLEncoding.DecodeString(parts[1])
	payloadBytes[0] ^= 0xFF
	tampered := parts[0] + "." + base64.RawURLEncoding.EncodeToString(payloadBytes) + "." + parts[2]

	_, err = svc.Verify(tampered)
	if err != ErrSignatureInvalid {
		t.Errorf("expected ErrSignatureInvalid, got %v", err)
	}
}

func TestVerifyWrongKey(t *testing.T) {
	_, priv1 := testKeyPair(t)
	pub2, _ := testKeyPair(t)
	svc1 := NewTknSvc(priv1, priv1.Public().(ed25519.PublicKey), testCfg())
	svc2 := NewTknSvc(nil, pub2, testCfg()) // different public key for verification

	resp, err := svc1.Issue(IssueReq{
		Sub:   "spiffe://test.local/agent/orch-1/task-1/abc123",
		Scope: []string{"read:Customers:*"},
	})
	if err != nil {
		t.Fatalf("Issue: %v", err)
	}

	_, err = svc2.Verify(resp.AccessToken)
	// kid mismatch is now caught before signature verification (M1 hardening),
	// so we accept either ErrInvalidToken (kid check) or ErrSignatureInvalid.
	if err != ErrInvalidToken && err != ErrSignatureInvalid {
		t.Errorf("expected ErrInvalidToken or ErrSignatureInvalid, got %v", err)
	}
}

func TestVerifyExpiredToken(t *testing.T) {
	pub, priv := testKeyPair(t)
	svc := NewTknSvc(priv, pub, testCfg())

	// Issue a token with very short TTL
	resp, err := svc.Issue(IssueReq{
		Sub:   "spiffe://test.local/agent/orch-1/task-1/abc123",
		Scope: []string{"read:Customers:*"},
		TTL:   1, // 1 second
	})
	if err != nil {
		t.Fatalf("Issue: %v", err)
	}

	// Wait for expiration
	time.Sleep(2 * time.Second)

	_, err = svc.Verify(resp.AccessToken)
	if err != ErrTokenExpired {
		t.Errorf("expected ErrTokenExpired, got %v", err)
	}
}

func TestVerifyNotYetValid(t *testing.T) {
	pub, priv := testKeyPair(t)
	svc := NewTknSvc(priv, pub, testCfg())

	// Manually craft a token with nbf in the future by issuing, then
	// manipulating claims and re-signing. Instead, we directly construct
	// claims with a future nbf.
	now := time.Now().Unix()
	claims := &TknClaims{
		Iss:   "test-issuer",
		Sub:   "spiffe://test.local/agent/orch-1/task-1/nbf-test",
		Exp:   now + 3600,
		Nbf:   now + 600, // 10 minutes in the future
		Iat:   now,
		Jti:   "nbf-test-jti",
		Scope: []string{"read:Customers:*"},
	}

	tokenStr, err := svc.sign(claims)
	if err != nil {
		t.Fatalf("sign: %v", err)
	}

	_, err = svc.Verify(tokenStr)
	if err != ErrTokenNotYetValid {
		t.Errorf("expected ErrTokenNotYetValid, got %v", err)
	}
}

func TestVerifyInvalidFormat(t *testing.T) {
	pub, priv := testKeyPair(t)
	svc := NewTknSvc(priv, pub, testCfg())

	_, err := svc.Verify("not.a.valid.token")
	if err == nil {
		t.Error("expected error for invalid format")
	}

	_, err = svc.Verify("single-part")
	if err != ErrInvalidToken {
		t.Errorf("expected ErrInvalidToken, got %v", err)
	}
}

func TestRenew(t *testing.T) {
	pub, priv := testKeyPair(t)
	svc := NewTknSvc(priv, pub, testCfg())

	resp1, err := svc.Issue(IssueReq{
		Sub:          "spiffe://test.local/agent/orch-1/task-1/abc123",
		Scope:        []string{"read:Customers:*"},
		TaskId:       "task-1",
		OrchId:       "orch-1",
		StartSession: true,
	})
	if err != nil {
		t.Fatalf("Issue: %v", err)
	}

	resp2, err := svc.Renew(resp1.AccessToken, 0)
	if err != nil {
		t.Fatalf("Renew: %v", err)
	}

	// New token should be different
	if resp2.AccessToken == resp1.AccessToken {
		t.Error("renewed token is identical to original")
	}

	// But claims should have same sub/scope
	claims2, err := svc.Verify(resp2.AccessToken)
	if err != nil {
		t.Fatalf("verify renewed: %v", err)
	}
	if claims2.Sub != "spiffe://test.local/agent/orch-1/task-1/abc123" {
		t.Errorf("renewed sub = %q", claims2.Sub)
	}
	if claims2.TaskId != "task-1" {
		t.Errorf("renewed task_id = %q", claims2.TaskId)
	}
	if claims2.Jti == resp1.Claims.Jti {
		t.Error("renewed JTI should be different")
	}
}

func TestRenew_PreservesChainHash(t *testing.T) {
	pub, priv := testKeyPair(t)
	svc := NewTknSvc(priv, pub, testCfg())

	chainHash := "abc123def456"
	chain := []DelegRecord{
		{Agent: "spiffe://test/agent/o/t/a1", Scope: []string{"read:data:*"}, DelegatedAt: time.Now(), Signature: "sig1"},
	}

	// A chain plus a session is a test-only shape: real delegated tokens have
	// no session, so Renew refuses them (ErrNoSession) on its own.
	resp1, err := svc.Issue(IssueReq{
		Sub:          "spiffe://test.local/agent/orch-1/task-1/delegated",
		Scope:        []string{"read:data:*"},
		TaskId:       "task-1",
		OrchId:       "orch-1",
		DelegChain:   chain,
		ChainHash:    chainHash,
		StartSession: true,
	})
	if err != nil {
		t.Fatalf("Issue: %v", err)
	}

	resp2, err := svc.Renew(resp1.AccessToken, 0)
	if err != nil {
		t.Fatalf("Renew: %v", err)
	}

	claims2, err := svc.Verify(resp2.AccessToken)
	if err != nil {
		t.Fatalf("Verify renewed: %v", err)
	}

	if claims2.ChainHash != chainHash {
		t.Errorf("renewed ChainHash = %q, want %q", claims2.ChainHash, chainHash)
	}
	if len(claims2.DelegChain) != 1 {
		t.Errorf("renewed DelegChain length = %d, want 1", len(claims2.DelegChain))
	}
}

func TestPublicKey(t *testing.T) {
	pub, priv := testKeyPair(t)
	svc := NewTknSvc(priv, pub, testCfg())
	if got := svc.PublicKey(); !got.Equal(pub) {
		t.Error("PublicKey() does not match")
	}
}

func TestCustomTTL(t *testing.T) {
	pub, priv := testKeyPair(t)
	svc := NewTknSvc(priv, pub, testCfg())

	resp, err := svc.Issue(IssueReq{
		Sub:   "spiffe://test.local/agent/orch-1/task-1/abc123",
		Scope: []string{"read:Customers:*"},
		TTL:   60,
	})
	if err != nil {
		t.Fatalf("Issue: %v", err)
	}
	if resp.ExpiresIn != 60 {
		t.Errorf("expires_in = %d, want 60", resp.ExpiresIn)
	}
}

func TestSidClaim(t *testing.T) {
	pub, priv := testKeyPair(t)
	svc := NewTknSvc(priv, pub, testCfg())

	testSid := "session-123"
	resp, err := svc.Issue(IssueReq{
		Sub:   "spiffe://test.local/agent/orch-1/task-1/abc123",
		Scope: []string{"read:Customers:*"},
		Sid:   testSid,
	})
	if err != nil {
		t.Fatalf("Issue: %v", err)
	}

	claims, err := svc.Verify(resp.AccessToken)
	if err != nil {
		t.Fatalf("Verify: %v", err)
	}

	if claims.Sid != testSid {
		t.Errorf("sid = %q, want %q", claims.Sid, testSid)
	}
}

func TestIssueWithoutSid_DefaultsEmpty(t *testing.T) {
	pub, priv := testKeyPair(t)
	svc := NewTknSvc(priv, pub, testCfg())

	resp, err := svc.Issue(IssueReq{
		Sub:   "spiffe://test.local/agent/orch-1/task-1/abc123",
		Scope: []string{"read:Customers:*"},
	})
	if err != nil {
		t.Fatalf("Issue: %v", err)
	}

	claims, err := svc.Verify(resp.AccessToken)
	if err != nil {
		t.Fatalf("Verify: %v", err)
	}

	if claims.Sid != "" {
		t.Errorf("sid = %q, want empty", claims.Sid)
	}
}

func TestRenew_RevokesPredecessor(t *testing.T) {
	pub, priv := testKeyPair(t)
	svc := NewTknSvc(priv, pub, testCfg())

	resp1, err := svc.Issue(IssueReq{
		Sub:          "spiffe://test.local/agent/orch-1/task-1/abc123",
		Scope:        []string{"read:data:*"},
		TTL:          300,
		StartSession: true,
	})
	if err != nil {
		t.Fatalf("Issue: %v", err)
	}

	mock := &mockRevoker{}
	svc.SetRevoker(mock)

	resp2, err := svc.Renew(resp1.AccessToken, 0)
	if err != nil {
		t.Fatalf("Renew: %v", err)
	}
	if resp2.AccessToken == "" {
		t.Fatal("renewed token is empty")
	}

	if len(mock.revoked) != 1 {
		t.Fatalf("expected 1 revocation call, got %d", len(mock.revoked))
	}
	if !mock.revoked[resp1.Claims.Jti] {
		t.Errorf("expected predecessor JTI %q to be revoked", resp1.Claims.Jti)
	}
}

func TestRenew_RevokeFailureBlocksRenewal(t *testing.T) {
	pub, priv := testKeyPair(t)
	svc := NewTknSvc(priv, pub, testCfg())

	resp1, err := svc.Issue(IssueReq{
		Sub:          "spiffe://test.local/agent/orch-1/task-1/abc123",
		Scope:        []string{"read:data:*"},
		TTL:          300,
		StartSession: true,
	})
	if err != nil {
		t.Fatalf("Issue: %v", err)
	}

	mock := &mockRevoker{revokeErr: errors.New("revocation storage down")}
	svc.SetRevoker(mock)

	_, err = svc.Renew(resp1.AccessToken, 0)
	if err == nil {
		t.Fatal("Renew should fail when revocation fails")
	}
	if !strings.Contains(err.Error(), "revoke predecessor") {
		t.Errorf("error = %v, want 'revoke predecessor' prefix", err)
	}
}

func TestKidInJWTHeader(t *testing.T) {
	pub, priv := testKeyPair(t)
	svc := NewTknSvc(priv, pub, testCfg())

	kid := svc.Kid()
	if kid == "" {
		t.Fatal("Kid() returned empty string")
	}

	resp, err := svc.Issue(IssueReq{
		Sub:   "spiffe://test.local/agent/test-agent",
		Scope: []string{"read:data:*"},
	})
	if err != nil {
		t.Fatalf("Issue: %v", err)
	}

	// Decode the JWT header (first segment)
	parts := strings.SplitN(resp.AccessToken, ".", 3)
	if len(parts) != 3 {
		t.Fatal("token does not have 3 parts")
	}
	hdrJSON, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil {
		t.Fatalf("decode header: %v", err)
	}
	var hdr struct {
		Alg string `json:"alg"`
		Typ string `json:"typ"`
		Kid string `json:"kid"`
	}
	if err := json.Unmarshal(hdrJSON, &hdr); err != nil {
		t.Fatalf("unmarshal header: %v", err)
	}
	if hdr.Kid == "" {
		t.Fatal("kid missing from JWT header")
	}
	if hdr.Kid != kid {
		t.Errorf("header kid=%q, Kid()=%q — mismatch", hdr.Kid, kid)
	}
}

func TestKidIsRFC7638Thumbprint(t *testing.T) {
	pub, priv := testKeyPair(t)
	svc := NewTknSvc(priv, pub, testCfg())

	kid := svc.Kid()

	// Manually compute expected thumbprint: {"crv":"Ed25519","kty":"OKP","x":"<b64url>"}
	xB64 := base64.RawURLEncoding.EncodeToString(pub)
	canonical := `{"crv":"Ed25519","kty":"OKP","x":"` + xB64 + `"}`

	// SHA-256 → base64url
	h := sha256.Sum256([]byte(canonical))
	expected := base64.RawURLEncoding.EncodeToString(h[:])

	if kid != expected {
		t.Errorf("Kid()=%q, expected RFC7638=%q", kid, expected)
	}
}

func TestKidStableAcrossInstances(t *testing.T) {
	pub, priv := testKeyPair(t)
	svc1 := NewTknSvc(priv, pub, testCfg())
	svc2 := NewTknSvc(priv, pub, testCfg())

	if svc1.Kid() != svc2.Kid() {
		t.Errorf("kid not stable: %q vs %q", svc1.Kid(), svc2.Kid())
	}
}

// TestIssClaimMatchesConfig and TestVerifyRejectsWrongIssuer removed —
// IssuerURL is not present in this build.

func TestRenew_PreservesSid(t *testing.T) {
	pub, priv := testKeyPair(t)
	svc := NewTknSvc(priv, pub, testCfg())

	const testSid = "session-renew-001"
	resp1, err := svc.Issue(IssueReq{
		Sub:    "spiffe://test.local/agent/orch-1/task-1/abc123",
		Scope:  []string{"read:Customers:*"},
		TaskId: "task-1",
		OrchId: "orch-1",
		Sid:    testSid,
		// Carry an existing session (P0-3): renewal needs a session end.
		SessionExp: time.Now().Unix() + 3600,
	})
	if err != nil {
		t.Fatalf("Issue: %v", err)
	}

	resp2, err := svc.Renew(resp1.AccessToken, 0)
	if err != nil {
		t.Fatalf("Renew: %v", err)
	}

	claims2, err := svc.Verify(resp2.AccessToken)
	if err != nil {
		t.Fatalf("verify renewed: %v", err)
	}

	if claims2.Sid != testSid {
		t.Errorf("renewed sid = %q, want %q", claims2.Sid, testSid)
	}
}

func TestIssue_MaxTTL_Clamps(t *testing.T) {
	pub, priv := testKeyPair(t)
	c := testCfg()
	c.MaxTTL = 3600 // 1 hour max
	svc := NewTknSvc(priv, pub, c)

	resp, err := svc.Issue(IssueReq{
		Sub:   "spiffe://test.local/agent/test/task/abc",
		Scope: []string{"read:data:*"},
		TTL:   7200, // request 2 hours
	})
	if err != nil {
		t.Fatalf("Issue: %v", err)
	}
	if resp.ExpiresIn != 3600 {
		t.Errorf("ExpiresIn = %d, want 3600 (clamped)", resp.ExpiresIn)
	}
}

func TestIssue_MaxTTL_Zero_NoLimit(t *testing.T) {
	pub, priv := testKeyPair(t)
	c := testCfg()
	c.MaxTTL = 0 // no limit
	svc := NewTknSvc(priv, pub, c)

	resp, err := svc.Issue(IssueReq{
		Sub:   "spiffe://test.local/agent/test/task/abc",
		Scope: []string{"read:data:*"},
		TTL:   86400,
	})
	if err != nil {
		t.Fatalf("Issue: %v", err)
	}
	if resp.ExpiresIn != 86400 {
		t.Errorf("ExpiresIn = %d, want 86400 (no limit)", resp.ExpiresIn)
	}
}

func TestIssue_MaxTTL_UnderLimit_Unchanged(t *testing.T) {
	pub, priv := testKeyPair(t)
	c := testCfg()
	c.MaxTTL = 3600
	svc := NewTknSvc(priv, pub, c)

	resp, err := svc.Issue(IssueReq{
		Sub:   "spiffe://test.local/agent/test/task/abc",
		Scope: []string{"read:data:*"},
		TTL:   1800,
	})
	if err != nil {
		t.Fatalf("Issue: %v", err)
	}
	if resp.ExpiresIn != 1800 {
		t.Errorf("ExpiresIn = %d, want 1800 (under limit)", resp.ExpiresIn)
	}
}

func TestVerify_RejectsWrongAlg(t *testing.T) {
	pub, priv := testKeyPair(t)
	svc := NewTknSvc(priv, pub, testCfg())

	resp, err := svc.Issue(IssueReq{
		Sub:   "spiffe://test.local/agent/test/task/abc",
		Scope: []string{"read:data:*"},
		TTL:   300,
	})
	if err != nil {
		t.Fatalf("Issue: %v", err)
	}

	// Tamper: replace header alg with "HS256"
	parts := strings.SplitN(resp.AccessToken, ".", 3)
	hdrJSON, _ := base64.RawURLEncoding.DecodeString(parts[0])
	tampered := strings.Replace(string(hdrJSON), `"EdDSA"`, `"HS256"`, 1)
	parts[0] = base64.RawURLEncoding.EncodeToString([]byte(tampered))
	// Re-sign so signature is valid for the tampered header+payload
	signingInput := parts[0] + "." + parts[1]
	sig := ed25519.Sign(priv, []byte(signingInput))
	parts[2] = base64.RawURLEncoding.EncodeToString(sig)
	badToken := strings.Join(parts, ".")

	_, err = svc.Verify(badToken)
	if !errors.Is(err, ErrInvalidToken) {
		t.Errorf("Verify(alg=HS256) = %v, want ErrInvalidToken", err)
	}
}

func TestVerify_RejectsWrongKid(t *testing.T) {
	pub, priv := testKeyPair(t)
	svc := NewTknSvc(priv, pub, testCfg())

	resp, err := svc.Issue(IssueReq{
		Sub:   "spiffe://test.local/agent/test/task/abc",
		Scope: []string{"read:data:*"},
		TTL:   300,
	})
	if err != nil {
		t.Fatalf("Issue: %v", err)
	}

	// Tamper: replace kid with a wrong value
	parts := strings.SplitN(resp.AccessToken, ".", 3)
	hdr := jwtHeader{Alg: "EdDSA", Typ: "JWT", Kid: "wrong-kid-value"}
	hdrBytes, _ := json.Marshal(hdr)
	parts[0] = base64.RawURLEncoding.EncodeToString(hdrBytes)
	signingInput := parts[0] + "." + parts[1]
	sig := ed25519.Sign(priv, []byte(signingInput))
	parts[2] = base64.RawURLEncoding.EncodeToString(sig)
	badToken := strings.Join(parts, ".")

	_, err = svc.Verify(badToken)
	if !errors.Is(err, ErrInvalidToken) {
		t.Errorf("Verify(wrong kid) = %v, want ErrInvalidToken", err)
	}
}

func TestVerify_AcceptsEmptyKid(t *testing.T) {
	pub, priv := testKeyPair(t)
	svc := NewTknSvc(priv, pub, testCfg())

	resp, err := svc.Issue(IssueReq{
		Sub:   "spiffe://test.local/agent/test/task/abc",
		Scope: []string{"read:data:*"},
		TTL:   300,
	})
	if err != nil {
		t.Fatalf("Issue: %v", err)
	}

	// Tamper: remove kid from header (backward compat for old tokens)
	parts := strings.SplitN(resp.AccessToken, ".", 3)
	hdr := jwtHeader{Alg: "EdDSA", Typ: "JWT", Kid: ""}
	hdrBytes, _ := json.Marshal(hdr)
	parts[0] = base64.RawURLEncoding.EncodeToString(hdrBytes)
	signingInput := parts[0] + "." + parts[1]
	sig := ed25519.Sign(priv, []byte(signingInput))
	parts[2] = base64.RawURLEncoding.EncodeToString(sig)
	token := strings.Join(parts, ".")

	_, err = svc.Verify(token)
	if err != nil {
		t.Errorf("Verify(empty kid) should succeed, got %v", err)
	}
}

func TestVerify_RejectsRevokedToken(t *testing.T) {
	pub, priv := testKeyPair(t)
	svc := NewTknSvc(priv, pub, testCfg())

	resp, err := svc.Issue(IssueReq{
		Sub:   "spiffe://test.local/agent/test/task/abc",
		Scope: []string{"read:data:*"},
		TTL:   300,
	})
	if err != nil {
		t.Fatalf("Issue: %v", err)
	}

	// Verify the token first to get its JTI, then mark it as revoked
	claims, err := svc.Verify(resp.AccessToken)
	if err != nil {
		t.Fatalf("first Verify should pass: %v", err)
	}
	mock := &mockRevoker{revoked: map[string]bool{claims.Jti: true}}
	svc.SetRevoker(mock)

	got, err := svc.Verify(resp.AccessToken)
	if !errors.Is(err, ErrTokenRevoked) {
		t.Errorf("Verify(revoked) = %v, want ErrTokenRevoked", err)
	}
	if got != nil {
		t.Errorf("Verify(revoked) returned claims")
	}
	var re *RevokedError
	if !errors.As(fmt.Errorf("wrapped: %w", err), &re) {
		t.Fatalf("Verify(revoked) = %T, want *RevokedError", err)
	}
	if re.Sub != claims.Sub || re.TaskId != claims.TaskId || re.OrchId != claims.OrchId {
		t.Errorf("owner = %q %q %q, want the token's", re.Sub, re.TaskId, re.OrchId)
	}
	if re.Jti != claims.Jti {
		t.Errorf("jti = %q, want the token's %q", re.Jti, claims.Jti)
	}

	// A token the broker cannot trust never names an owner, or a forgery
	// could put someone else's name in the audit log.
	bad := resp.AccessToken[:len(resp.AccessToken)-4] + "AAAA"
	expired, err := svc.sign(&TknClaims{Sub: claims.Sub, Jti: claims.Jti, Exp: time.Now().Unix() - 60})
	if err != nil {
		t.Fatalf("sign: %v", err)
	}
	other, err := svc.sign(&TknClaims{Sub: "someone-else", Jti: claims.Jti, Exp: time.Now().Unix() + 60})
	if err != nil {
		t.Fatalf("sign: %v", err)
	}
	parts := strings.Split(resp.AccessToken, ".")
	spliced := parts[0] + "." + strings.Split(other, ".")[1] + "." + parts[2]
	for name, tok := range map[string]string{"tampered": bad, "tampered payload": spliced, "not a token": "abc", "expired": expired} {
		t.Run(name, func(t *testing.T) {
			_, err := svc.Verify(tok)
			var re *RevokedError
			if err == nil || errors.As(err, &re) {
				t.Errorf("Verify = %v, want a plain failure", err)
			}
		})
	}
}

// --- SEC-A1 regression: TTL carry-forward on renewal ---

func TestRenew_PreservesTTL(t *testing.T) {
	pub, priv := testKeyPair(t)

	tests := []struct {
		name      string
		issueTTL  int
		maxTTL    int
		wantRenew int
	}{
		{
			name:      "custom TTL preserved on renewal",
			issueTTL:  120,
			maxTTL:    0,
			wantRenew: 120,
		},
		{
			name:      "default TTL preserved on renewal",
			issueTTL:  0, // falls back to DefaultTTL=300
			maxTTL:    0,
			wantRenew: 300,
		},
		{
			name:      "MaxTTL clamps renewed token",
			issueTTL:  7200,
			maxTTL:    3600,
			wantRenew: 3600,
		},
		{
			name:      "TTL under MaxTTL unchanged on renewal",
			issueTTL:  1800,
			maxTTL:    3600,
			wantRenew: 1800,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := testCfg()
			c.DefaultTTL = 300
			c.MaxTTL = tt.maxTTL
			svc := NewTknSvc(priv, pub, c)

			resp1, err := svc.Issue(IssueReq{
				Sub:          "spiffe://test.local/agent/orch-1/task-1/abc123",
				Scope:        []string{"read:data:*"},
				TTL:          tt.issueTTL,
				StartSession: true,
			})
			if err != nil {
				t.Fatalf("Issue: %v", err)
			}

			resp2, err := svc.Renew(resp1.AccessToken, 0)
			if err != nil {
				t.Fatalf("Renew: %v", err)
			}

			if resp2.ExpiresIn != tt.wantRenew {
				t.Errorf("ExpiresIn = %d, want %d", resp2.ExpiresIn, tt.wantRenew)
			}
		})
	}

	// Verify the old bug is fixed: renewal must NOT escalate to DefaultTTL.
	t.Run("renewal does not escalate to DefaultTTL", func(t *testing.T) {
		c := testCfg()
		c.DefaultTTL = 300

		shortSvc := NewTknSvc(priv, pub, c)
		resp, err := shortSvc.Issue(IssueReq{
			Sub:          "spiffe://test.local/agent/orch-1/task-1/abc123",
			Scope:        []string{"read:data:*"},
			TTL:          60,
			StartSession: true,
		})
		if err != nil {
			t.Fatalf("Issue: %v", err)
		}

		renewed, err := shortSvc.Renew(resp.AccessToken, 0)
		if err != nil {
			t.Fatalf("Renew: %v", err)
		}

		if renewed.ExpiresIn == 300 {
			t.Error("renewal escalated TTL to DefaultTTL — SEC-A1 ceiling bypass bug")
		}
		if renewed.ExpiresIn != 60 {
			t.Errorf("ExpiresIn = %d, want 60 (original TTL)", renewed.ExpiresIn)
		}
	})

}

func TestVerify_RejectsZeroExpiry(t *testing.T) {
	now := time.Now().Unix()
	claims := &TknClaims{
		Iss:   "test-issuer",
		Sub:   "spiffe://test.local/agent/test/task/abc",
		Jti:   "test-jti-zero-exp",
		Iat:   now,
		Nbf:   now,
		Exp:   0,
		Scope: []string{"read:data:*"},
	}
	err := claims.Validate()
	if !errors.Is(err, ErrNoExpiry) {
		t.Errorf("Validate(exp=0) = %v, want ErrNoExpiry", err)
	}
}

// TestIssue_NotAfter pins P0-7: a caller can say "end no later than", and
// Issue caps the end time itself (not only a duration), so a clock second
// cannot push a delegated token past the token that made it.
func TestIssue_NotAfter(t *testing.T) {
	pub, priv := testKeyPair(t)
	svc := NewTknSvc(priv, pub, testCfg())
	now := time.Now().Unix()

	cases := []struct {
		name     string
		ttl      int
		notAfter int64
		wantErr  error
		maxLife  int64 // exp - iat must be at most this
		minLife  int64 // and at least this
	}{
		{"no cap", 120, 0, nil, 120, 120},
		{"cap earlier than ttl", 300, now + 20, nil, 20, 18},
		{"cap later than ttl", 30, now + 600, nil, 30, 30},
		{"cap already passed", 30, now - 1, ErrNotAfterPassed, 0, 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			resp, err := svc.Issue(IssueReq{Sub: "spiffe://test.local/agent/o/t/a", Scope: []string{"read:data:*"}, TTL: tc.ttl, NotAfter: tc.notAfter})
			if tc.wantErr != nil {
				if !errors.Is(err, tc.wantErr) {
					t.Fatalf("err = %v, want %v", err, tc.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("Issue: %v", err)
			}
			life := resp.Claims.Exp - resp.Claims.Iat
			if life > tc.maxLife || life < tc.minLife {
				t.Errorf("lifetime %d, want %d..%d", life, tc.minLife, tc.maxLife)
			}
			if int64(resp.ExpiresIn) != life {
				t.Errorf("ExpiresIn %d does not match exp-iat %d", resp.ExpiresIn, life)
			}
			if tc.notAfter > 0 && resp.Claims.Exp > tc.notAfter {
				t.Errorf("exp %d is later than NotAfter %d", resp.Claims.Exp, tc.notAfter)
			}
		})
	}
}
