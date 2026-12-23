// SPDX-License-Identifier: LicenseRef-PolyForm-Internal-Use-1.0.0

package main

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// ADR 031: the operator says which app's task to cancel. awrit checks that
// before it signs in, sends what was typed, and shows the app the broker named.
func TestRevoke_App(t *testing.T) {
	const needs = "--app is required with --level task: name the app whose task to revoke (awrit app list shows the IDs)"
	const misplaced = "--app is only for --level task; remove it to revoke at this level"
	tests := []struct {
		name, level, app string
		answer           string
		wantErr          string
		sent             string
		header           string
		row              string
	}{
		{name: "task", level: "task", app: "app-a", answer: `{"revoked":true,"level":"task","target":"x","app_id":"app-a","count":1}`,
			sent: `{"app_id":"app-a","level":"task","target":"x"}`, header: "REVOKED LEVEL TARGET APP COUNT", row: "true task x app-a 1"},
		// An older broker does not know app_id: it cancels the task in every app
		// and names none, so the table must not claim that it did.
		{name: "task, older broker", level: "task", app: "app-a", answer: `{"revoked":true,"level":"task","target":"x","count":1}`,
			sent: `{"app_id":"app-a","level":"task","target":"x"}`, header: "REVOKED LEVEL TARGET APP COUNT", row: "true task x 1"},
		{name: "agent", level: "agent", answer: `{"revoked":true,"level":"agent","target":"x","count":1}`,
			sent: `{"level":"agent","target":"x"}`, header: "REVOKED LEVEL TARGET COUNT", row: "true agent x 1"},
		{name: "task without its app", level: "task", wantErr: needs},
		{name: "app on another level", level: "agent", app: "app-a", wantErr: misplaced},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var sent string
			calls := 0
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				calls++
				if r.URL.Path == "/v1/admin/auth" {
					_, _ = w.Write([]byte(`{"access_token":"t"}`))
					return
				}
				body, _ := io.ReadAll(r.Body)
				sent = string(body)
				_, _ = w.Write([]byte(tc.answer))
			}))
			defer srv.Close()
			t.Setenv("AACTL_BROKER_URL", srv.URL)
			t.Setenv("AACTL_ADMIN_SECRET", "s")
			revokeLevel, revokeTarget, revokeApp = tc.level, "x", tc.app
			t.Cleanup(func() { revokeLevel, revokeTarget, revokeApp = "", "", "" })

			stdout, _, err := captured(t, func() error { return revokeCmd.RunE(revokeCmd, nil) })

			if tc.wantErr != "" {
				if err == nil || err.Error() != tc.wantErr {
					t.Errorf("err = %v, want %q", err, tc.wantErr)
				}
				if calls != 0 {
					t.Errorf("the broker was called %d times", calls)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if sent != tc.sent {
				t.Errorf("sent %s, want %s", sent, tc.sent)
			}
			lines := strings.Split(strings.TrimSpace(stdout), "\n")
			if len(lines) != 2 || strings.Join(strings.Fields(lines[0]), " ") != tc.header || strings.Join(strings.Fields(lines[1]), " ") != tc.row {
				t.Errorf("printed %q, want %q and %q", stdout, tc.header, tc.row)
			}
		})
	}
	if revokeCmd.Flags().Lookup("app") == nil {
		t.Error("awrit revoke has no --app")
	}
}
