// SPDX-License-Identifier: LicenseRef-PolyForm-Internal-Use-1.0.0

package handler_test

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/devonartis/agentwrit/internal/audit"
	"github.com/devonartis/agentwrit/internal/authz"
	"github.com/devonartis/agentwrit/internal/cfg"
	"github.com/devonartis/agentwrit/internal/handler"
	"github.com/devonartis/agentwrit/internal/revoke"
	"github.com/devonartis/agentwrit/internal/token"
)

// TestRenew_SessionEnd pins P0-3 at the route: POST /v1/token/renew behind
// the real ValMw. A token that already ends at its session end is refused
// with 403 "session limit reached; register again"; a token issued before
// sessions existed is refused with 401 "token renewal failed". Both refusals
// leave the presented token working and write one token_renewal_failed /
// denied entry for the agent. A normal renewal answers 200 and its
// token_renewed entry names the session.
func TestRenew_SessionEnd(t *testing.T) {
	const sub = "spiffe://test.local/agent/orch-1/task-1/sess"
	cases := []struct {
		name         string
		limit        int
		startSession bool
		ttl          int
		wantStatus   int
		wantType     string
		wantDetail   string
		wantAudit    string
	}{
		{name: "token ends at the session end", limit: 120, startSession: true, ttl: 600,
			wantStatus: http.StatusForbidden, wantType: "forbidden", wantDetail: "session limit reached; register again", wantAudit: "session limit reached"},
		{name: "token from before the session limit", limit: 120, startSession: false, ttl: 300,
			wantStatus: http.StatusUnauthorized, wantType: "unauthorized", wantDetail: "token renewal failed", wantAudit: "issued before the session limit"},
		{name: "time left in the session", limit: 3600, startSession: true, ttl: 300,
			wantStatus: http.StatusOK},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			pub, priv, err := ed25519.GenerateKey(rand.Reader)
			if err != nil {
				t.Fatalf("generate key: %v", err)
			}
			tknSvc := token.NewTknSvc(priv, pub, cfg.Cfg{DefaultTTL: 300, TrustDomain: "test.local", MaxSessionTTL: tc.limit})
			revSvc := revoke.NewRevSvc(nopRevStore{})
			tknSvc.SetRevoker(revSvc)
			auditLog := audit.NewAuditLog(nil)
			valMw := authz.NewValMw(tknSvc, auditLog, "")
			mux := http.NewServeMux()
			mux.Handle("POST /v1/token/renew", valMw.Wrap(handler.NewRenewHdl(tknSvc, nil, auditLog, fixtureKeyProof())))

			// Bound to the fixture key; renewReq sends a proof with it (P0-2).
			issued, err := tknSvc.Issue(token.IssueReq{
				Sub: sub, Scope: []string{"read:data:*"}, TaskId: "task-1", OrchId: "orch-1", TTL: tc.ttl, StartSession: tc.startSession, Cnf: fixtureCnf(),
			})
			if err != nil {
				t.Fatalf("Issue: %v", err)
			}

			rec := renewReq(mux, issued.AccessToken)
			if rec.Code != tc.wantStatus {
				t.Fatalf("status = %d, want %d; body %s", rec.Code, tc.wantStatus, rec.Body.String())
			}

			if tc.wantStatus == http.StatusOK {
				var out struct {
					AccessToken string `json:"access_token"`
				}
				if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil || out.AccessToken == "" {
					t.Fatalf("no renewed token: %v %s", err, rec.Body.String())
				}
				renewed, err := tknSvc.Verify(out.AccessToken)
				if err != nil {
					t.Fatalf("verify renewed: %v", err)
				}
				if renewed.Sid != issued.Claims.Sid || renewed.SessionExp != issued.Claims.SessionExp {
					t.Errorf("renewal changed the session: %q/%d -> %q/%d", issued.Claims.Sid, issued.Claims.SessionExp, renewed.Sid, renewed.SessionExp)
				}
				found := false
				for _, e := range auditLog.Events() {
					if e.EventType == audit.EventTokenRenewed && strings.Contains(e.Detail, "sid="+issued.Claims.Sid) {
						found = true
					}
				}
				if !found {
					t.Errorf("no token_renewed entry naming sid=%s; events %+v", issued.Claims.Sid, auditLog.Events())
				}
				return
			}

			var p struct {
				Type   string `json:"type"`
				Detail string `json:"detail"`
			}
			if err := json.Unmarshal(rec.Body.Bytes(), &p); err != nil {
				t.Fatalf("body is not JSON: %v", err)
			}
			if !strings.HasSuffix(p.Type, tc.wantType) || p.Detail != tc.wantDetail {
				t.Errorf("type %q detail %q, want %s and %q", p.Type, p.Detail, tc.wantType, tc.wantDetail)
			}
			if strings.Contains(rec.Body.String(), "access_token") {
				t.Errorf("refused renewal carries a token: %s", rec.Body.String())
			}
			if _, err := tknSvc.Verify(issued.AccessToken); err != nil {
				t.Errorf("presented token must stay valid after a refusal, got %v", err)
			}
			if tc.wantStatus == http.StatusForbidden {
				tc.wantAudit += " sid=" + issued.Claims.Sid + " jti=" + issued.Claims.Jti
			}
			found := 0
			for _, e := range auditLog.Events() {
				if e.EventType == audit.EventTokenRenewed {
					t.Errorf("token_renewed written for a refused renewal")
				}
				if e.EventType == audit.EventTokenRenewalFailed && e.Outcome == "denied" && e.AgentID == sub && strings.Contains(e.Detail, tc.wantAudit) {
					found++
				}
			}
			if found != 1 {
				t.Errorf("want one token_renewal_failed/denied entry with %q, got %d; events %+v", tc.wantAudit, found, auditLog.Events())
			}
		})
	}
}
