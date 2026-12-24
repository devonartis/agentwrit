// SPDX-License-Identifier: LicenseRef-PolyForm-Internal-Use-1.0.0

package handler_test

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/devonartis/agentwrit/internal/audit"
	"github.com/devonartis/agentwrit/internal/authz"
	"github.com/devonartis/agentwrit/internal/authz/keyprooftest"
	"github.com/devonartis/agentwrit/internal/revoke"
	"github.com/devonartis/agentwrit/internal/token"
)

// An operator follows one agent through its renewals from the audit log alone
// (P2-6): each renewal names the token it replaced, and each refused one names
// the token that was tried.

func (b *kpBroker) jti(t *testing.T, tok string) string {
	t.Helper()
	c, err := b.tkn.Verify(tok)
	if err != nil {
		t.Fatalf("Verify: %v", err)
	}
	return c.Jti
}

// lastEvent is the newest entry; it fails the test if any entry holds the token.
func (b *kpBroker) lastEvent(t *testing.T, tok string) audit.AuditEvent {
	t.Helper()
	events := b.auditLog.Events()
	if len(events) == 0 {
		t.Fatal("nothing was recorded")
	}
	for _, e := range events {
		if strings.Contains(e.Detail, tok) {
			t.Errorf("%s holds the token itself", e.EventType)
		}
	}
	return events[len(events)-1]
}

func TestRenew_NamesOldAndNewToken(t *testing.T) {
	b := newKPBroker(t, true)
	a := b.agent(t, "a")
	tok := b.token(t, token.IssueReq{Sub: a.id, StartSession: true, Cnf: bound(a)})
	// The rule in the documented script (docs/integration-patterns.md): the
	// first jti= in a detail. For a renewal it must stay the new token.
	firstJTI := regexp.MustCompile(`jti=([a-f0-9]+)`)

	for i := 0; i < 3; i++ {
		c, err := b.tkn.Verify(tok)
		if err != nil {
			t.Fatalf("Verify: %v", err)
		}
		rec := b.call("/v1/token/renew", tok, a.priv, "")
		if rec.Code != http.StatusOK {
			t.Fatalf("renewal %d: status %d: %s", i, rec.Code, rec.Body.String())
		}
		next := accessToken(t, rec)
		e := b.lastEvent(t, next)
		newJTI := b.jti(t, next)
		want := "token renewed for agent=" + a.id + " new_jti=" + newJTI + " sid=" + c.Sid + " old_jti=" + c.Jti
		if e.EventType != audit.EventTokenRenewed || e.Outcome != "success" || e.Detail != want {
			t.Errorf("entry %s/%s %q, want token_renewed/success %q", e.EventType, e.Outcome, e.Detail, want)
		}
		if m := firstJTI.FindStringSubmatch(e.Detail); m == nil || m[1] != newJTI {
			t.Errorf("first jti= in %q is not the new token", e.Detail)
		}
		tok = next
	}
}

// notSaved is a revoker whose database does not take the cancel.
type notSaved struct{}

func (notSaved) IsRevoked(*token.TknClaims) bool         { return false }
func (notSaved) RevokeByJTI(string) error                { return revoke.ErrNotSaved }
func (notSaved) CanceledTasks(*token.TknClaims) []string { return nil }

