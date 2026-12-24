// SPDX-License-Identifier: LicenseRef-PolyForm-Internal-Use-1.0.0

package handler_test

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/devonartis/agentwrit/internal/audit"
	"github.com/devonartis/agentwrit/internal/authz"
	"github.com/devonartis/agentwrit/internal/cfg"
	"github.com/devonartis/agentwrit/internal/deleg"
	"github.com/devonartis/agentwrit/internal/handler"
	"github.com/devonartis/agentwrit/internal/store"
	"github.com/devonartis/agentwrit/internal/token"
)

// countingRevoker counts cancel calls so the test can prove a refused
// renewal leaves the presented token alone (P0-4, D2).
type countingRevoker struct{ calls int }

func (c *countingRevoker) RevokeByJTI(_ string) error        { c.calls++; return nil }
func (c *countingRevoker) IsRevoked(_ *token.TknClaims) bool { return false }

func (c *countingRevoker) CanceledTasks(_ *token.TknClaims) []string { return nil }

// TestRenew_OnlyAgents pins P0-4: POST /v1/token/renew renews agent tokens
// (including delegated ones) and refuses every other owner with 403, without
// revoking the presented token, and records the refusal in the audit log.
func TestRenew_OnlyAgents(t *testing.T) {
	const agentSub = "spiffe://test.local/agent/orch-1/task-1/abc"

	cases := []struct {
		name       string
		sub        string
		chain      []token.DelegRecord
		noClaims   bool
		wantStatus int
		wantDetail string // for 403; empty means "only agent tokens can be renewed"
	}{
		{name: "operator token", sub: "admin", wantStatus: http.StatusForbidden},
		{name: "app token", sub: "app:app-123", wantStatus: http.StatusForbidden},
		{name: "agent-like but not a full agent id", sub: "spiffe://test.local/agent/x", wantStatus: http.StatusForbidden},
		{name: "no claims in context", sub: agentSub, noClaims: true, wantStatus: http.StatusForbidden},
		{name: "agent token", sub: agentSub, wantStatus: http.StatusOK},
		// P0-7 D3: a delegated token is no longer renewed (was 200 under P0-4).
		{name: "delegated agent token", sub: agentSub, chain: []token.DelegRecord{{
			Agent: "spiffe://test.local/agent/orch-1/task-1/parent", Scope: []string{"read:data:*"}, DelegatedAt: time.Now(),
		}}, wantStatus: http.StatusForbidden, wantDetail: "delegated tokens cannot be renewed"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			pub, priv, err := ed25519.GenerateKey(rand.Reader)
			if err != nil {
				t.Fatalf("generate key: %v", err)
			}
			c := cfg.Cfg{DefaultTTL: 300, TrustDomain: "test.local", MaxSessionTTL: 3600}
			tknSvc := token.NewTknSvc(priv, pub, c)
			rev := &countingRevoker{}
			tknSvc.SetRevoker(rev)
			auditLog := audit.NewAuditLog(nil)
			hdl := handler.NewRenewHdl(tknSvc, nil, auditLog, fixtureKeyProof())

			// StartSession: only a token with a session can be renewed
			// (P0-3); here it isolates the owner check under test. Cnf and
			// the proof likewise (P0-2).
			issued, err := tknSvc.Issue(token.IssueReq{
				Sub: tc.sub, Scope: []string{"read:data:*"}, TaskId: "task-1", OrchId: "orch-1", TTL: 300, DelegChain: tc.chain, StartSession: true, Cnf: fixtureCnf(),
			})
			if err != nil {
				t.Fatalf("Issue: %v", err)
			}

			req := httptest.NewRequest("POST", "/v1/token/renew", nil)
			req.Header.Set("Authorization", schemeFor(issued.AccessToken)+issued.AccessToken)
			withProof(req, fixtureAgentPriv, issued.AccessToken)
			if !tc.noClaims {
				req = req.WithContext(authz.ContextWithClaims(context.Background(), issued.Claims))
			}
			w := httptest.NewRecorder()
			hdl.ServeHTTP(w, req)

			if w.Code != tc.wantStatus {
				t.Fatalf("status = %d, want %d; body %s", w.Code, tc.wantStatus, w.Body.String())
			}

			if tc.wantStatus == http.StatusOK {
				var out struct {
					AccessToken string `json:"access_token"`
				}
				if err := json.Unmarshal(w.Body.Bytes(), &out); err != nil || out.AccessToken == "" {
					t.Fatalf("agent renewal returned no new token: %v %s", err, w.Body.String())
				}
				return
			}

			var p struct {
				Type   string `json:"type"`
				Detail string `json:"detail"`
			}
			if err := json.Unmarshal(w.Body.Bytes(), &p); err != nil {
				t.Fatalf("body is not JSON: %v", err)
			}
			wantDetail := tc.wantDetail
			if wantDetail == "" {
				wantDetail = "only agent tokens can be renewed"
			}
			if !strings.HasSuffix(p.Type, "forbidden") || p.Detail != wantDetail {
				t.Errorf("type %q detail %q, want forbidden and the agreed wording", p.Type, p.Detail)
			}
			if strings.Contains(w.Body.String(), "access_token") {
				t.Errorf("refused renewal carries a token: %s", w.Body.String())
			}
			if rev.calls != 0 {
				t.Errorf("refused renewal revoked the presented token (%d revoke calls)", rev.calls)
			}
			if _, err := tknSvc.Verify(issued.AccessToken); err != nil {
				t.Errorf("presented token must stay valid after a refusal, got %v", err)
			}

			if tc.noClaims {
				return
			}
			var found int
			for _, e := range auditLog.Events() {
				if strings.Contains(e.Detail, issued.AccessToken) {
					t.Errorf("audit entry %s holds the token text", e.EventType)
				}
				if e.EventType == audit.EventTokenRenewed {
					t.Errorf("a token_renewed entry was written for a refused renewal")
				}
				if e.EventType == audit.EventTokenRenewalFailed && e.Outcome == "denied" && e.AgentID == tc.sub {
					found++
				}
			}
			if found != 1 {
				t.Errorf("want one token_renewal_failed/denied entry for %s, got %d; events %+v", tc.sub, found, auditLog.Events())
			}
		})
	}
}

