// SPDX-License-Identifier: LicenseRef-PolyForm-Internal-Use-1.0.0

package admin

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/devonartis/agentwrit/internal/audit"
	"github.com/devonartis/agentwrit/internal/store"
	"github.com/devonartis/agentwrit/internal/token"
)

// The refusals that are about the calling app or its request as a whole: each
// is one entry that names the app, and the answer stays what it was.
func TestCreateLaunchToken_RefusalsRecorded(t *testing.T) {
	const good = `{"agent_name":"a","orch_id":"o","task_id":"t","allowed_scope":["read:data:*"]}`
	cases := []struct {
		name       string
		body       string
		prepare    func(*testing.T, *store.SqlStore)
		noApp      bool
		wantCode   int
		wantAnswer string
		wantReason string
	}{
		{"broken body", `{"agent_name":"HUNTER2`, nil, false, 400, "malformed JSON body", "malformed JSON body"},
		{"no record of the app", good, nil, true, 403, "app not found", "app not found"},
		{"the app cannot be looked up", good, func(t *testing.T, st *store.SqlStore) {
			if err := st.Close(); err != nil {
				t.Fatal(err)
			}
		}, false, 403, "app not found", "app could not be looked up"},
		{"a removed app", good, func(t *testing.T, st *store.SqlStore) {
			if err := st.UpdateAppStatus("app-x", "inactive"); err != nil {
				t.Fatal(err)
			}
		}, false, 403, "app has been removed", "app removed"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			mux, _, tknSvc, st, al := newAppTestMux(t)
			var tok string
			if tc.noApp {
				resp, err := tknSvc.Issue(token.IssueReq{Sub: "app:app-x", Scope: []string{"app:launch-tokens:*"}, TTL: 300})
				if err != nil {
					t.Fatal(err)
				}
				tok = resp.AccessToken
			} else {
				tok = seedApp(t, tknSvc, st, "app-x", []string{"read:data:*"})
			}
			if tc.prepare != nil {
				tc.prepare(t, st)
			}
			req := httptest.NewRequest(http.MethodPost, "/v1/app/launch-tokens", strings.NewReader(tc.body))
			req.Header.Set("Authorization", "Bearer "+tok)
			rec := httptest.NewRecorder()
			mux.ServeHTTP(rec, req)
			if rec.Code != tc.wantCode || !strings.Contains(rec.Body.String(), `"detail":"`+tc.wantAnswer+`"`) {
				t.Errorf("answer = %d %s, want %d %q", rec.Code, rec.Body.String(), tc.wantCode, tc.wantAnswer)
			}
			got := al.Events()
			if len(got) != 1 {
				t.Fatalf("entries = %d, want 1: %+v", len(got), got)
			}
			e := got[0]
			if e.EventType != audit.EventLaunchTokenDenied || e.Outcome != "denied" || e.AgentID != "app:app-x" ||
				e.Detail != "launch token denied for caller=app:app-x reason="+tc.wantReason {
				t.Errorf("entry = %+v", e)
			}
		})
	}
}
