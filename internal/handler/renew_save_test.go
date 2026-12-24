// SPDX-License-Identifier: LicenseRef-PolyForm-Internal-Use-1.0.0

package handler_test

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/devonartis/agentwrit/internal/audit"
	"github.com/devonartis/agentwrit/internal/authz"
	"github.com/devonartis/agentwrit/internal/cfg"
	"github.com/devonartis/agentwrit/internal/handler"
	"github.com/devonartis/agentwrit/internal/revoke"
	"github.com/devonartis/agentwrit/internal/token"
)

// flakySaveStore is a RevocationStore whose save fails on demand, the way a
// locked database does.
type flakySaveStore struct{ fail bool }

func (f *flakySaveStore) SaveRevocation(_, _ string) error {
	if f.fail {
		return errors.New("database is locked (5) (SQLITE_BUSY) /data/data.db")
	}
	return nil
}

// renewEnv wires a real token service, a real cancel service on the flaky
// store, the real validation middleware and the renew route, as main.go does.
func renewEnv(t *testing.T) (http.Handler, *token.TknSvc, *flakySaveStore, *audit.AuditLog, string) {
	t.Helper()
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatalf("generate key: %v", err)
	}
	c := cfg.Cfg{DefaultTTL: 300, TrustDomain: "test.local", MaxSessionTTL: 3600}
	tknSvc := token.NewTknSvc(priv, pub, c)
	store := &flakySaveStore{}
	revSvc := revoke.NewRevSvc(store)
	tknSvc.SetRevoker(revSvc)
	auditLog := audit.NewAuditLog(nil)
	valMw := authz.NewValMw(tknSvc, auditLog, "")

	mux := http.NewServeMux()
	mux.Handle("POST /v1/token/renew", valMw.Wrap(handler.NewRenewHdl(tknSvc, nil, auditLog, fixtureKeyProof())))

	resp, err := tknSvc.Issue(token.IssueReq{
		Sub:    "spiffe://test.local/agent/orch-1/task-1/abc",
		Scope:  []string{"read:data:*"},
		TaskId: "task-1",
		OrchId: "orch-1",
		TTL:    300,
		// Only a token with a session can be renewed (P0-3).
		StartSession: true,
		// Bound to the fixture key; renewReq sends a proof with it (P0-2).
		Cnf: fixtureCnf(),
	})
	if err != nil {
		t.Fatalf("Issue: %v", err)
	}
	return mux, tknSvc, store, auditLog, resp.AccessToken
}

func renewReq(h http.Handler, tok string) *httptest.ResponseRecorder {
	req := httptest.NewRequest("POST", "/v1/token/renew", nil)
	req.Header.Set("Authorization", schemeFor(tok)+tok)
	withProof(req, fixtureAgentPriv, tok)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestRenew_SaveFails_503(t *testing.T) {
	h, tknSvc, store, auditLog, tok := renewEnv(t)
	store.fail = true

	rec := renewReq(h, tok)

	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("status = %d, want 503; body %s", rec.Code, rec.Body.String())
	}
	var p struct {
		Type   string `json:"type"`
		Detail string `json:"detail"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &p); err != nil {
		t.Fatalf("body is not JSON: %v", err)
	}
	if !strings.HasSuffix(p.Type, "service_unavailable") || p.Detail != "cancellation was not saved; retry" {
		t.Errorf("type %q detail %q, want service_unavailable and the agreed wording", p.Type, p.Detail)
	}
	body := strings.ToLower(rec.Body.String())
	for _, bad := range []string{"access_token", "locked", "sqlite", "/data"} {
		if strings.Contains(body, bad) {
			t.Errorf("answer contains %q: %s", bad, rec.Body.String())
		}
	}
	if _, err := tknSvc.Verify(tok); err != nil {
		t.Errorf("current token must stay valid after a refused renewal, got %v", err)
	}
	for _, e := range auditLog.Events() {
		if e.EventType == audit.EventTokenRenewed {
			t.Error("a token_renewed entry was written for a renewal that was refused")
		}
		// Operators read the audit log through /v1/audit/events: the store's
		// own message (database name, file path) must not reach it either.
		d := strings.ToLower(e.Detail)
		for _, bad := range []string{"locked", "sqlite", "/data", "busy"} {
			if strings.Contains(d, bad) {
				t.Errorf("audit entry %s leaks %q: %s", e.EventType, bad, e.Detail)
			}
		}
	}
}

func TestRenew_SaveRecovers_200(t *testing.T) {
	h, tknSvc, store, _, tok := renewEnv(t)

	store.fail = true
	renewReq(h, tok)
	store.fail = false
	rec := renewReq(h, tok)

	if rec.Code != http.StatusOK {
		t.Fatalf("retry status = %d, want 200; body %s", rec.Code, rec.Body.String())
	}
	var out struct {
		AccessToken string `json:"access_token"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil || out.AccessToken == "" {
		t.Fatalf("retry returned no new token: %v %s", err, rec.Body.String())
	}
	if _, err := tknSvc.Verify(tok); err == nil {
		t.Error("old token must be invalid after the renewal that worked")
	}
	if _, err := tknSvc.Verify(out.AccessToken); err != nil {
		t.Errorf("new token must be valid, got %v", err)
	}
}
