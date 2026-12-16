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

// TestDelegHdl_OnlyAgents pins the P0-6 contract at POST /v1/delegate: an
// operator or app token gets 403 forbidden, "only agents can delegate", and
// no token (AC-02).
func TestDelegHdl_OnlyAgents(t *testing.T) {
	const delegate = "spiffe://test.local/agent/o/t/delegate"

	cases := []struct {
		name  string
		sub   string
		scope []string
	}{
		{"operator token", "admin", []string{"admin:audit:*"}},
		{"app token", "app:app-1", []string{"app:agents:*"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			pub, priv, err := ed25519.GenerateKey(rand.Reader)
			if err != nil {
				t.Fatalf("generate key: %v", err)
			}
			tknSvc := token.NewTknSvc(priv, pub, cfg.Cfg{DefaultTTL: 300, TrustDomain: "test.local"})
			st := store.NewSqlStore()
			if err := st.SaveAgent(store.AgentRecord{AgentID: delegate, PublicKey: []byte("k"), Scope: []string{"read:data:*"}, RegisteredAt: time.Now(), LastSeen: time.Now()}); err != nil {
				t.Fatalf("save agent: %v", err)
			}
			hdl := handler.NewDelegHdl(deleg.NewDelegSvc(tknSvc, st, audit.NewAuditLog(nil), priv), fixtureKeyProof())

			body, _ := json.Marshal(deleg.DelegReq{DelegateTo: delegate, Scope: tc.scope, TTL: 60})
			req := httptest.NewRequest("POST", "/v1/delegate", strings.NewReader(string(body)))
			req = req.WithContext(authz.ContextWithClaims(context.Background(),
				&token.TknClaims{Sub: tc.sub, Scope: tc.scope}))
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
			if !strings.HasSuffix(p.Type, "forbidden") || p.Detail != "only agents can delegate" {
				t.Errorf("type %q detail %q, want forbidden and the agreed wording", p.Type, p.Detail)
			}
			if strings.Contains(w.Body.String(), "access_token") {
				t.Errorf("refused delegation carries a token: %s", w.Body.String())
			}
		})
	}
}

// TestDelegHdl_NotToItself pins the P0-7 contract at POST /v1/delegate: an
// agent delegating to itself gets 403 forbidden with the agreed text, no token.
func TestDelegHdl_NotToItself(t *testing.T) {
	const self = "spiffe://test.local/agent/o/t/self"
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatalf("generate key: %v", err)
	}
	tknSvc := token.NewTknSvc(priv, pub, cfg.Cfg{DefaultTTL: 300, TrustDomain: "test.local"})
	st := store.NewSqlStore()
	if err := st.SaveAgent(store.AgentRecord{AgentID: self, PublicKey: []byte("k"), Scope: []string{"read:data:*"}, RegisteredAt: time.Now(), LastSeen: time.Now()}); err != nil {
		t.Fatalf("save agent: %v", err)
	}
	hdl := handler.NewDelegHdl(deleg.NewDelegSvc(tknSvc, st, audit.NewAuditLog(nil), priv), fixtureKeyProof())

	body, _ := json.Marshal(deleg.DelegReq{DelegateTo: self, Scope: []string{"read:data:*"}, TTL: 30})
	req := httptest.NewRequest("POST", "/v1/delegate", strings.NewReader(string(body)))
	req = req.WithContext(authz.ContextWithClaims(context.Background(),
		&token.TknClaims{Sub: self, Scope: []string{"read:data:*"}, Exp: time.Now().Add(5 * time.Minute).Unix()}))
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
	if !strings.HasSuffix(p.Type, "forbidden") || p.Detail != "an agent cannot delegate to itself or back along its chain" {
		t.Errorf("type %q detail %q, want forbidden and the agreed wording", p.Type, p.Detail)
	}
	if strings.Contains(w.Body.String(), "access_token") {
		t.Errorf("refusal carries a token: %s", w.Body.String())
	}
}
