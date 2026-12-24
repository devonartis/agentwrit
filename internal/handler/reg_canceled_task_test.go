// SPDX-License-Identifier: LicenseRef-PolyForm-Internal-Use-1.0.0

package handler_test

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/devonartis/agentwrit/internal/token"
)

// everythingCanceled refuses every token, so also the one a registration would make.
type everythingCanceled struct{ token.Revoker }

func (everythingCanceled) IsRevoked(*token.TknClaims) bool { return true }

// The answer an agent gets on a canceled task, in the form POST /v1/delegate uses.
func TestRegister_CanceledTaskAnswer(t *testing.T) {
	b := newTestBroker(t)
	lt, nonce := createLaunchToken(t, b), getNonce(t, b)
	b.tknSvc.SetRevoker(everythingCanceled{})
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	signed, err := hex.DecodeString(nonce)
	if err != nil {
		t.Fatal(err)
	}
	rr := b.do(httptest.NewRequest("POST", "/v1/register", jsonBody(t, map[string]any{
		"launch_token": lt, "nonce": nonce, "requested_scope": []string{"read:data:*"},
		"public_key": base64.StdEncoding.EncodeToString(pub),
		"signature":  base64.StdEncoding.EncodeToString(ed25519.Sign(priv, signed)),
	})))
	var got map[string]any
	if err := json.Unmarshal(rr.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	const want = "the launch token's task or the app that created it has been revoked"
	if rr.Code != http.StatusForbidden || got["error_code"] != "forbidden" || got["detail"] != want {
		t.Errorf("status %d, code %v, detail %v; want 403 forbidden %q", rr.Code, got["error_code"], got["detail"], want)
	}
	if _, given := got["access_token"]; given {
		t.Error("a token came with the refusal")
	}
}
