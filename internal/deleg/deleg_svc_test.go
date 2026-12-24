// SPDX-License-Identifier: LicenseRef-PolyForm-Internal-Use-1.0.0

package deleg

import (
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/devonartis/agentwrit/internal/audit"
	"github.com/devonartis/agentwrit/internal/cfg"
	"github.com/devonartis/agentwrit/internal/identity"
	"github.com/devonartis/agentwrit/internal/store"
	"github.com/devonartis/agentwrit/internal/token"
)

func newTestDelegSvc(t *testing.T) (*DelegSvc, *token.TknSvc, *store.SqlStore) {
	t.Helper()
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatalf("generate key: %v", err)
	}
	tknSvc := token.NewTknSvc(priv, pub, cfg.Cfg{DefaultTTL: 300, Issuer: "test-issuer", TrustDomain: "test.local"})
	st := store.NewSqlStore()
	if err := st.InitDB(filepath.Join(t.TempDir(), "test.db")); err != nil {
		t.Fatalf("init db: %v", err)
	}
	t.Cleanup(func() { st.Close() })
	// The apps that tests put agents in; delegation reads their current limit.
	for _, id := range []string{"app-a", "app-b"} {
		if err := st.SaveApp(store.AppRecord{AppID: id, Name: id, ClientID: id, ClientSecretHash: "h", Status: "active",
			ScopeCeiling: []string{"read:data:*", "write:data:*"}, TokenTTL: 1800}); err != nil {
			t.Fatalf("save app: %v", err)
		}
	}
	delegSvc := NewDelegSvc(tknSvc, st, nil, priv)
	return delegSvc, tknSvc, st
}

// registerAgent stores an agent with a real 32-byte Ed25519 key, as
// registration does; a delegated token is bound to it (P0-2).
func registerAgent(t *testing.T, st *store.SqlStore, agentID string) ed25519.PublicKey {
	t.Helper()
	pub, _, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatalf("generate agent key: %v", err)
	}
	saveAgentKey(t, st, agentID, pub)
	return pub
}

func saveAgentKey(t *testing.T, st *store.SqlStore, agentID string, key []byte) {
	t.Helper()
	_, task, _, err := identity.ParseSpiffeId(agentID)
	if err != nil {
		t.Fatalf("agent ID: %v", err)
	}
	err = st.SaveAgent(store.AgentRecord{
		AgentID:      agentID,
		TaskID:       task,
		PublicKey:    key,
		Scope:        []string{"read:data:*"},
		RegisteredAt: time.Now(),
		LastSeen:     time.Now(),
	})
	if err != nil {
		t.Fatalf("save agent: %v", err)
	}
}

func TestDelegate_Success(t *testing.T) {
	delegSvc, tknSvc, st := newTestDelegSvc(t)

	delegator := "spiffe://test/agent/o/t/delegator"
	delegate := "spiffe://test/agent/o/t/delegate"
	registerAgent(t, st, delegator)
	registerAgent(t, st, delegate)

	// Issue a token for the delegator.
	issResp, err := tknSvc.Issue(token.IssueReq{
		Sub:   delegator,
		Scope: []string{"read:data:*", "write:data:*"},
		TTL:   300,
	})
	if err != nil {
		t.Fatalf("issue delegator token: %v", err)
	}

	// Delegate with attenuated scope.
	resp, err := delegSvc.Delegate(issResp.Claims, DelegReq{
		DelegateTo: delegate,
		Scope:      []string{"read:data:*"},
		TTL:        60,
	})
	if err != nil {
		t.Fatalf("delegate: %v", err)
	}

	if resp.AccessToken == "" {
		t.Error("expected non-empty access_token")
	}
	if resp.ExpiresIn != 60 {
		t.Errorf("expected expires_in=60, got %d", resp.ExpiresIn)
	}
	if len(resp.DelegationChain) != 1 {
		t.Fatalf("expected 1 entry in delegation chain, got %d", len(resp.DelegationChain))
	}
	if resp.DelegationChain[0].Agent != delegator {
		t.Errorf("expected chain[0].Agent=%s, got %s", delegator, resp.DelegationChain[0].Agent)
	}

	// Verify the delegated token is valid.
	claims, err := tknSvc.Verify(resp.AccessToken)
	if err != nil {
		t.Fatalf("delegated token should be valid: %v", err)
	}
	if claims.Sub != delegate {
		t.Errorf("expected sub=%s, got %s", delegate, claims.Sub)
	}
	if len(claims.Scope) != 1 || claims.Scope[0] != "read:data:*" {
		t.Errorf("expected attenuated scope [read:data:*], got %v", claims.Scope)
	}
}

