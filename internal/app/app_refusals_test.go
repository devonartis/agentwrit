// SPDX-License-Identifier: LicenseRef-PolyForm-Internal-Use-1.0.0

package app

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/devonartis/agentwrit/internal/audit"
)

// Every refused app registration or change leaves one entry that names the
// operator, the app and the reason, and the answer stays what it was.
func TestAppRefusals_Recorded(t *testing.T) {
	cases := []struct {
		name       string
		update     bool
		path       string // update only; empty means the app that exists
		body       string
		wantCode   int
		wantAnswer string
		wantApp    string
		wantReason string
	}{
		{"register: reserved permission", false, "", `{"name":"greedy","scopes":["read:data:*","admin:revoke:*"]}`,
			400, "admin and app permissions cannot be in an app's limit", "greedy",
			"admin and app permissions cannot be in an app's limit scopes=[read:data:* admin:revoke:*]"},
		{"register: malformed permission", false, "", `{"name":"sloppy","scopes":["readdata"]}`,
			400, "invalid scope format: use action:resource:identifier", "sloppy", "invalid scope format scopes=[readdata]"},
		{"register: an app name holding a masked word keeps the whole line", false, "", `{"name":"secret-vault","scopes":["readdata"]}`,
			400, "invalid scope format: use action:resource:identifier", "secret-vault", "invalid scope format scopes=[readdata]"},
		{"register: a value that looks like a secret is masked", false, "", `{"name":"leaky","scopes":["password=HUNTER2"]}`,
			400, "invalid scope format: use action:resource:identifier", "leaky", `invalid scope format scopes=["password=***REDACTED***"]`},
		{"register: chosen text stays inside quotes", false, "", `{"name":"x outcome=success\nevt-1","scopes":["read:data:*"]}`,
			400, "invalid app name: must be lowercase letters, digits, and hyphens", `"x outcome=success\nevt-1"`, "invalid app name"},
		{"register: zero lifetime", false, "", `{"name":"brief","scopes":["read:data:*"],"token_ttl":0}`,
			400, "invalid token TTL: must be between 60 and 86400 seconds, got 0", "brief", "token_ttl 0 is not between 60 and 86400 seconds"},
		{"register: long lifetime", false, "", `{"name":"secret-long","scopes":["read:data:*"],"token_ttl":86401}`,
			400, "invalid token TTL: must be between 60 and 86400 seconds, got 86401", "secret-long", "token_ttl 86401 is not between 60 and 86400 seconds"},
		{"register: no name", false, "", `{"scopes":["read:data:*"]}`, 400, "name is required", `""`, "name is required"},
		{"register: no permissions", false, "", `{"name":"empty"}`, 400, "scopes must not be empty", "empty", "scopes must not be empty"},
		{"register: broken body", false, "", `{"name":`, 400, "malformed JSON body", `""`, "malformed JSON body"},

		{"update: reserved permission", true, "", `{"scopes":["app:launch-tokens:*"]}`,
			400, "admin and app permissions cannot be in an app's limit", "",
			"admin and app permissions cannot be in an app's limit scopes=[app:launch-tokens:*]"},
		{"update: malformed permission", true, "", `{"scopes":["readdata"]}`,
			400, "invalid scope format: use action:resource:identifier", "", "invalid scope format scopes=[readdata]"},
		{"update: bad lifetime", true, "", `{"token_ttl":5}`,
			400, "invalid token TTL: must be between 60 and 86400 seconds, got 5", "", "token_ttl 5 is not between 60 and 86400 seconds"},
		{"update: nothing to change", true, "", `{}`, 400, "at least one of scopes or token_ttl must be provided", "",
			"at least one of scopes or token_ttl must be provided"},
		{"update: broken body", true, "", `{`, 400, "malformed JSON body", "", "malformed JSON body"},
		{"update: unknown app, permissions", true, "app-ghost", `{"scopes":["read:data:*"]}`, 404, "app not found", "app-ghost", "app not found"},
		{"update: unknown app, lifetime", true, "app-ghost", `{"token_ttl":600}`, 404, "app not found", "app-ghost", "app not found"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			mux, svc := newTestAppMux(t)
			tok := getAdminToken(t, mux)
			existing, err := svc.RegisterApp("customer", []string{"read:data:*"}, "admin", 0)
			if err != nil {
				t.Fatal(err)
			}
			before := len(svc.auditLog.Events())

			method, path, event := http.MethodPost, "/v1/admin/apps", audit.EventAppRegistrationDenied
			want := fmt.Sprintf("app=%s created_by=admin reason=%s", tc.wantApp, tc.wantReason)
			if tc.update {
				id := tc.path
				if id == "" {
					id = existing.AppID
				}
				method, path, event = http.MethodPut, "/v1/admin/apps/"+id, audit.EventAppUpdateDenied
				want = fmt.Sprintf("app_id=%s updated_by=admin reason=%s", id, tc.wantReason)
			}
			rec := rawReq(mux, method, path, tc.body, tok)
			if rec.Code != tc.wantCode || !strings.Contains(rec.Body.String(), `"detail":"`+tc.wantAnswer+`"`) {
				t.Errorf("answer = %d %s, want %d %q", rec.Code, rec.Body.String(), tc.wantCode, tc.wantAnswer)
			}
			got := svc.auditLog.Events()[before:]
			if len(got) != 1 {
				t.Fatalf("entries = %d, want 1: %+v", len(got), got)
			}
			e := got[0]
			if e.EventType != event || e.Outcome != "denied" || e.AgentID != "admin" || e.Detail != want {
				t.Errorf("entry = %s/%s agent_id=%q\n got %s\nwant %s", e.EventType, e.Outcome, e.AgentID, e.Detail, want)
			}
		})
	}
}

// One request can change the limit and then fail on the lifetime: both facts
// are on the record.
func TestAppUpdate_PartlyRefused(t *testing.T) {
	mux, svc := newTestAppMux(t)
	tok := getAdminToken(t, mux)
	existing, err := svc.RegisterApp("customer", []string{"read:data:*"}, "admin", 0)
	if err != nil {
		t.Fatal(err)
	}
	before := len(svc.auditLog.Events())
	rawReq(mux, http.MethodPut, "/v1/admin/apps/"+existing.AppID, `{"scopes":["read:data:x"],"token_ttl":5}`, tok)
	var types []string
	for _, e := range svc.auditLog.Events()[before:] {
		types = append(types, e.EventType)
	}
	if got := strings.Join(types, " "); got != "app_updated app_update_denied" {
		t.Errorf("entries = %q", got)
	}
}

// A caller without a token cannot write to the log through these routes.
func TestAppRefusals_StrangerWritesNothing(t *testing.T) {
	mux, svc := newTestAppMux(t)
	for _, method := range []string{http.MethodPost, http.MethodPut} {
		path := "/v1/admin/apps"
		if method == http.MethodPut {
			path += "/app-x"
		}
		if rec := rawReq(mux, method, path, `{"name":"x","scopes":["admin:revoke:*"]}`, ""); rec.Code != http.StatusUnauthorized {
			t.Errorf("%s = %d, want 401", method, rec.Code)
		}
	}
	if n := len(svc.auditLog.Events()); n != 0 {
		t.Errorf("entries = %d, want 0", n)
	}
}

func rawReq(mux *http.ServeMux, method, path, body, token string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	return rec
}
