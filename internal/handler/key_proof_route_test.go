// SPDX-License-Identifier: LicenseRef-PolyForm-Internal-Use-1.0.0

package handler_test

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/devonartis/agentwrit/internal/audit"
	"github.com/devonartis/agentwrit/internal/authz"
	"github.com/devonartis/agentwrit/internal/authz/keyprooftest"
	"github.com/devonartis/agentwrit/internal/cfg"
	"github.com/devonartis/agentwrit/internal/deleg"
	"github.com/devonartis/agentwrit/internal/handler"
	"github.com/devonartis/agentwrit/internal/revoke"
	"github.com/devonartis/agentwrit/internal/store"
	"github.com/devonartis/agentwrit/internal/token"
)

// P0-2 at the routes: renew, release and delegate behind the real mux,
// ValMw, KeyProofChecker and store. A token bound to a key (cnf.jkt) needs a
// DPoP proof made with that key; every proof failure is 401
// invalid_key_proof with the WWW-Authenticate header, and the presented
// token is left working. Tokens without cnf keep today's behavior (D4),
// except that renewal of an unbound agent token is refused.

const kpHost = "http://broker.test"

func kpPublicURL() *url.URL {
	u, err := url.Parse(kpHost)
	if err != nil {
		panic(err)
	}
	return u
}

// schemeFor is the Authorization scheme a client uses for tok (P2-1): DPoP
// for a key-bound token, Bearer for any other.
func schemeFor(tok string) string {
	parts := strings.Split(tok, ".")
	if len(parts) == 3 {
		if raw, err := base64.RawURLEncoding.DecodeString(parts[1]); err == nil && strings.Contains(string(raw), `"cnf"`) {
			return "DPoP "
		}
	}
	return "Bearer "
}

// fixtureAgentPriv is the agent key that the older handler tests (written
// before P0-2) bind their agent tokens to and sign proofs with, so each of
// those fixtures changes by one field and one header.
var fixtureAgentPriv = ed25519.NewKeyFromSeed([]byte("p0-2 handler test agent key 32 b"))

// fixtureCnf binds a fixture token to fixtureAgentPriv.
func fixtureCnf() *token.Cnf {
	return &token.Cnf{Jkt: token.Thumbprint(fixtureAgentPriv.Public().(ed25519.PublicKey))}
}

// withProof adds a proof for r's method and path and tok, signed with priv.
func withProof(r *http.Request, priv ed25519.PrivateKey, tok string) {
	r.Header.Set(authz.ProofHeader, keyprooftest.New(priv, r.Method, kpHost+r.URL.Path, tok, time.Now()))
}

// fixtureKeyProof is a real checker on its own store, for fixtures that
// build one handler.
func fixtureKeyProof() handler.KeyProof {
	return authz.NewKeyProofChecker(store.NewSqlStore(), nil, time.Now, kpPublicURL())
}

type kpBroker struct {
	h        http.Handler
	tkn      *token.TknSvc
	st       *store.SqlStore
	auditLog *audit.AuditLog
	kp       *authz.KeyProofChecker
}

// newKPBroker wires the three routes as cmd/broker/main.go does. checker
// false builds the handlers with a nil KeyProof (fail-closed test).
func newKPBroker(t *testing.T, checker bool) *kpBroker {
	t.Helper()
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatalf("generate key: %v", err)
	}
	tknSvc := token.NewTknSvc(priv, pub, cfg.Cfg{DefaultTTL: 300, TrustDomain: "test.local", MaxSessionTTL: 3600})
	revSvc := revoke.NewRevSvc(nopRevStore{})
	tknSvc.SetRevoker(revSvc)
	st := store.NewSqlStore()
	auditLog := audit.NewAuditLog(nil)
	valMw := authz.NewValMw(tknSvc, auditLog, "")
	var kp handler.KeyProof
	var real *authz.KeyProofChecker
	if checker {
		real = authz.NewKeyProofChecker(st, auditLog, time.Now, kpPublicURL())
		kp = real
	}
	mux := http.NewServeMux()
	mux.Handle("POST /v1/token/renew", valMw.Wrap(handler.NewRenewHdl(tknSvc, st, auditLog, kp)))
	mux.Handle("POST /v1/token/release", valMw.Wrap(handler.NewReleaseHdl(revSvc, auditLog, kp)))
	mux.Handle("POST /v1/delegate", valMw.Wrap(handler.NewDelegHdl(deleg.NewDelegSvc(tknSvc, st, auditLog, priv), kp)))
	return &kpBroker{h: mux, tkn: tknSvc, st: st, auditLog: auditLog, kp: real}
}