func TestDelegate_ScopeEscalation(t *testing.T) {
	delegSvc, tknSvc, st := newTestDelegSvc(t)

	delegator := "spiffe://test/agent/o/t/d1"
	delegate := "spiffe://test/agent/o/t/d2"
	registerAgent(t, st, delegator)
	registerAgent(t, st, delegate)

	issResp, _ := tknSvc.Issue(token.IssueReq{
		Sub:   delegator,
		Scope: []string{"read:data:*"},
		TTL:   300,
	})

	// Try to escalate scope beyond what delegator has.
	_, err := delegSvc.Delegate(issResp.Claims, DelegReq{
		DelegateTo: delegate,
		Scope:      []string{"read:data:*", "write:data:*"},
	})
	if !errors.Is(err, ErrScopeViolation) {
		t.Errorf("expected ErrScopeViolation, got: %v", err)
	}
}

func TestDelegate_DepthLimit(t *testing.T) {
	delegSvc, tknSvc, st := newTestDelegSvc(t)

	delegate := "spiffe://test/agent/o/t/deep"
	registerAgent(t, st, delegate)

	// Build a chain that is already at maxDelegDepth (5).
	chain := make([]token.DelegRecord, maxDelegDepth)
	for i := range chain {
		chain[i] = token.DelegRecord{
			Agent:       "spiffe://test/agent/o/t/level-" + string(rune('0'+i)),
			Scope:       []string{"read:data:*"},
			DelegatedAt: time.Now(),
		}
	}

	issResp, _ := tknSvc.Issue(token.IssueReq{
		Sub:        "spiffe://test/agent/o/t/at-limit",
		Scope:      []string{"read:data:*"},
		TTL:        300,
		DelegChain: chain,
	})

	_, err := delegSvc.Delegate(issResp.Claims, DelegReq{
		DelegateTo: delegate,
		Scope:      []string{"read:data:*"},
	})
	if !errors.Is(err, ErrDepthExceeded) {
		t.Errorf("expected ErrDepthExceeded, got: %v", err)
	}
}

func TestDelegate_DelegateNotFound(t *testing.T) {
	delegSvc, tknSvc, _ := newTestDelegSvc(t)

	issResp, _ := tknSvc.Issue(token.IssueReq{
		Sub:   "spiffe://test/agent/o/t/d1",
		Scope: []string{"read:data:*"},
		TTL:   300,
	})

	_, err := delegSvc.Delegate(issResp.Claims, DelegReq{
		DelegateTo: "spiffe://test/agent/o/t/nonexistent",
		Scope:      []string{"read:data:*"},
	})
	if !errors.Is(err, ErrDelegateNotFound) {
		t.Errorf("expected ErrDelegateNotFound, got: %v", err)
	}
}

func TestDelegate_MissingDelegateTo(t *testing.T) {
	delegSvc, tknSvc, _ := newTestDelegSvc(t)

	issResp, _ := tknSvc.Issue(token.IssueReq{
		Sub:   "spiffe://test/agent/o/t/d1",
		Scope: []string{"read:data:*"},
		TTL:   300,
	})

	_, err := delegSvc.Delegate(issResp.Claims, DelegReq{
		DelegateTo: "",
		Scope:      []string{"read:data:*"},
	})
	if !errors.Is(err, ErrMissingField) {
		t.Errorf("expected ErrMissingField, got: %v", err)
	}
}

func TestDelegate_MissingScope(t *testing.T) {
	delegSvc, tknSvc, _ := newTestDelegSvc(t)

	issResp, _ := tknSvc.Issue(token.IssueReq{
		Sub:   "spiffe://test/agent/o/t/d1",
		Scope: []string{"read:data:*"},
		TTL:   300,
	})

	_, err := delegSvc.Delegate(issResp.Claims, DelegReq{
		DelegateTo: "spiffe://test/agent/o/t/d2",
		Scope:      nil,
	})
	if !errors.Is(err, ErrMissingField) {
		t.Errorf("expected ErrMissingField, got: %v", err)
	}
}

func TestDelegate_DefaultTTL(t *testing.T) {
	delegSvc, tknSvc, st := newTestDelegSvc(t)

	delegator := "spiffe://test/agent/o/t/dtl1"
	delegate := "spiffe://test/agent/o/t/dtl2"
	registerAgent(t, st, delegator)
	registerAgent(t, st, delegate)

	issResp, _ := tknSvc.Issue(token.IssueReq{
		Sub:   delegator,
		Scope: []string{"read:data:*"},
		TTL:   300,
	})

	// TTL=0 should default to 60.
	resp, err := delegSvc.Delegate(issResp.Claims, DelegReq{
		DelegateTo: delegate,
		Scope:      []string{"read:data:*"},
		TTL:        0,
	})
	if err != nil {
		t.Fatalf("delegate: %v", err)
	}
	if resp.ExpiresIn != 60 {
		t.Errorf("expected default TTL=60, got %d", resp.ExpiresIn)
	}
}

