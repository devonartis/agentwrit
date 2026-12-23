// SPDX-License-Identifier: LicenseRef-PolyForm-Internal-Use-1.0.0

package main

import (
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

func TestTokenRelease(t *testing.T) {
	const nothing = "Token is not active (already released, revoked or expired) — nothing to release."
	problem := func(code, detail string) string {
		return `{"status":401,"error_code":"` + code + `","detail":"` + detail + `"}`
	}
	tests := []struct {
		name    string
		status  int
		body    string
		wantOut string
		wantErr string
	}{
		{"released", 204, "", "Token released successfully.", ""},
		{"not active", 401, problem("unauthorized", "token verification failed"), nothing, ""},
		{"wrong audience", 401, problem("unauthorized", "token audience mismatch"), "", "token audience mismatch"},
		{"no key proof", 401, problem("invalid_key_proof", "proof of the agent's key is missing or invalid"), "", "invalid_key_proof"},
		{"another code, same words", 401, problem("other", "token verification failed"), "", "HTTP 401"},
		{"not the broker's JSON", 401, "token verification failed", "", "HTTP 401"},
		{"forbidden", 403, `{"detail":"token has been revoked"}`, "", "HTTP 403"},
		{"server error", 500, "boom", "", "HTTP 500"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(tt.status)
				_, _ = w.Write([]byte(tt.body))
			}))
			defer srv.Close()
			t.Setenv("AACTL_BROKER_URL", srv.URL)
			releaseToken = "tok"
			t.Cleanup(func() { releaseToken = "" })

			r, w, err := os.Pipe()
			if err != nil {
				t.Fatalf("pipe: %v", err)
			}
			stdout := os.Stdout
			os.Stdout = w
			runErr := tokenReleaseCmd.RunE(tokenReleaseCmd, nil)
			os.Stdout = stdout
			_ = w.Close()
			out, _ := io.ReadAll(r)

			if tt.wantErr == "" {
				if runErr != nil || strings.TrimSpace(string(out)) != tt.wantOut {
					t.Errorf("err = %v, output = %q, want %q", runErr, out, tt.wantOut)
				}
				return
			}
			if runErr == nil || !strings.Contains(runErr.Error(), tt.wantErr) || strings.Contains(string(out), "not active") {
				t.Errorf("err = %v, output = %q, want an error with %q", runErr, out, tt.wantErr)
			}
		})
	}
}