type kpAgent struct {
	id   string
	pub  ed25519.PublicKey
	priv ed25519.PrivateKey
}

func (b *kpBroker) agent(t *testing.T, name string) kpAgent {
	t.Helper()
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatalf("generate agent key: %v", err)
	}
	id := "spiffe://test.local/agent/orch-1/task-1/" + name
	if err := b.st.SaveAgent(store.AgentRecord{AgentID: id, PublicKey: pub, Scope: []string{"read:data:*"}, RegisteredAt: time.Now(), LastSeen: time.Now()}); err != nil {
		t.Fatalf("save agent: %v", err)
	}
	return kpAgent{id: id, pub: pub, priv: priv}
}

// token issues what registration (bound) or an older broker (unbound) gives.
func (b *kpBroker) token(t *testing.T, req token.IssueReq) string {
	t.Helper()
	if req.Scope == nil {
		req.Scope = []string{"read:data:*"}
	}
	if req.TTL == 0 {
		req.TTL = 300
	}
	req.TaskId, req.OrchId = "task-1", "orch-1"
	resp, err := b.tkn.Issue(req)
	if err != nil {
		t.Fatalf("Issue: %v", err)
	}
	return resp.AccessToken
}

func bound(a kpAgent) *token.Cnf { return &token.Cnf{Jkt: token.Thumbprint(a.pub)} }

// call sends POST path with the Bearer token and, when signer is not nil, a
// proof made with signer's key for this route and token.
func (b *kpBroker) call(path, tok string, signer ed25519.PrivateKey, body string) *httptest.ResponseRecorder {
	r := httptest.NewRequest(http.MethodPost, path, strings.NewReader(body))
	r.Header.Set("Authorization", schemeFor(tok)+tok)
	if signer != nil {
		r.Header.Set(authz.ProofHeader, keyprooftest.New(signer, http.MethodPost, kpHost+path, tok, time.Now()))
	}
	rec := httptest.NewRecorder()
	b.h.ServeHTTP(rec, r)
	return rec
}

func kpDelegBody(to string) string {
	return `{"delegate_to":"` + to + `","scope":["read:data:*"],"ttl":60}`
}

func assertKeyProofRefused(t *testing.T, rec *httptest.ResponseRecorder) {
	t.Helper()
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401; body %s", rec.Code, rec.Body.String())
	}
	if got := rec.Header().Get("WWW-Authenticate"); got != `DPoP error="invalid_dpop_proof"` {
		t.Errorf("WWW-Authenticate = %q", got)
	}
	var p struct {
		Type      string `json:"type"`
		Detail    string `json:"detail"`
		ErrorCode string `json:"error_code"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &p); err != nil {
		t.Fatalf("body not JSON: %v", err)
	}
	if p.Type != "urn:agentwrit:error:unauthorized" || p.ErrorCode != "invalid_key_proof" || p.Detail != "proof of the agent's key is missing or invalid" {
		t.Errorf("problem = %+v", p)
	}
	if strings.Contains(rec.Body.String(), "access_token") {
		t.Errorf("refusal carries a token: %s", rec.Body.String())
	}
}

func (b *kpBroker) stillValid(t *testing.T, tok string) {
	t.Helper()
	if _, err := b.tkn.Verify(tok); err != nil {
		t.Errorf("presented token must keep working after a refusal, got %v", err)
	}
}

func (b *kpBroker) countEvents(eventType string) int {
	n := 0
	for _, e := range b.auditLog.Events() {
		if e.EventType == eventType {
			n++
		}
	}
	return n
}

func accessToken(t *testing.T, rec *httptest.ResponseRecorder) string {
	t.Helper()
	var out struct {
		AccessToken string `json:"access_token"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil || out.AccessToken == "" {
		t.Fatalf("no access_token: %v %s", err, rec.Body.String())
	}
	return out.AccessToken
}