func TestDelegate_ChainGrows(t *testing.T) {
	delegSvc, tknSvc, st := newTestDelegSvc(t)

	a1 := "spiffe://test/agent/o/t/a1"
	a2 := "spiffe://test/agent/o/t/a2"
	a3 := "spiffe://test/agent/o/t/a3"
	registerAgent(t, st, a1)
	registerAgent(t, st, a2)
	registerAgent(t, st, a3)

	// a1 delegates to a2.
	issResp1, _ := tknSvc.Issue(token.IssueReq{
		Sub:   a1,
		Scope: []string{"read:data:*"},
		TTL:   300,
	})
	resp1, err := delegSvc.Delegate(issResp1.Claims, DelegReq{
		DelegateTo: a2,
		Scope:      []string{"read:data:*"},
		TTL:        120,
	})
	if err != nil {
		t.Fatalf("first delegation: %v", err)
	}
	if len(resp1.DelegationChain) != 1 {
		t.Fatalf("expected chain length=1, got %d", len(resp1.DelegationChain))
	}

	// a2 delegates to a3 using the delegated token.
	claims2, err := tknSvc.Verify(resp1.AccessToken)
	if err != nil {
		t.Fatalf("verify delegated token: %v", err)
	}

	resp2, err := delegSvc.Delegate(claims2, DelegReq{
		DelegateTo: a3,
		Scope:      []string{"read:data:*"},
		TTL:        60,
	})
	if err != nil {
		t.Fatalf("second delegation: %v", err)
	}
	if len(resp2.DelegationChain) != 2 {
		t.Fatalf("expected chain length=2, got %d", len(resp2.DelegationChain))
	}
	if resp2.DelegationChain[0].Agent != a1 {
		t.Errorf("expected chain[0].Agent=%s, got %s", a1, resp2.DelegationChain[0].Agent)
	}
	if resp2.DelegationChain[1].Agent != a2 {
		t.Errorf("expected chain[1].Agent=%s, got %s", a2, resp2.DelegationChain[1].Agent)
	}
}

func TestDelegate_SignaturePopulated(t *testing.T) {
	delegSvc, tknSvc, st := newTestDelegSvc(t)

	delegator := "spiffe://test/agent/o/t/sig-d1"
	delegate := "spiffe://test/agent/o/t/sig-d2"
	registerAgent(t, st, delegator)
	registerAgent(t, st, delegate)

	issResp, err := tknSvc.Issue(token.IssueReq{
		Sub:   delegator,
		Scope: []string{"read:data:*"},
		TTL:   300,
	})
	if err != nil {
		t.Fatalf("issue delegator token: %v", err)
	}

	resp, err := delegSvc.Delegate(issResp.Claims, DelegReq{
		DelegateTo: delegate,
		Scope:      []string{"read:data:*"},
		TTL:        60,
	})
	if err != nil {
		t.Fatalf("delegate: %v", err)
	}

	// Every delegation record MUST have a non-empty signature.
	for i, rec := range resp.DelegationChain {
		if rec.Signature == "" {
			t.Errorf("chain[%d].Signature is empty", i)
		}
	}

	// Verify the signature is valid Ed25519 over canonical content.
	rec := resp.DelegationChain[0]
	content := rec.Agent + "|" + scopeCSV(rec.Scope) + "|" + rec.DelegatedAt.Format(time.RFC3339Nano)
	sigBytes, err := hex.DecodeString(rec.Signature)
	if err != nil {
		t.Fatalf("decode signature hex: %v", err)
	}
	pubKey := delegSvc.signingKey.Public().(ed25519.PublicKey)
	if !ed25519.Verify(pubKey, []byte(content), sigBytes) {
		t.Error("delegation record signature verification failed")
	}
}

func TestDelegate_ChainHashPopulated(t *testing.T) {
	delegSvc, tknSvc, st := newTestDelegSvc(t)

	delegator := "spiffe://test/agent/o/t/hash-d1"
	delegate := "spiffe://test/agent/o/t/hash-d2"
	registerAgent(t, st, delegator)
	registerAgent(t, st, delegate)

	issResp, err := tknSvc.Issue(token.IssueReq{
		Sub:   delegator,
		Scope: []string{"read:data:*"},
		TTL:   300,
	})
	if err != nil {
		t.Fatalf("issue delegator token: %v", err)
	}

	resp, err := delegSvc.Delegate(issResp.Claims, DelegReq{
		DelegateTo: delegate,
		Scope:      []string{"read:data:*"},
		TTL:        60,
	})
	if err != nil {
		t.Fatalf("delegate: %v", err)
	}

	// Verify the delegated token contains a chain_hash claim.
	claims, err := tknSvc.Verify(resp.AccessToken)
	if err != nil {
		t.Fatalf("verify delegated token: %v", err)
	}
	if claims.ChainHash == "" {
		t.Fatal("expected non-empty chain_hash in delegated token claims")
	}

	// Recompute and verify the hash matches.
	chainJSON, err := json.Marshal(resp.DelegationChain)
	if err != nil {
		t.Fatalf("marshal chain: %v", err)
	}
	h := sha256.Sum256(chainJSON)
	expected := hex.EncodeToString(h[:])
	if claims.ChainHash != expected {
		t.Errorf("chain_hash mismatch: got %s, want %s", claims.ChainHash, expected)
	}
}