func TestRenew_RefusalNamesTheToken(t *testing.T) {
	const path = "/v1/token/renew"
	for _, tc := range []struct {
		name      string
		req       func(a kpAgent) token.IssueReq
		noProof   bool
		bearer    bool // key-bound token sent as Bearer
		renewed   bool // the token was already replaced
		revoker   token.Revoker
		wantEvent string
		wantText  string // existing wording, unchanged, right before the serial number
		sep       string
	}{
		{name: "operator token",
			req:       func(kpAgent) token.IssueReq { return token.IssueReq{Sub: "admin", Scope: []string{"admin:revoke:*"}} },
			wantEvent: audit.EventTokenRenewalFailed, wantText: "only agent tokens can be renewed", sep: " "},
		{name: "app token",
			req: func(kpAgent) token.IssueReq {
				return token.IssueReq{Sub: "app:app-secret-keeper-0a1b2c", Scope: []string{"app:agents:*"}}
			},
			wantEvent: audit.EventTokenRenewalFailed, wantText: "only agent tokens can be renewed", sep: " "},
		{name: "session at its end",
			req: func(a kpAgent) token.IssueReq {
				return token.IssueReq{Sub: a.id, StartSession: true, TTL: 3600, Cnf: bound(a)}
			},
			wantEvent: audit.EventTokenRenewalFailed, wantText: "session limit reached sid=", sep: " "},
		{name: "cancel not saved",
			req:     func(a kpAgent) token.IssueReq { return token.IssueReq{Sub: a.id, StartSession: true, Cnf: bound(a)} },
			revoker: notSaved{}, wantEvent: audit.EventTokenRenewalFailed, wantText: "cancellation of the old token was not saved", sep: " "},
		{name: "reserved permission", // the word secret must not hide what follows it
			req: func(a kpAgent) token.IssueReq {
				return token.IssueReq{Sub: a.id, Scope: []string{"admin:secret:*"}, StartSession: true, Cnf: bound(a)}
			},
			wantEvent: audit.EventTokenRenewalFailed, wantText: "holds reserved permission ", sep: " "},
		{name: "delegated token",
			req: func(a kpAgent) token.IssueReq {
				return token.IssueReq{Sub: a.id, Cnf: bound(a), DelegChain: []token.DelegRecord{{Agent: "spiffe://test.local/agent/orch-1/task-1/giver"}}}
			},
			wantEvent: audit.EventTokenRenewalFailed, wantText: "delegated tokens cannot be renewed", sep: " "},
		{name: "token without a key",
			req:       func(a kpAgent) token.IssueReq { return token.IssueReq{Sub: a.id, StartSession: true} },
			wantEvent: audit.EventTokenRenewalFailed, wantText: "token issued before key binding", sep: " "},
		{name: "token without a session",
			req:       func(a kpAgent) token.IssueReq { return token.IssueReq{Sub: a.id, Cnf: bound(a)} },
			wantEvent: audit.EventTokenRenewalFailed, wantText: "token has no session (issued before the session limit)", sep: " "},
		{name: "no key proof",
			req:     func(a kpAgent) token.IssueReq { return token.IssueReq{Sub: a.id, StartSession: true, Cnf: bound(a)} },
			noProof: true, wantEvent: audit.EventKeyProofFailed, wantText: "reason=missing", sep: " | "},
		{name: "sent as Bearer",
			req:    func(a kpAgent) token.IssueReq { return token.IssueReq{Sub: a.id, StartSession: true, Cnf: bound(a)} },
			bearer: true, wantEvent: audit.EventTokenAuthFailed, wantText: "path=" + path, sep: " | "},
		{name: "token already replaced",
			req:     func(a kpAgent) token.IssueReq { return token.IssueReq{Sub: a.id, StartSession: true, Cnf: bound(a)} },
			renewed: true, wantEvent: audit.EventTokenRevokedAccess, wantText: "revoked token used | path=" + path, sep: " | "},
	} {
		// Apps pick these names, also ones holding a word the log masks.
		for _, names := range []string{"orch-1/task-1", "reset-password/rotate-secrets", "private_key/token_value"} {
			t.Run(tc.name+" "+names, func(t *testing.T) {
				b := newKPBroker(t, true)
				if tc.revoker != nil {
					b.tkn.SetRevoker(tc.revoker)
				}
				a := b.agent(t, "a")
				a.id = "spiffe://test.local/agent/" + names + "/a"
				tok := b.token(t, tc.req(a))
				jti := b.jti(t, tok)
				if tc.renewed {
					if rec := b.call(path, tok, a.priv, ""); rec.Code != http.StatusOK {
						t.Fatalf("first renewal: %d %s", rec.Code, rec.Body.String())
					}
				}
				r := httptest.NewRequest(http.MethodPost, path, nil)
				r.Header.Set("Authorization", schemeFor(tok)+tok)
				if tc.bearer {
					r.Header.Set("Authorization", "Bearer "+tok)
				}
				if !tc.noProof {
					r.Header.Set(authz.ProofHeader, keyprooftest.New(a.priv, http.MethodPost, kpHost+path, tok, time.Now()))
				}
				rec := httptest.NewRecorder()
				b.h.ServeHTTP(rec, r)
				if rec.Code == http.StatusOK {
					t.Fatalf("renewed: %s", rec.Body.String())
				}
				if strings.Contains(rec.Body.String(), jti) {
					t.Errorf("the answer names the token: %s", rec.Body.String())
				}
				e := b.lastEvent(t, tok)
				if e.EventType != tc.wantEvent || e.Outcome != "denied" {
					t.Errorf("entry %s/%s, want %s/denied", e.EventType, e.Outcome, tc.wantEvent)
				}
				if !strings.Contains(e.Detail, tc.wantText) || !strings.HasSuffix(e.Detail, tc.sep+"jti="+jti) {
					t.Errorf("detail %q, want %q and to end in %q", e.Detail, tc.wantText, tc.sep+"jti="+jti)
				}
			})
		}
	}
}