func TestKeyProofRoute_Renew(t *testing.T) {
	const path = "/v1/token/renew"
	t.Run("valid proof renews and keeps cnf", func(t *testing.T) {
		b := newKPBroker(t, true)
		a := b.agent(t, "a")
		tok := b.token(t, token.IssueReq{Sub: a.id, StartSession: true, Cnf: bound(a)})
		rec := b.call(path, tok, a.priv, "")
		if rec.Code != http.StatusOK {
			t.Fatalf("status %d: %s", rec.Code, rec.Body.String())
		}
		c, err := b.tkn.Verify(accessToken(t, rec))
		if err != nil {
			t.Fatalf("verify renewed: %v", err)
		}
		if c.Cnf == nil || c.Cnf.Jkt != token.Thumbprint(a.pub) {
			t.Errorf("renewed cnf = %+v, want the same key", c.Cnf)
		}
	})
	for _, tc := range []struct {
		name  string
		thief bool
	}{{"no proof", false}, {"proof from another key", true}} {
		t.Run(tc.name+" is refused, token kept", func(t *testing.T) {
			b := newKPBroker(t, true)
			a := b.agent(t, "a")
			tok := b.token(t, token.IssueReq{Sub: a.id, StartSession: true, Cnf: bound(a)})
			var signer ed25519.PrivateKey
			if tc.thief {
				_, signer, _ = ed25519.GenerateKey(rand.Reader)
			}
			assertKeyProofRefused(t, b.call(path, tok, signer, ""))
			b.stillValid(t, tok)
			if n := b.countEvents(audit.EventTokenRenewed); n != 0 {
				t.Errorf("token_renewed entries = %d, want 0", n)
			}
			if n := b.countEvents(audit.EventKeyProofFailed); n != 1 {
				t.Errorf("key_proof_failed entries = %d, want 1", n)
			}
		})
	}
	t.Run("unbound agent token: token renewal failed", func(t *testing.T) {
		b := newKPBroker(t, true)
		a := b.agent(t, "a")
		tok := b.token(t, token.IssueReq{Sub: a.id, StartSession: true})
		rec := b.call(path, tok, a.priv, "")
		if rec.Code != http.StatusUnauthorized || rec.Header().Get("WWW-Authenticate") != "" || !strings.Contains(rec.Body.String(), `"detail":"token renewal failed"`) {
			t.Fatalf("status %d, WWW-Authenticate %q, body %s", rec.Code, rec.Header().Get("WWW-Authenticate"), rec.Body.String())
		}
		b.stillValid(t, tok)
		found := false
		for _, e := range b.auditLog.Events() {
			if e.EventType == audit.EventTokenRenewalFailed && e.Outcome == "denied" && strings.Contains(e.Detail, "token issued before key binding") {
				found = true
			}
		}
		if !found {
			t.Errorf("no token_renewal_failed entry naming the missing key binding: %+v", b.auditLog.Events())
		}
	})
	t.Run("operator token: 403 as before", func(t *testing.T) {
		b := newKPBroker(t, true)
		tok := b.token(t, token.IssueReq{Sub: "admin", Scope: []string{"admin:revoke:*"}})
		if rec := b.call(path, tok, nil, ""); rec.Code != http.StatusForbidden {
			t.Errorf("status %d, want 403: %s", rec.Code, rec.Body.String())
		}
	})
	t.Run("delegated token without proof: 403 as before", func(t *testing.T) {
		b := newKPBroker(t, true)
		a, bb := b.agent(t, "a"), b.agent(t, "b")
		tok := b.token(t, token.IssueReq{Sub: bb.id, Cnf: bound(bb), DelegChain: []token.DelegRecord{{Agent: a.id, Scope: []string{"read:data:*"}, DelegatedAt: time.Now()}}})
		rec := b.call(path, tok, nil, "")
		if rec.Code != http.StatusForbidden || !strings.Contains(rec.Body.String(), "delegated tokens cannot be renewed") {
			t.Errorf("status %d, body %s; want 403 delegated", rec.Code, rec.Body.String())
		}
	})
	t.Run("session end: with proof 403, without 401", func(t *testing.T) {
		b := newKPBroker(t, true)
		a := b.agent(t, "a")
		end := time.Now().Add(60 * time.Second).Unix()
		tok := b.token(t, token.IssueReq{Sub: a.id, Sid: "0123456789abcdef0123456789abcdef", SessionExp: end, TTL: 600, Cnf: bound(a)})
		assertKeyProofRefused(t, b.call(path, tok, nil, ""))
		rec := b.call(path, tok, a.priv, "")
		if rec.Code != http.StatusForbidden || !strings.Contains(rec.Body.String(), "session limit reached") {
			t.Errorf("status %d, body %s; want 403 session limit", rec.Code, rec.Body.String())
		}
		b.stillValid(t, tok)
	})
}