func TestDelegate_ChainSignaturesGrowWithChain(t *testing.T) {
	delegSvc, tknSvc, st := newTestDelegSvc(t)

	a1 := "spiffe://test/agent/o/t/cs1"
	a2 := "spiffe://test/agent/o/t/cs2"
	a3 := "spiffe://test/agent/o/t/cs3"
	registerAgent(t, st, a1)
	registerAgent(t, st, a2)
	registerAgent(t, st, a3)

	// a1 -> a2
	issResp1, _ := tknSvc.Issue(token.IssueReq{
		Sub:   a1,
		Scope: []string{"read:data:*"},
		TTL:   300,
	})
	resp1, err := delegSvc.Delegate(issResp1.Claims, DelegReq{
		DelegateTo: a2,
		Scope:      []string{"read:data:*"},
		TTL:        120,
	})
	if err != nil {
		t.Fatalf("first delegation: %v", err)
	}
	if resp1.DelegationChain[0].Signature == "" {
		t.Error("first chain entry missing signature")
	}

	// a2 -> a3
	claims2, _ := tknSvc.Verify(resp1.AccessToken)
	resp2, err := delegSvc.Delegate(claims2, DelegReq{
		DelegateTo: a3,
		Scope:      []string{"read:data:*"},
		TTL:        60,
	})
	if err != nil {
		t.Fatalf("second delegation: %v", err)
	}

	// Both entries should have signatures.
	for i, rec := range resp2.DelegationChain {
		if rec.Signature == "" {
			t.Errorf("chain[%d].Signature is empty after second delegation", i)
		}
	}

	// The chain_hash in the second token should differ from the first.
	claims3, _ := tknSvc.Verify(resp2.AccessToken)
	claims1, _ := tknSvc.Verify(resp1.AccessToken)
	if claims3.ChainHash == claims1.ChainHash {
		t.Error("chain_hash should differ between delegation depths")
	}
}

func TestDelegate_ScopeViolation_AuditsEvent(t *testing.T) {
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatalf("generate key: %v", err)
	}
	tknSvc := token.NewTknSvc(priv, pub, cfg.Cfg{DefaultTTL: 300, Issuer: "test-issuer", TrustDomain: "test.local"})
	st := store.NewSqlStore()
	al := audit.NewAuditLog(nil)
	delegSvc := NewDelegSvc(tknSvc, st, al, priv)

	delegator := "spiffe://test/agent/o/t/delegator"
	delegate := "spiffe://test/agent/o/t/delegate"
	registerAgent(t, st, delegator)
	registerAgent(t, st, delegate)

	delegatorClaims := &token.TknClaims{
		Sub:    delegator,
		Scope:  []string{"read:data:*"},
		TaskId: "task-1",
		OrchId: "orch-1",
	}

	_, err = delegSvc.Delegate(delegatorClaims, DelegReq{
		DelegateTo: delegate,
		Scope:      []string{"write:data:*"},
	})
	if !errors.Is(err, ErrScopeViolation) {
		t.Fatalf("expected ErrScopeViolation, got %v", err)
	}

	events := al.Events()
	if len(events) != 1 {
		t.Fatalf("expected 1 audit event, got %d", len(events))
	}
	if events[0].EventType != audit.EventDelegationAttenuationViolation {
		t.Errorf("expected event_type=%s, got %s", audit.EventDelegationAttenuationViolation, events[0].EventType)
	}
	if events[0].AgentID != delegator {
		t.Errorf("expected agent_id=%s, got %s", delegator, events[0].AgentID)
	}
}