// A save failure and a session end take the same branch as the token without a
// session above, but build their own reason text.
func TestRenew_SaveFailureNamesTheToken(t *testing.T) {
	h, tknSvc, store, auditLog, tok := renewEnv(t)
	c, err := tknSvc.Verify(tok)
	if err != nil {
		t.Fatalf("Verify: %v", err)
	}
	store.fail = true
	if rec := renewReq(h, tok); rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("status %d, want 503", rec.Code)
	}
	events := auditLog.Events()
	want := "cancellation of the old token was not saved jti=" + c.Jti
	if len(events) != 1 || !strings.HasSuffix(events[0].Detail, want) {
		t.Errorf("entries %+v, want one ending in %q", events, want)
	}
}

// lateCancel is a revoker that another copy of the renewal beat: the check says
// the token is good, the cancel says it is already gone.
type lateCancel struct{}

func (lateCancel) IsRevoked(*token.TknClaims) bool         { return false }
func (lateCancel) RevokeByJTI(string) error                { return token.ErrTokenRevoked }
func (lateCancel) CanceledTasks(*token.TknClaims) []string { return nil }

func TestRenew_LostRaceNamesTheToken(t *testing.T) {
	b := newKPBroker(t, true)
	b.tkn.SetRevoker(lateCancel{})
	a := b.agent(t, "a")
	tok := b.token(t, token.IssueReq{Sub: a.id, StartSession: true, Cnf: bound(a)})
	if rec := b.call("/v1/token/renew", tok, a.priv, ""); rec.Code != http.StatusUnauthorized {
		t.Fatalf("status %d, want 401: %s", rec.Code, rec.Body.String())
	}
	e := b.lastEvent(t, tok)
	if want := " | jti=" + b.jti(t, tok); e.EventType != audit.EventTokenRevokedAccess || !strings.HasSuffix(e.Detail, want) {
		t.Errorf("entry %s %q, want token_revoked_access ending in %q", e.EventType, e.Detail, want)
	}
}

// A serial number nobody signed is the caller's word, so it is not recorded.
func TestRenew_UnverifiedSerialNumberIsNotRecorded(t *testing.T) {
	b := newKPBroker(t, true)
	a := b.agent(t, "a")
	tok := b.token(t, token.IssueReq{Sub: a.id, StartSession: true, Cnf: bound(a)})
	const madeUp = "deadbeefdeadbeefdeadbeefdeadbeef"
	parts := strings.Split(tok, ".")
	raw, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		t.Fatalf("decode: %v", err)
	}
	parts[1] = base64.RawURLEncoding.EncodeToString([]byte(strings.Replace(string(raw), b.jti(t, tok), madeUp, 1)))
	forged := strings.Join(parts, ".")

	_, stranger, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatalf("generate key: %v", err)
	}
	if rec := b.call("/v1/token/renew", forged, stranger, ""); rec.Code != http.StatusUnauthorized {
		t.Fatalf("status %d, want 401", rec.Code)
	}
	e := b.lastEvent(t, forged)
	if e.EventType != audit.EventTokenAuthFailed || strings.Contains(e.Detail, madeUp) || strings.Contains(e.Detail, "jti=") {
		t.Errorf("entry %s %q, want token_auth_failed without a serial number", e.EventType, e.Detail)
	}
}
