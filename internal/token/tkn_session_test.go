// SPDX-License-Identifier: LicenseRef-PolyForm-Internal-Use-1.0.0

package token

import (
	"encoding/base64"
	"encoding/hex"
	"errors"
	"strings"
	"testing"
	"time"
)

// P0-3: every agent session has a hard end. Registration starts a session
// (sid + signed session_exp); no token of that session may end later than
// session_exp, renewal carries both forward and refuses once no time can be
// added, and the end is read from the token, never from the current config.

const sessTestSub = "spiffe://test.local/agent/orch-1/task-1/sess"

func sessionCfgSvc(t *testing.T, limit int) *TknSvc {
	t.Helper()
	pub, priv := testKeyPair(t)
	c := testCfg()
	c.MaxSessionTTL = limit
	return NewTknSvc(priv, pub, c)
}

func TestIssue_StartSession(t *testing.T) {
	cases := []struct {
		name     string
		limit    int
		ttl      int
		wantErr  error
		wantLife int64 // exp - iat
	}{
		{"token shorter than the session", 120, 60, nil, 60},
		{"first token longer than the session is shortened (D3)", 120, 600, nil, 120},
		{"limit not configured fails closed", 0, 60, ErrSessionLimitNotSet, 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			svc := sessionCfgSvc(t, tc.limit)
			resp, err := svc.Issue(IssueReq{Sub: sessTestSub, Scope: []string{"read:data:*"}, TTL: tc.ttl, StartSession: true})
			if tc.wantErr != nil {
				if !errors.Is(err, tc.wantErr) {
					t.Fatalf("err = %v, want %v", err, tc.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("Issue: %v", err)
			}
			c := resp.Claims
			if len(c.Sid) != 32 {
				t.Errorf("sid %q, want 32 hex characters", c.Sid)
			}
			if _, err := hex.DecodeString(c.Sid); err != nil {
				t.Errorf("sid %q is not hex: %v", c.Sid, err)
			}
			if c.SessionExp != c.Iat+int64(tc.limit) {
				t.Errorf("session_exp = %d, want iat+%d = %d", c.SessionExp, tc.limit, c.Iat+int64(tc.limit))
			}
			if got := c.Exp - c.Iat; got != tc.wantLife {
				t.Errorf("lifetime = %d, want %d", got, tc.wantLife)
			}
			if c.Exp > c.SessionExp {
				t.Errorf("exp %d is later than session_exp %d", c.Exp, c.SessionExp)
			}
			if int64(resp.ExpiresIn) != c.Exp-c.Iat {
				t.Errorf("ExpiresIn %d does not match exp-iat %d", resp.ExpiresIn, c.Exp-c.Iat)
			}
			// The claims are signed: what Verify reads back is the same.
			v, err := svc.Verify(resp.AccessToken)
			if err != nil {
				t.Fatalf("Verify: %v", err)
			}
			if v.Sid != c.Sid || v.SessionExp != c.SessionExp {
				t.Errorf("verified sid/session_exp %q/%d, want %q/%d", v.Sid, v.SessionExp, c.Sid, c.SessionExp)
			}
		})
	}
}

func TestIssue_StartSession_NewSidEachTime(t *testing.T) {
	svc := sessionCfgSvc(t, 120)
	a, err := svc.Issue(IssueReq{Sub: sessTestSub, Scope: []string{"read:data:*"}, TTL: 60, StartSession: true})
	if err != nil {
		t.Fatalf("Issue a: %v", err)
	}
	b, err := svc.Issue(IssueReq{Sub: sessTestSub, Scope: []string{"read:data:*"}, TTL: 60, StartSession: true})
	if err != nil {
		t.Fatalf("Issue b: %v", err)
	}
	if a.Claims.Sid == b.Claims.Sid {
		t.Errorf("two sessions share sid %q", a.Claims.Sid)
	}
}

// Operator, app and delegated tokens are issued without StartSession and
// must carry no session (D-A).
func TestIssue_NoSessionUnlessAsked(t *testing.T) {
	svc := sessionCfgSvc(t, 120)
	resp, err := svc.Issue(IssueReq{Sub: "admin", Scope: []string{"admin:revoke:*"}, TTL: 300})
	if err != nil {
		t.Fatalf("Issue: %v", err)
	}
	if resp.Claims.Sid != "" || resp.Claims.SessionExp != 0 {
		t.Errorf("sid %q session_exp %d, want none", resp.Claims.Sid, resp.Claims.SessionExp)
	}
	if resp.ExpiresIn != 300 {
		t.Errorf("ExpiresIn %d, want 300 (no session cap)", resp.ExpiresIn)
	}
	payload, _ := base64.RawURLEncoding.DecodeString(strings.SplitN(resp.AccessToken, ".", 3)[1])
	if strings.Contains(string(payload), "session_exp") || strings.Contains(string(payload), "sid") {
		t.Errorf("token payload carries session claims: %s", payload)
	}
}

// SessionExp carries an existing session: it is copied into the claim and
// caps exp like NotAfter; the tighter of the two applies.
func TestIssue_SessionExpCap(t *testing.T) {
	svc := sessionCfgSvc(t, 120)
	now := time.Now().Unix()
	cases := []struct {
		name     string
		sessExp  int64
		notAfter int64
		wantEnd  int64
	}{
		{"session end tighter than NotAfter", now + 30, now + 50, now + 30},
		{"NotAfter tighter than session end", now + 50, now + 30, now + 30},
		{"session end only", now + 40, 0, now + 40},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			resp, err := svc.Issue(IssueReq{Sub: sessTestSub, Scope: []string{"read:data:*"}, TTL: 600, Sid: "s1", SessionExp: tc.sessExp, NotAfter: tc.notAfter})
			if err != nil {
				t.Fatalf("Issue: %v", err)
			}
			if resp.Claims.SessionExp != tc.sessExp || resp.Claims.Sid != "s1" {
				t.Errorf("sid/session_exp %q/%d, want s1/%d", resp.Claims.Sid, resp.Claims.SessionExp, tc.sessExp)
			}
			// Allow one second for the clock ticking between now and Issue.
			if resp.Claims.Exp > tc.wantEnd || resp.Claims.Exp < tc.wantEnd-1 {
				t.Errorf("exp %d, want about %d", resp.Claims.Exp, tc.wantEnd)
			}
		})
	}
}

