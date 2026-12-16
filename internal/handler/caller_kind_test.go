// SPDX-License-Identifier: LicenseRef-PolyForm-Internal-Use-1.0.0

package handler_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/devonartis/agentwrit/internal/token"
)

// TestRoutes_AgentTokenWithReservedPermissions pins P0-6 D2 (AC-07) through
// the real routes: an agent token that holds operator and app permissions
// (as one issued before P0-6 could) opens none of the operator or app doors.
func TestRoutes_AgentTokenWithReservedPermissions(t *testing.T) {
	b := newTestBroker(t)
	issued, err := b.tknSvc.Issue(token.IssueReq{
		Sub:    "spiffe://test.local/agent/orch-1/task-1/old",
		Scope:  []string{"read:data:*", "admin:revoke:*", "admin:audit:*", "admin:launch-tokens:*", "app:launch-tokens:*"},
		TaskId: "task-1",
		OrchId: "orch-1",
		TTL:    300,
	})
	if err != nil {
		t.Fatalf("Issue: %v", err)
	}

	cases := []struct {
		name, method, path, body string
	}{
		{"cancel route", "POST", "/v1/revoke", `{"level":"token","target":"not-a-real-jti"}`},
		{"audit route", "GET", "/v1/audit/events?limit=1", ""},
		{"operator launch-token route", "POST", "/v1/admin/launch-tokens", `{"agent_name":"x","allowed_scope":["read:data:*"],"max_ttl":300,"ttl":30}`},
		{"app launch-token route", "POST", "/v1/app/launch-tokens", `{"agent_name":"x","allowed_scope":["read:data:*"],"max_ttl":300,"ttl":30}`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(tc.method, tc.path, strings.NewReader(tc.body))
			req.Header.Set("Authorization", "Bearer "+issued.AccessToken)
			req.Header.Set("Content-Type", "application/json")
			rr := b.do(req)
			if rr.Code != http.StatusForbidden {
				t.Fatalf("status = %d, want 403; body %s", rr.Code, rr.Body.String())
			}
			if !strings.Contains(rr.Body.String(), "insufficient_scope") {
				t.Errorf("want insufficient_scope, got %s", rr.Body.String())
			}
		})
	}
}