func TestKeyProofRoute_Release(t *testing.T) {
	const path = "/v1/token/release"
	t.Run("valid proof releases", func(t *testing.T) {
		b := newKPBroker(t, true)
		a := b.agent(t, "a")
		tok := b.token(t, token.IssueReq{Sub: a.id, StartSession: true, Cnf: bound(a)})
		if rec := b.call(path, tok, a.priv, ""); rec.Code != http.StatusNoContent {
			t.Fatalf("status %d: %s", rec.Code, rec.Body.String())
		}
		if _, err := b.tkn.Verify(tok); err == nil {
			t.Error("released token still verifies")
		}
	})
	t.Run("no proof refused, token kept", func(t *testing.T) {
		b := newKPBroker(t, true)
		a := b.agent(t, "a")
		tok := b.token(t, token.IssueReq{Sub: a.id, StartSession: true, Cnf: bound(a)})
		assertKeyProofRefused(t, b.call(path, tok, nil, ""))
		b.stillValid(t, tok)
		if n := b.countEvents(audit.EventTokenReleased); n != 0 {
			t.Errorf("token_released entries = %d, want 0", n)
		}
	})
	t.Run("giver's key on a delegated token refused", func(t *testing.T) {
		b := newKPBroker(t, true)
		a, bb := b.agent(t, "a"), b.agent(t, "b")
		tok := b.token(t, token.IssueReq{Sub: bb.id, Cnf: bound(bb), DelegChain: []token.DelegRecord{{Agent: a.id, Scope: []string{"read:data:*"}, DelegatedAt: time.Now()}}})
		assertKeyProofRefused(t, b.call(path, tok, a.priv, ""))
		b.stillValid(t, tok)
	})
	for _, tc := range []struct {
		name string
		req  func(b *kpBroker, a kpAgent) token.IssueReq
	}{
		{"unbound agent token released without proof", func(_ *kpBroker, a kpAgent) token.IssueReq { return token.IssueReq{Sub: a.id, StartSession: true} }},
		{"app token released without proof", func(_ *kpBroker, _ kpAgent) token.IssueReq {
			return token.IssueReq{Sub: "app:app-1", Scope: []string{"app:launch-tokens:*"}}
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			b := newKPBroker(t, true)
			a := b.agent(t, "a")
			tok := b.token(t, tc.req(b, a))
			if rec := b.call(path, tok, nil, ""); rec.Code != http.StatusNoContent {
				t.Errorf("status %d, want 204: %s", rec.Code, rec.Body.String())
			}
		})
	}
}

func TestKeyProofRoute_Delegate(t *testing.T) {
	const path = "/v1/delegate"
	t.Run("valid proof delegates, new token names the receiver's key", func(t *testing.T) {
		b := newKPBroker(t, true)
		a, bb := b.agent(t, "a"), b.agent(t, "b")
		tok := b.token(t, token.IssueReq{Sub: a.id, StartSession: true, Cnf: bound(a)})
		rec := b.call(path, tok, a.priv, kpDelegBody(bb.id))
		if rec.Code != http.StatusOK {
			t.Fatalf("status %d: %s", rec.Code, rec.Body.String())
		}
		c, err := b.tkn.Verify(accessToken(t, rec))
		if err != nil {
			t.Fatalf("verify delegated: %v", err)
		}
		if c.Cnf == nil || c.Cnf.Jkt != token.Thumbprint(bb.pub) {
			t.Errorf("delegated cnf = %+v, want B's key", c.Cnf)
		}
	})
	for _, tc := range []struct {
		name  string
		thief bool
		body  string
	}{
		{name: "no proof", body: ""},
		{name: "thief's key", thief: true},
		{name: "bad body and no proof: 401 before the body is read", body: "not json"},
	} {
		t.Run(tc.name+" refused", func(t *testing.T) {
			b := newKPBroker(t, true)
			a, bb := b.agent(t, "a"), b.agent(t, "b")
			tok := b.token(t, token.IssueReq{Sub: a.id, StartSession: true, Cnf: bound(a)})
			body := tc.body
			if body == "" {
				body = kpDelegBody(bb.id)
			}
			var signer ed25519.PrivateKey
			if tc.thief {
				_, signer, _ = ed25519.GenerateKey(rand.Reader)
			}
			assertKeyProofRefused(t, b.call(path, tok, signer, body))
			b.stillValid(t, tok)
			if n := b.countEvents(audit.EventDelegationCreated); n != 0 {
				t.Errorf("delegation_created entries = %d, want 0", n)
			}
		})
	}
	t.Run("unbound agent token delegates without proof", func(t *testing.T) {
		b := newKPBroker(t, true)
		a, bb := b.agent(t, "a"), b.agent(t, "b")
		tok := b.token(t, token.IssueReq{Sub: a.id, StartSession: true})
		if rec := b.call(path, tok, nil, kpDelegBody(bb.id)); rec.Code != http.StatusOK {
			t.Errorf("status %d, want 200: %s", rec.Code, rec.Body.String())
		}
	})
	t.Run("app token: 403 as before", func(t *testing.T) {
		b := newKPBroker(t, true)
		bb := b.agent(t, "b")
		tok := b.token(t, token.IssueReq{Sub: "app:app-1", Scope: []string{"read:data:*"}})
		if rec := b.call(path, tok, nil, kpDelegBody(bb.id)); rec.Code != http.StatusForbidden {
			t.Errorf("status %d, want 403: %s", rec.Code, rec.Body.String())
		}
	})
}