// signed builds a token with chosen timestamps so a test can stand at any
// point of a session without waiting.
func signed(t *testing.T, svc *TknSvc, iat, exp, sessExp int64, sid string) string {
	t.Helper()
	tok, err := svc.sign(&TknClaims{
		Iss: "test-issuer", Sub: sessTestSub, Exp: exp, Nbf: iat, Iat: iat, Jti: randomJTI(),
		Sid: sid, SessionExp: sessExp, Scope: []string{"read:data:*"},
	})
	if err != nil {
		t.Fatalf("sign: %v", err)
	}
	return tok
}

func TestRenew_Session(t *testing.T) {
	now := time.Now().Unix()
	cases := []struct {
		name        string
		iat, exp    int64
		sessExp     int64
		appTTL      int
		wantErr     error
		wantRevoked bool
		wantLifeMax int64
		wantLifeMin int64
		wantExpIsSE bool
	}{
		{name: "time left: same lifetime", iat: now - 10, exp: now + 50, sessExp: now + 3000, wantRevoked: true, wantLifeMax: 60, wantLifeMin: 60},
		{name: "near the end: shortened to session_exp", iat: now - 50, exp: now + 10, sessExp: now + 30, wantRevoked: true, wantLifeMax: 30, wantLifeMin: 28, wantExpIsSE: true},
		{name: "app limit shorter than the session: the app limit", iat: now - 50, exp: now + 10, sessExp: now + 30, appTTL: 20, wantRevoked: true, wantLifeMax: 20, wantLifeMin: 20},
		{name: "session shorter than the app limit: the session end", iat: now - 50, exp: now + 10, sessExp: now + 30, appTTL: 40, wantRevoked: true, wantLifeMax: 30, wantLifeMin: 28, wantExpIsSE: true},
		{name: "app limit longer than the token had: no more time", iat: now - 10, exp: now + 50, sessExp: now + 3000, appTTL: 1800, wantRevoked: true, wantLifeMax: 60, wantLifeMin: 60},
		{name: "token already ends at session_exp: refused, not revoked", iat: now - 50, exp: now + 10, sessExp: now + 10, wantErr: ErrSessionLimitReached},
		{name: "no session_exp (issued before the limit): refused, not revoked", iat: now - 10, exp: now + 50, sessExp: 0, wantErr: ErrNoSession},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			svc := sessionCfgSvc(t, 120)
			rev := &mockRevoker{}
			svc.SetRevoker(rev)
			sid := ""
			if tc.sessExp > 0 {
				sid = "0123456789abcdef0123456789abcdef"
			}
			tok := signed(t, svc, tc.iat, tc.exp, tc.sessExp, sid)

			resp, err := svc.Renew(tok, tc.appTTL)
			if tc.wantErr != nil {
				if !errors.Is(err, tc.wantErr) {
					t.Fatalf("err = %v, want %v", err, tc.wantErr)
				}
				if len(rev.revoked) != 0 {
					t.Errorf("refused renewal revoked the presented token: %v", rev.revoked)
				}
				if _, err := svc.Verify(tok); err != nil {
					t.Errorf("presented token must stay valid after a refusal, got %v", err)
				}
				return
			}
			if err != nil {
				t.Fatalf("Renew: %v", err)
			}
			if tc.wantRevoked && len(rev.revoked) != 1 {
				t.Errorf("want the predecessor revoked once, got %v", rev.revoked)
			}
			c := resp.Claims
			if c.Sid != sid || c.SessionExp != tc.sessExp {
				t.Errorf("sid/session_exp %q/%d, want %q/%d", c.Sid, c.SessionExp, sid, tc.sessExp)
			}
			life := c.Exp - c.Iat
			if life > tc.wantLifeMax || life < tc.wantLifeMin {
				t.Errorf("lifetime %d, want %d..%d", life, tc.wantLifeMin, tc.wantLifeMax)
			}
			if tc.wantExpIsSE && c.Exp != tc.sessExp {
				t.Errorf("exp %d, want session_exp %d", c.Exp, tc.sessExp)
			}
			if c.Exp > c.SessionExp {
				t.Errorf("exp %d later than session_exp %d", c.Exp, c.SessionExp)
			}
		})
	}
}