// TestRenew_ReservedScopeRefused pins P0-6 review fix F1: an agent token that
// holds an operator or app permission (one issued before P0-6) is not renewed,
// so such a permission cannot outlive the token it was issued in. The token is
// not revoked and the refusal is audited.
func TestRenew_ReservedScopeRefused(t *testing.T) {
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatalf("generate key: %v", err)
	}
	tknSvc := token.NewTknSvc(priv, pub, cfg.Cfg{DefaultTTL: 300, TrustDomain: "test.local"})
	rev := &countingRevoker{}
	tknSvc.SetRevoker(rev)
	auditLog := audit.NewAuditLog(nil)
	hdl := handler.NewRenewHdl(tknSvc, nil, auditLog, fixtureKeyProof())

	const sub = "spiffe://test.local/agent/orch-1/task-1/old"
	issued, err := tknSvc.Issue(token.IssueReq{
		Sub: sub, Scope: []string{"read:data:*", "admin:revoke:*"}, TaskId: "task-1", OrchId: "orch-1", TTL: 300,
	})
	if err != nil {
		t.Fatalf("Issue: %v", err)
	}
	req := httptest.NewRequest("POST", "/v1/token/renew", nil)
	req.Header.Set("Authorization", schemeFor(issued.AccessToken)+issued.AccessToken)
	req = req.WithContext(authz.ContextWithClaims(context.Background(), issued.Claims))
	w := httptest.NewRecorder()
	hdl.ServeHTTP(w, req)

	if w.Code != http.StatusForbidden {
		t.Fatalf("status = %d, want 403; body %s", w.Code, w.Body.String())
	}
	var p struct {
		Type   string `json:"type"`
		Detail string `json:"detail"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &p); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if !strings.HasSuffix(p.Type, "forbidden") || p.Detail != "admin and app permissions cannot be renewed" {
		t.Errorf("type %q detail %q, want forbidden and the agreed wording", p.Type, p.Detail)
	}
	if rev.calls != 0 {
		t.Errorf("refused renewal revoked the token (%d revoke calls)", rev.calls)
	}
	found := 0
	for _, e := range auditLog.Events() {
		if e.EventType == audit.EventTokenRenewalFailed && e.Outcome == "denied" && e.AgentID == sub {
			found++
		}
	}
	if found != 1 {
		t.Errorf("want one token_renewal_failed/denied entry, got %d", found)
	}
}

// TestRenew_AgentRenewsThenDelegatesAgain pins P0-7 AC-08 at unit level: an
// agent's own (undelegated) token still renews, and delegating from the
// renewed token gives a new token that ends no later than it.
func TestRenew_AgentRenewsThenDelegatesAgain(t *testing.T) {
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatalf("generate key: %v", err)
	}
	tknSvc := token.NewTknSvc(priv, pub, cfg.Cfg{DefaultTTL: 300, TrustDomain: "test.local", MaxSessionTTL: 3600})
	tknSvc.SetRevoker(&countingRevoker{})
	hdl := handler.NewRenewHdl(tknSvc, nil, audit.NewAuditLog(nil), fixtureKeyProof())

	const a = "spiffe://test.local/agent/orch-1/task-1/a"
	issued, err := tknSvc.Issue(token.IssueReq{Sub: a, Scope: []string{"read:data:*"}, TaskId: "task-1", OrchId: "orch-1", TTL: 300, StartSession: true, Cnf: fixtureCnf()})
	if err != nil {
		t.Fatalf("Issue: %v", err)
	}
	req := httptest.NewRequest("POST", "/v1/token/renew", nil)
	req.Header.Set("Authorization", schemeFor(issued.AccessToken)+issued.AccessToken)
	withProof(req, fixtureAgentPriv, issued.AccessToken)
	req = req.WithContext(authz.ContextWithClaims(context.Background(), issued.Claims))
	w := httptest.NewRecorder()
	hdl.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("own token renewal: status %d, body %s", w.Code, w.Body.String())
	}
	var out struct {
		AccessToken string `json:"access_token"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &out); err != nil || out.AccessToken == "" {
		t.Fatalf("no renewed token: %v %s", err, w.Body.String())
	}
	renewed, err := tknSvc.Verify(out.AccessToken)
	if err != nil {
		t.Fatalf("verify renewed: %v", err)
	}
	// Delegating again from the renewed token, through the real delegation
	// code: the new token's end is capped by the renewed source.
	const b = "spiffe://test.local/agent/orch-1/task-1/b"
	st := store.NewSqlStore()
	// A real 32-byte key: the delegated token is bound to it (P0-2).
	bPub, _, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatalf("generate key: %v", err)
	}
	if err := st.SaveAgent(store.AgentRecord{AgentID: b, PublicKey: bPub, Scope: []string{"read:data:*"}, RegisteredAt: time.Now(), LastSeen: time.Now()}); err != nil {
		t.Fatalf("save agent: %v", err)
	}
	// The giver is registered too: delegation checks both agents' app.
	if err := st.SaveAgent(store.AgentRecord{AgentID: a}); err != nil {
		t.Fatalf("save agent: %v", err)
	}
	delegSvc := deleg.NewDelegSvc(tknSvc, st, audit.NewAuditLog(nil), priv)
	again, err := delegSvc.Delegate(renewed, deleg.DelegReq{DelegateTo: b, Scope: []string{"read:data:*"}, TTL: 86400})
	if err != nil {
		t.Fatalf("delegate again: %v", err)
	}
	againClaims, err := tknSvc.Verify(again.AccessToken)
	if err != nil {
		t.Fatalf("verify delegated: %v", err)
	}
	if againClaims.Exp > renewed.Exp {
		t.Errorf("new delegated token ends %d, after the renewed source %d", againClaims.Exp, renewed.Exp)
	}
}