// Review N1: through the mux, one checker serves all three routes, so a proof
// works once and only on the route it was made for.
func TestKeyProofRoute_ProofWorksOnce(t *testing.T) {
	send := func(b *kpBroker, path, tok, proof, body string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(http.MethodPost, path, strings.NewReader(body))
		r.Header.Set("Authorization", schemeFor(tok)+tok)
		r.Header.Set(authz.ProofHeader, proof)
		rec := httptest.NewRecorder()
		b.h.ServeHTTP(rec, r)
		return rec
	}
	t.Run("same proof twice on delegate: second refused", func(t *testing.T) {
		b := newKPBroker(t, true)
		a, bb := b.agent(t, "a"), b.agent(t, "b")
		tok := b.token(t, token.IssueReq{Sub: a.id, StartSession: true, Cnf: bound(a)})
		proof := keyprooftest.New(a.priv, http.MethodPost, kpHost+"/v1/delegate", tok, time.Now())
		if rec := send(b, "/v1/delegate", tok, proof, kpDelegBody(bb.id)); rec.Code != http.StatusOK {
			t.Fatalf("first use: status %d: %s", rec.Code, rec.Body.String())
		}
		assertKeyProofRefused(t, send(b, "/v1/delegate", tok, proof, kpDelegBody(bb.id)))
		if n := b.countEvents(audit.EventDelegationCreated); n != 1 {
			t.Errorf("delegation_created entries = %d, want 1", n)
		}
		if n := b.countEvents(audit.EventKeyProofFailed); n != 1 {
			t.Errorf("key_proof_failed entries = %d, want 1", n)
		}
	})
	t.Run("renew proof sent to release: refused, token kept", func(t *testing.T) {
		b := newKPBroker(t, true)
		a := b.agent(t, "a")
		tok := b.token(t, token.IssueReq{Sub: a.id, StartSession: true, Cnf: bound(a)})
		proof := keyprooftest.New(a.priv, http.MethodPost, kpHost+"/v1/token/renew", tok, time.Now())
		assertKeyProofRefused(t, send(b, "/v1/token/release", tok, proof, ""))
		b.stillValid(t, tok)
	})
}

// O5: a handler built without a checker refuses every bound token rather
// than accepting it unchecked, even with a valid proof.
func TestKeyProofRoute_NilCheckerFailsClosed(t *testing.T) {
	for _, path := range []string{"/v1/token/renew", "/v1/token/release", "/v1/delegate"} {
		t.Run(path, func(t *testing.T) {
			b := newKPBroker(t, false)
			a, bb := b.agent(t, "a"), b.agent(t, "b")
			tok := b.token(t, token.IssueReq{Sub: a.id, StartSession: true, Cnf: bound(a)})
			assertKeyProofRefused(t, b.call(path, tok, a.priv, kpDelegBody(bb.id)))
			b.stillValid(t, tok)
		})
	}
}