// AC-06 at unit level: a broker restarted with a larger limit (same signing
// key) renews an existing token without moving its session end.
func TestRenew_SessionEndIgnoresChangedLimit(t *testing.T) {
	pub, priv := testKeyPair(t)
	c := testCfg()
	c.MaxSessionTTL = 120
	before := NewTknSvc(priv, pub, c)
	issued, err := before.Issue(IssueReq{Sub: sessTestSub, Scope: []string{"read:data:*"}, TTL: 60, StartSession: true})
	if err != nil {
		t.Fatalf("Issue: %v", err)
	}

	if issued.Claims.Sid == "" || issued.Claims.SessionExp != issued.Claims.Iat+120 {
		t.Fatalf("sid %q session_exp %d, want a session ending at iat+120", issued.Claims.Sid, issued.Claims.SessionExp)
	}

	c.MaxSessionTTL = 3600
	after := NewTknSvc(priv, pub, c)
	renewed, err := after.Renew(issued.AccessToken, 0)
	if err != nil {
		t.Fatalf("Renew: %v", err)
	}
	if renewed.Claims.SessionExp != issued.Claims.SessionExp {
		t.Errorf("session_exp moved from %d to %d after the limit changed", issued.Claims.SessionExp, renewed.Claims.SessionExp)
	}
	if renewed.Claims.Sid != issued.Claims.Sid {
		t.Errorf("sid changed from %q to %q", issued.Claims.Sid, renewed.Claims.Sid)
	}
}
