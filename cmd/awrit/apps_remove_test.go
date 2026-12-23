// SPDX-License-Identifier: LicenseRef-PolyForm-Internal-Use-1.0.0

package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// ADR 030: removing an app stops its agents, except those whose tokens were
// issued before tokens named their app. The operator must hear about the
// exception, on stderr only, so scripts reading stdout or --json see no change.
func TestAppRemove_NamesTheException(t *testing.T) {
	tests := []struct {
		name   string
		json   bool
		status int
		want   bool
	}{
		{name: "table", status: 200, want: true},
		{name: "json", json: true, status: 200},
		{name: "refused", status: 503},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path == "/v1/admin/auth" {
					_, _ = w.Write([]byte(`{"access_token":"t"}`))
					return
				}
				w.WriteHeader(tc.status)
				_, _ = w.Write([]byte(`{"app_id":"app-x","status":"inactive","deregistered_at":"2026-12-23T00:00:00Z"}`))
			}))
			defer srv.Close()
			t.Setenv("AACTL_BROKER_URL", srv.URL)
			t.Setenv("AACTL_ADMIN_SECRET", "s")
			appRemoveID, jsonOutput = "app-x", tc.json
			t.Cleanup(func() { appRemoveID, jsonOutput = "", false })

			stdout, stderr, err := captured(t, func() error { return appRemoveCmd.RunE(appRemoveCmd, nil) })
			if (err != nil) != (tc.status >= 400) {
				t.Fatalf("err = %v", err)
			}
			for _, phrase := range []string{"its agents are stopped", "registered before the upgrade", "until their session ends", "awrit revoke --level agent"} {
				if strings.Contains(stderr, phrase) != tc.want {
					t.Errorf("stderr %q: has %q = %v, want %v", stderr, phrase, !tc.want, tc.want)
				}
				if strings.Contains(stdout, phrase) {
					t.Errorf("note on stdout: %q", stdout)
				}
			}
			if tc.json && (!json.Valid([]byte(stdout)) || stderr != "") {
				t.Errorf("--json: stdout %q, stderr %q", stdout, stderr)
			}
		})
	}
}
