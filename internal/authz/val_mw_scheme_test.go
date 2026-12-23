// SPDX-License-Identifier: LicenseRef-PolyForm-Internal-Use-1.0.0

package authz

import (
	"net/http/httptest"
	"testing"

	"github.com/devonartis/agentwrit/internal/token"
)

// P2-1: a key-bound token travels as "Authorization: DPoP", any other token
// as "Bearer" (RFC 9449 section 7.1).
func TestValMwScheme(t *testing.T) {
	bound := &token.TknClaims{Sub: "a", Cnf: &token.Cnf{Jkt: "j"}}
	unbound := &token.TknClaims{Sub: "admin"}
	cases := []struct {
		name   string
		claims *token.TknClaims
		header string
		want   int
	}{
		{"bound as DPoP", bound, "DPoP tok", 200},
		{"bound as Bearer", bound, "Bearer tok", 401},
		{"unbound as Bearer", unbound, "Bearer tok", 200},
		{"unbound as DPoP", unbound, "DPoP tok", 401},
		{"other scheme", unbound, "Basic tok", 401},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			h := NewValMw(&mockVerifier{claims: tc.claims}, nil, "").Wrap(okHandler)
			req := httptest.NewRequest("POST", "/x", nil)
			req.Header.Set("Authorization", tc.header)
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)
			if rec.Code != tc.want {
				t.Fatalf("status = %d, want %d", rec.Code, tc.want)
			}
			if got := TokenFromRequest(req); tc.want == 200 && got != "tok" {
				t.Fatalf("TokenFromRequest = %q", got)
			}
		})
	}
}