// TestDelegate_OnlyAgents pins P0-6 D1 (AC-01, AC-02, AC-08, AC-09): only an
// agent may delegate, a reserved permission is never delegated, and normal
// agent-to-agent delegation is unchanged. A refused non-agent delegator is
// audited as scope_violation, outcome denied, naming the caller.
func TestDelegate_OnlyAgents(t *testing.T) {
	const delegator = "spiffe://test/agent/o/t/delegator"
	const delegate = "spiffe://test/agent/o/t/delegate"

	cases := []struct {
		name      string
		sub       string
		held      []string
		requested []string
		wantErr   error
		wantAudit bool
	}{
		{"operator token", "admin", []string{"admin:audit:*", "admin:revoke:*"}, []string{"admin:audit:*"}, ErrDelegatorNotAgent, true},
		{"app token, the 11 Nov escape", "app:app-1", []string{"app:launch-tokens:*", "app:agents:*"}, []string{"app:launch-tokens:*"}, ErrDelegatorNotAgent, true},
		{"agent-looking but not a full agent id", "spiffe://test/agent/x", []string{"read:data:*"}, []string{"read:data:*"}, ErrDelegatorNotAgent, true},
		{"agent holding a reserved permission (pre-upgrade token)", delegator, []string{"read:data:*", "admin:audit:*"}, []string{"admin:audit:*"}, ErrReservedScope, false},
		{"agent delegates narrower", delegator, []string{"read:data:*"}, []string{"read:data:report-7"}, nil, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			pub, priv, err := ed25519.GenerateKey(rand.Reader)
			if err != nil {
				t.Fatalf("generate key: %v", err)
			}
			tknSvc := token.NewTknSvc(priv, pub, cfg.Cfg{DefaultTTL: 300, Issuer: "test-issuer", TrustDomain: "test.local"})
			st := store.NewSqlStore()
			al := audit.NewAuditLog(nil)
			delegSvc := NewDelegSvc(tknSvc, st, al, priv)
			registerAgent(t, st, delegator)
			registerAgent(t, st, delegate)

			resp, err := delegSvc.Delegate(&token.TknClaims{Sub: tc.sub, Scope: tc.held, TaskId: "task-1", OrchId: "orch-1", Exp: time.Now().Add(5 * time.Minute).Unix()},
				DelegReq{DelegateTo: delegate, Scope: tc.requested, TTL: 60})

			if tc.wantErr == nil {
				if err != nil {
					t.Fatalf("delegate: %v", err)
				}
				claims, err := tknSvc.Verify(resp.AccessToken)
				if err != nil {
					t.Fatalf("verify delegated token: %v", err)
				}
				if claims.Sub != delegate || len(claims.Scope) != 1 || claims.Scope[0] != "read:data:report-7" {
					t.Errorf("delegated token sub=%q scope=%v, want %q [read:data:report-7]", claims.Sub, claims.Scope, delegate)
				}
				return
			}
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("error = %v, want %v", err, tc.wantErr)
			}
			if resp != nil {
				t.Errorf("a token was issued despite the refusal")
			}
			if !tc.wantAudit {
				return
			}
			found := 0
			for _, e := range al.Events() {
				if e.EventType == audit.EventScopeViolation && e.Outcome == "denied" && e.AgentID == tc.sub {
					found++
				}
			}
			if found != 1 {
				t.Errorf("want one scope_violation/denied entry for %s, got %d; events %+v", tc.sub, found, al.Events())
			}
		})
	}
}

// TestDelegate_ReservedScopeAuditIsQuoted: a caller-supplied scope is quoted
// in the audit detail, so a crafted value with "|" separators cannot make the
// line look like a different event (P0-6 security review).
func TestDelegate_ReservedScopeAuditIsQuoted(t *testing.T) {
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatalf("generate key: %v", err)
	}
	tknSvc := token.NewTknSvc(priv, pub, cfg.Cfg{DefaultTTL: 300, Issuer: "test-issuer", TrustDomain: "test.local"})
	st := store.NewSqlStore()
	al := audit.NewAuditLog(nil)
	delegSvc := NewDelegSvc(tknSvc, st, al, priv)
	const delegator = "spiffe://test/agent/o/t/delegator"
	const delegate = "spiffe://test/agent/o/t/delegate"
	registerAgent(t, st, delegator)
	registerAgent(t, st, delegate)

	crafted := "admin:x:y | outcome=success"
	_, err = delegSvc.Delegate(&token.TknClaims{Sub: delegator, Scope: []string{crafted}},
		DelegReq{DelegateTo: delegate, Scope: []string{crafted}})
	if !errors.Is(err, ErrReservedScope) {
		t.Fatalf("err = %v, want ErrReservedScope", err)
	}
	events := al.Events()
	if len(events) != 1 || !strings.Contains(events[0].Detail, `reserved="admin:x:y | outcome=success"`) {
		t.Errorf("audit detail does not quote the crafted scope: %+v", events)
	}
}

