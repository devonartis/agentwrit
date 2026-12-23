// SPDX-License-Identifier: LicenseRef-PolyForm-Internal-Use-1.0.0

package handler_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/devonartis/agentwrit/internal/authz/keyprooftest"
	"github.com/devonartis/agentwrit/internal/handler"
	"github.com/devonartis/agentwrit/internal/token"
)

// P2-1: a service asking validate about a key-bound token must pass on the
// agent's proof; the token alone is answered "not valid".
func TestValidateKeyProof(t *testing.T) {
	b := newKPBroker(t, true)
	a := b.agent(t, "svc")
	tok := b.token(t, token.IssueReq{Sub: a.id, Cnf: bound(a)})
	app := b.token(t, token.IssueReq{Sub: "app:billing"})
	other := b.agent(t, "other")
	const svc = "https://api.example/orders"
	ask := func(h http.Handler, body map[string]string) map[string]any {
		raw, _ := json.Marshal(body)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/v1/token/validate", strings.NewReader(string(raw))))
		var out map[string]any
		if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
			t.Fatalf("decode %q: %v", rec.Body.String(), err)
		}
		return out
	}
	val := handler.NewValHdl(b.tkn, nil, b.kp)
	good := keyprooftest.New(a.priv, "POST", svc, tok, time.Now())

	if out := ask(val, map[string]string{"token": tok, "proof": good, "method": "POST", "url": svc}); out["valid"] != true {
		t.Fatalf("good proof: %v", out)
	}
	refused := []map[string]string{
		{"token": tok},
		{"token": tok, "proof": good, "method": "POST", "url": svc}, // used once already
		{"token": tok, "proof": keyprooftest.New(other.priv, "POST", svc, tok, time.Now()), "method": "POST", "url": svc},
		{"token": tok, "proof": keyprooftest.New(a.priv, "POST", svc, tok, time.Now()), "method": "POST", "url": "https://other.example/orders"},
	}
	for i, body := range refused {
		out := ask(val, body)
		if out["valid"] != false || out["error_code"] != "invalid_key_proof" || out["claims"] != nil {
			t.Fatalf("case %d: %v", i, out)
		}
	}
	if out := ask(val, map[string]string{"token": app}); out["valid"] != true {
		t.Fatalf("app token: %v", out)
	}
	// A handler built without a checker refuses bound tokens.
	if out := ask(handler.NewValHdl(b.tkn, nil, nil), map[string]string{"token": tok}); out["valid"] != false {
		t.Fatalf("no checker: %v", out)
	}
}