// lateRevoker finds the token canceled only when the renewal gets its turn.
type lateRevoker struct{}

func (lateRevoker) RevokeByJTI(_ string) error        { return token.ErrTokenRevoked }
func (lateRevoker) IsRevoked(_ *token.TknClaims) bool { return false }
func (lateRevoker) CanceledTasks(_ *token.TknClaims) []string {
	return []string{"task-2"}
}

// earlyRevoker finds it when Renew checks the token again.
type earlyRevoker struct{ lateRevoker }

func (earlyRevoker) IsRevoked(_ *token.TknClaims) bool { return true }

// Copies of one renewal can pass the token check together, and only one wins.
// The others get exactly what a canceled token gets from the check itself:
// same status, same body, same single audit entry.
func TestRenew_LosingCopyIsAnsweredLikeACanceledToken(t *testing.T) {
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	tknSvc := token.NewTknSvc(priv, pub, cfg.Cfg{DefaultTTL: 300, TrustDomain: "test.local", MaxSessionTTL: 3600})
	issued, err := tknSvc.Issue(token.IssueReq{
		Sub: "spiffe://test.local/agent/orch-1/task-1/abc", Scope: []string{"read:data:*"},
		TaskId: "task-1", OrchId: "orch-1", TTL: 300, StartSession: true, Cnf: fixtureCnf(),
	})
	if err != nil {
		t.Fatal(err)
	}
	send := func(rev token.Revoker, checkFirst bool) (*httptest.ResponseRecorder, []audit.AuditEvent) {
		tknSvc.SetRevoker(rev)
		log := audit.NewAuditLog(nil)
		var hdl http.Handler = handler.NewRenewHdl(tknSvc, nil, log, fixtureKeyProof())
		req := httptest.NewRequest("POST", "/v1/token/renew", nil)
		req.Header.Set("Authorization", schemeFor(issued.AccessToken)+issued.AccessToken)
		withProof(req, fixtureAgentPriv, issued.AccessToken)
		if checkFirst {
			hdl = authz.NewValMw(tknSvc, log, "").Wrap(hdl)
		} else {
			req = req.WithContext(authz.ContextWithClaims(context.Background(), issued.Claims))
		}
		w := httptest.NewRecorder()
		hdl.ServeHTTP(w, req)
		return w, log.Events()
	}
	want, wantEvents := send(earlyRevoker{}, true)
	if want.Code != http.StatusUnauthorized || len(wantEvents) != 1 {
		t.Fatalf("canceled token: %d with %d audit entries, want 401 and 1", want.Code, len(wantEvents))
	}
	if d := wantEvents[0].Detail; d != "revoked token used | path=/v1/token/renew | jti="+issued.Claims.Jti+" | canceled_tasks=[task-2]" {
		t.Errorf("detail = %q, want the token and the canceled task named", d)
	}
	for name, rev := range map[string]token.Revoker{"lost at the second check": earlyRevoker{}, "lost at the save": lateRevoker{}} {
		t.Run(name, func(t *testing.T) {
			got, events := send(rev, false)
			if got.Code != want.Code || got.Body.String() != want.Body.String() {
				t.Errorf("answer = %d %s, want %d %s", got.Code, got.Body.String(), want.Code, want.Body.String())
			}
			if len(events) != 1 {
				t.Fatalf("%d audit entries, want 1: %+v", len(events), events)
			}
			g, w := events[0], wantEvents[0]
			if g.EventType != w.EventType || g.AgentID != w.AgentID || g.TaskID != w.TaskID || g.OrchID != w.OrchID ||
				g.Detail != w.Detail || g.Outcome != w.Outcome || g.Resource != w.Resource {
				t.Errorf("audit entry = %+v, want %+v", g, w)
			}
		})
	}
}
