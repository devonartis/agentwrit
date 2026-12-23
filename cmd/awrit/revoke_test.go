// SPDX-License-Identifier: LicenseRef-PolyForm-Internal-Use-1.0.0

package main

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

// captured runs fn and returns what it wrote to stdout and to stderr.
func captured(t *testing.T, fn func() error) (stdout, stderr string, err error) {
	t.Helper()
	outR, outW, pipeErr := os.Pipe()
	if pipeErr != nil {
		t.Fatalf("pipe: %v", pipeErr)
	}
	errR, errW, pipeErr := os.Pipe()
	if pipeErr != nil {
		t.Fatalf("pipe: %v", pipeErr)
	}
	oldOut, oldErr := os.Stdout, os.Stderr
	os.Stdout, os.Stderr = outW, errW
	err = fn()
	os.Stdout, os.Stderr = oldOut, oldErr
	_ = outW.Close()
	_ = errW.Close()
	o, _ := io.ReadAll(outR)
	e, _ := io.ReadAll(errR)
	return string(o), string(e), err
}

// ADR 032: a token cancel stops one token, and awrit says so. The reminder is
// for a person, so it never reaches stdout or a --json run.
func TestRevoke_TokenReminder(t *testing.T) {
	tests := []struct {
		name   string
		level  string
		json   bool
		status int
		want   bool
	}{
		{name: "token", level: "token", status: 200, want: true},
		{name: "token, json", level: "token", json: true, status: 200},
		{name: "token, refused", level: "token", status: 503},
		{name: "agent", level: "agent", status: 200},
		{name: "task", level: "task", status: 200},
		{name: "chain", level: "chain", status: 200},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path == "/v1/admin/auth" {
					_, _ = w.Write([]byte(`{"access_token":"t"}`))
					return
				}
				w.WriteHeader(tc.status)
				_, _ = w.Write([]byte(`{"revoked":true,"level":"` + tc.level + `","target":"x","count":1}`))
			}))
			defer srv.Close()
			t.Setenv("AACTL_BROKER_URL", srv.URL)
			t.Setenv("AACTL_ADMIN_SECRET", "s")
			revokeLevel, revokeTarget, jsonOutput = tc.level, "x", tc.json
			if tc.level == "task" {
				revokeApp = "app-a"
			}
			t.Cleanup(func() { revokeLevel, revokeTarget, revokeApp, jsonOutput = "", "", "", false })

			stdout, stderr, err := captured(t, func() error { return revokeCmd.RunE(revokeCmd, nil) })
			if (err != nil) != (tc.status >= 400) {
				t.Fatalf("err = %v", err)
			}
			for _, phrase := range []string{"Only this one token was stopped", "handed on from it keep working", "--level agent"} {
				if strings.Contains(stderr, phrase) != tc.want {
					t.Errorf("stderr %q: has %q = %v, want %v", stderr, phrase, !tc.want, tc.want)
				}
			}
			if strings.Contains(stdout, "Only this one") {
				t.Errorf("reminder on stdout: %q", stdout)
			}
			if tc.json && (!json.Valid([]byte(stdout)) || stderr != "") {
				t.Errorf("--json: stdout %q, stderr %q", stdout, stderr)
			}
		})
	}
}