// TestDelegate_Lifetime pins P0-7 D1 (AC-01..AC-04 and the edge cases): a
// delegated token never ends later than the token that made it, at any depth,
// and expires_in states the real lifetime.
func TestDelegate_Lifetime(t *testing.T) {
	const giver = "spiffe://test/agent/o/t/giver"
	const taker = "spiffe://test/agent/o/t/taker"

	cases := []struct {
		name     string
		giverTTL int
		askTTL   int
		maxLife  int // expires_in at most
		minLife  int // and at least
	}{
		{"24 h asked, 60 s left", 60, 86400, 60, 58},
		{"shorter asked, given as asked", 300, 30, 30, 30},
		{"default with 20 s left", 20, 0, 20, 18},
		{"negative ttl is the default, then capped", 20, -5, 20, 18},
		{"default with plenty left is unchanged", 300, 0, 60, 60},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			delegSvc, tknSvc, st := newTestDelegSvc(t)
			registerAgent(t, st, giver)
			registerAgent(t, st, taker)
			g, err := tknSvc.Issue(token.IssueReq{Sub: giver, Scope: []string{"read:data:*"}, TTL: tc.giverTTL})
			if err != nil {
				t.Fatalf("issue giver: %v", err)
			}
			resp, err := delegSvc.Delegate(g.Claims, DelegReq{DelegateTo: taker, Scope: []string{"read:data:*"}, TTL: tc.askTTL})
			if err != nil {
				t.Fatalf("delegate: %v", err)
			}
			claims, err := tknSvc.Verify(resp.AccessToken)
			if err != nil {
				t.Fatalf("verify: %v", err)
			}
			if claims.Exp > g.Claims.Exp {
				t.Errorf("delegated token ends at %d, later than its source %d", claims.Exp, g.Claims.Exp)
			}
			if resp.ExpiresIn > tc.maxLife || resp.ExpiresIn < tc.minLife {
				t.Errorf("expires_in %d, want %d..%d", resp.ExpiresIn, tc.minLife, tc.maxLife)
			}
		})
	}

	t.Run("chain of three ends with the first token", func(t *testing.T) {
		delegSvc, tknSvc, st := newTestDelegSvc(t)
		a, b, c := "spiffe://test/agent/o/t/a", "spiffe://test/agent/o/t/b", "spiffe://test/agent/o/t/c"
		registerAgent(t, st, a)
		registerAgent(t, st, b)
		registerAgent(t, st, c)
		ga, err := tknSvc.Issue(token.IssueReq{Sub: a, Scope: []string{"read:data:*"}, TTL: 60})
		if err != nil {
			t.Fatalf("issue a: %v", err)
		}
		rb, err := delegSvc.Delegate(ga.Claims, DelegReq{DelegateTo: b, Scope: []string{"read:data:*"}, TTL: 86400})
		if err != nil {
			t.Fatalf("a->b: %v", err)
		}
		cb, err := tknSvc.Verify(rb.AccessToken)
		if err != nil {
			t.Fatalf("verify b: %v", err)
		}
		rc, err := delegSvc.Delegate(cb, DelegReq{DelegateTo: c, Scope: []string{"read:data:*"}, TTL: 86400})
		if err != nil {
			t.Fatalf("b->c: %v", err)
		}
		cc, err := tknSvc.Verify(rc.AccessToken)
		if err != nil {
			t.Fatalf("verify c: %v", err)
		}
		if cc.Exp > ga.Claims.Exp {
			t.Errorf("third token ends at %d, later than the first %d", cc.Exp, ga.Claims.Exp)
		}
	})

	t.Run("giver already expired is refused and audited", func(t *testing.T) {
		pub, priv, err := ed25519.GenerateKey(rand.Reader)
		if err != nil {
			t.Fatalf("generate key: %v", err)
		}
		tknSvc := token.NewTknSvc(priv, pub, cfg.Cfg{DefaultTTL: 300, Issuer: "test-issuer", TrustDomain: "test.local"})
		st := store.NewSqlStore()
		al := audit.NewAuditLog(nil)
		delegSvc := NewDelegSvc(tknSvc, st, al, priv)
		registerAgent(t, st, giver)
		registerAgent(t, st, taker)
		// The giver holds a token handed on once, so the entry must say depth 1
		// like the other refusal entries do.
		earlier := []token.DelegRecord{{Agent: "spiffe://test/agent/o/t/earlier", Scope: []string{"read:data:*"}}}
		_, err = delegSvc.Delegate(&token.TknClaims{Sub: giver, Scope: []string{"read:data:*"}, Exp: time.Now().Unix() - 1, DelegChain: earlier},
			DelegReq{DelegateTo: taker, Scope: []string{"read:data:*"}, TTL: 30})
		if !errors.Is(err, ErrDelegatorExpired) {
			t.Fatalf("err = %v, want ErrDelegatorExpired", err)
		}
		found := 0
		for _, e := range al.Events() {
			if e.EventType == audit.EventTokenAuthFailed && e.Outcome == "denied" && e.AgentID == giver {
				found++
				if e.DelegDepth != 1 {
					t.Errorf("audit entry depth = %d, want 1", e.DelegDepth)
				}
			}
		}
		if found != 1 {
			t.Errorf("want one token_auth_failed/denied entry for the giver, got %d", found)
		}
	})
}

