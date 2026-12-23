// SPDX-License-Identifier: LicenseRef-PolyForm-Internal-Use-1.0.0

package handler_test

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// The status and error codes apps and agents act on.
func TestLaunchTokenNames_HTTPAnswers(t *testing.T) {
	b := newTestBroker(t)
	check := func(path string, body map[string]any, auth string, wantStatus int, wantCode string) {
		t.Helper()
		req := httptest.NewRequest(http.MethodPost, path, jsonBody(t, body))
		if auth != "" {
			req.Header.Set("Authorization", "Bearer "+auth)
		}
		rr := b.do(req)
		if rr.Code != wantStatus || !strings.Contains(rr.Body.String(), wantCode) {
			t.Fatalf("%s: %d %s, want %d %s", path, rr.Code, rr.Body.String(), wantStatus, wantCode)
		}
	}
	check("/v1/app/launch-tokens", map[string]any{"agent_name": "a", "allowed_scope": []string{"read:data:*"}},
		testAppToken(t, b), http.StatusBadRequest, `"invalid_request"`)

	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	lt, nonce := createLaunchToken(t, b), getNonce(t, b)
	raw, err := hex.DecodeString(nonce)
	if err != nil {
		t.Fatal(err)
	}
	check("/v1/register", map[string]any{
		"launch_token": lt, "nonce": nonce, "public_key": base64.StdEncoding.EncodeToString(pub),
		"signature": base64.StdEncoding.EncodeToString(ed25519.Sign(priv, raw)),
		"task_id":   "someone-elses", "requested_scope": []string{"read:data:*"},
	}, "", http.StatusForbidden, `"name_mismatch"`)
}