// TestDelegate_NotToItselfOrBackAlongChain pins P0-7 D2 (AC-05, AC-06, AC-09):
// an agent cannot hand access to itself or to anyone already in its chain;
// the refusal is audited against the caller. A fresh agent further on is fine.
func TestDelegate_NotToItselfOrBackAlongChain(t *testing.T) {
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatalf("generate key: %v", err)
	}
	tknSvc := token.NewTknSvc(priv, pub, cfg.Cfg{DefaultTTL: 300, Issuer: "test-issuer", TrustDomain: "test.local"})
	st := store.NewSqlStore()
	al := audit.NewAuditLog(nil)
	delegSvc := NewDelegSvc(tknSvc, st, al, priv)
	a, b, c := "spiffe://test/agent/o/t/a", "spiffe://test/agent/o/t/b", "spiffe://test/agent/o/t/c"
	registerAgent(t, st, a)
	registerAgent(t, st, b)
	registerAgent(t, st, c)
	ga, _ := tknSvc.Issue(token.IssueReq{Sub: a, Scope: []string{"read:data:*"}, TTL: 300})

	// To itself.
	resp, err := delegSvc.Delegate(ga.Claims, DelegReq{DelegateTo: a, Scope: []string{"read:data:*"}, TTL: 30})
	if !errors.Is(err, ErrDelegateInChain) || resp != nil {
		t.Fatalf("a->a: err = %v resp = %v, want ErrDelegateInChain and no token", err, resp)
	}
	found := 0
	for _, e := range al.Events() {
		if e.EventType == audit.EventScopeViolation && e.Outcome == "denied" && e.AgentID == a {
			found++
		}
	}
	if found != 1 {
		t.Errorf("want one scope_violation/denied entry for a, got %d", found)
	}

	// Back along the chain: a -> b, then b (with the delegated token) -> a.
	rb, err := delegSvc.Delegate(ga.Claims, DelegReq{DelegateTo: b, Scope: []string{"read:data:*"}, TTL: 60})
	if err != nil {
		t.Fatalf("a->b: %v", err)
	}
	cb, _ := tknSvc.Verify(rb.AccessToken)
	if _, err := delegSvc.Delegate(cb, DelegReq{DelegateTo: a, Scope: []string{"read:data:*"}, TTL: 30}); !errors.Is(err, ErrDelegateInChain) {
		t.Fatalf("b->a: err = %v, want ErrDelegateInChain", err)
	}
	// b to itself with the delegated token.
	if _, err := delegSvc.Delegate(cb, DelegReq{DelegateTo: b, Scope: []string{"read:data:*"}, TTL: 30}); !errors.Is(err, ErrDelegateInChain) {
		t.Fatalf("b->b: err = %v, want ErrDelegateInChain", err)
	}
	// Forward to a fresh agent is unchanged.
	if _, err := delegSvc.Delegate(cb, DelegReq{DelegateTo: c, Scope: []string{"read:data:*"}, TTL: 30}); err != nil {
		t.Fatalf("b->c: %v", err)
	}
}

// P0-3: a delegated token carries no session, even when the giver holds one;
// it is bounded by the giver's exp instead.
func TestDelegate_CarriesNoSession(t *testing.T) {
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatalf("generate key: %v", err)
	}
	tknSvc := token.NewTknSvc(priv, pub, cfg.Cfg{DefaultTTL: 300, Issuer: "test-issuer", TrustDomain: "test.local", MaxSessionTTL: 3600})
	st := store.NewSqlStore()
	delegSvc := NewDelegSvc(tknSvc, st, nil, priv)

	delegator := "spiffe://test/agent/o/t/delegator"
	delegate := "spiffe://test/agent/o/t/delegate"
	registerAgent(t, st, delegator)
	registerAgent(t, st, delegate)

	giver, err := tknSvc.Issue(token.IssueReq{Sub: delegator, Scope: []string{"read:data:*"}, TTL: 300, StartSession: true})
	if err != nil {
		t.Fatalf("issue delegator token: %v", err)
	}
	resp, err := delegSvc.Delegate(giver.Claims, DelegReq{DelegateTo: delegate, Scope: []string{"read:data:*"}, TTL: 60})
	if err != nil {
		t.Fatalf("delegate: %v", err)
	}
	claims, err := tknSvc.Verify(resp.AccessToken)
	if err != nil {
		t.Fatalf("verify: %v", err)
	}
	if claims.Sid != "" || claims.SessionExp != 0 {
		t.Errorf("sid %q session_exp %d, want none", claims.Sid, claims.SessionExp)
	}
}

// TestDelegate_BindsReceiverKey pins P0-2, D5: a delegated token names the
// receiving agent's stored key, never the giver's, at every hop; a giver
// without cnf (token from before the upgrade) still gives a bound token; a
// receiver whose stored key is not a 32-byte Ed25519 key gets nothing
// (fail closed, O5).
func TestDelegate_BindsReceiverKey(t *testing.T) {
	const (
		a = "spiffe://test/agent/o/t/a"
		b = "spiffe://test/agent/o/t/b"
		c = "spiffe://test/agent/o/t/c"
	)
	t.Run("A to B names B's key, B to C names C's", func(t *testing.T) {
		delegSvc, tknSvc, st := newTestDelegSvc(t)
		pubA := registerAgent(t, st, a)
		pubB := registerAgent(t, st, b)
		pubC := registerAgent(t, st, c)
		giver, err := tknSvc.Issue(token.IssueReq{Sub: a, Scope: []string{"read:data:*"}, TTL: 300, Cnf: &token.Cnf{Jkt: token.Thumbprint(pubA)}})
		if err != nil {
			t.Fatalf("issue A: %v", err)
		}
		toB, err := delegSvc.Delegate(giver.Claims, DelegReq{DelegateTo: b, Scope: []string{"read:data:*"}, TTL: 60})
		if err != nil {
			t.Fatalf("delegate A->B: %v", err)
		}
		clB, err := tknSvc.Verify(toB.AccessToken)
		if err != nil {
			t.Fatalf("verify B: %v", err)
		}
		if clB.Cnf == nil || clB.Cnf.Jkt != token.Thumbprint(pubB) {
			t.Fatalf("B's token cnf = %+v, want B's key %q (A's is %q)", clB.Cnf, token.Thumbprint(pubB), token.Thumbprint(pubA))
		}
		toC, err := delegSvc.Delegate(clB, DelegReq{DelegateTo: c, Scope: []string{"read:data:*"}, TTL: 30})
		if err != nil {
			t.Fatalf("delegate B->C: %v", err)
		}
		clC, err := tknSvc.Verify(toC.AccessToken)
		if err != nil {
			t.Fatalf("verify C: %v", err)
		}
		if clC.Cnf == nil || clC.Cnf.Jkt != token.Thumbprint(pubC) {
			t.Errorf("C's token cnf = %+v, want C's key %q", clC.Cnf, token.Thumbprint(pubC))
		}
	})
	t.Run("giver without cnf still gives a token bound to B", func(t *testing.T) {
		delegSvc, tknSvc, st := newTestDelegSvc(t)
		registerAgent(t, st, a)
		pubB := registerAgent(t, st, b)
		giver, err := tknSvc.Issue(token.IssueReq{Sub: a, Scope: []string{"read:data:*"}, TTL: 300})
		if err != nil {
			t.Fatalf("issue A: %v", err)
		}
		toB, err := delegSvc.Delegate(giver.Claims, DelegReq{DelegateTo: b, Scope: []string{"read:data:*"}, TTL: 60})
		if err != nil {
			t.Fatalf("delegate: %v", err)
		}
		clB, err := tknSvc.Verify(toB.AccessToken)
		if err != nil {
			t.Fatalf("verify B: %v", err)
		}
		if clB.Cnf == nil || clB.Cnf.Jkt != token.Thumbprint(pubB) {
			t.Errorf("cnf = %+v, want B's key", clB.Cnf)
		}
	})
	// Security review M1: a stored small-order key would give B a token whose
	// key binding means nothing; refuse it like a key of the wrong size.
	for _, k := range []struct {
		name string
		key  []byte
	}{{"identity key", append([]byte{1}, make([]byte, 31)...)}, {"all-zero key", make([]byte, 32)}} {
		t.Run("receiver "+k.name+": refused, no token", func(t *testing.T) {
			delegSvc, tknSvc, st := newTestDelegSvc(t)
			registerAgent(t, st, a)
			saveAgentKey(t, st, b, k.key)
			giver, err := tknSvc.Issue(token.IssueReq{Sub: a, Scope: []string{"read:data:*"}, TTL: 300})
			if err != nil {
				t.Fatalf("issue A: %v", err)
			}
			resp, err := delegSvc.Delegate(giver.Claims, DelegReq{DelegateTo: b, Scope: []string{"read:data:*"}, TTL: 60})
			if !errors.Is(err, ErrDelegateNoKey) || resp != nil {
				t.Errorf("Delegate gave a token = %v, err = %v; want no token, ErrDelegateNoKey", resp != nil, err)
			}
		})
	}
	t.Run("receiver key of 31 bytes: refused, no token", func(t *testing.T) {
		delegSvc, tknSvc, st := newTestDelegSvc(t)
		registerAgent(t, st, a)
		saveAgentKey(t, st, b, make([]byte, 31))
		giver, err := tknSvc.Issue(token.IssueReq{Sub: a, Scope: []string{"read:data:*"}, TTL: 300})
		if err != nil {
			t.Fatalf("issue A: %v", err)
		}
		resp, err := delegSvc.Delegate(giver.Claims, DelegReq{DelegateTo: b, Scope: []string{"read:data:*"}, TTL: 60})
		if !errors.Is(err, ErrDelegateNoKey) || resp != nil {
			t.Errorf("Delegate gave a token = %v, err = %v; want no token, ErrDelegateNoKey", resp != nil, err)
		}
	})
}
