// SPDX-License-Identifier: LicenseRef-PolyForm-Internal-Use-1.0.0

package app_test

import (
	"encoding/json"
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/devonartis/agentwrit/internal/audit"
	"github.com/devonartis/agentwrit/internal/token"
)

// ADR 034: an app's limit as it is now, not as it was at sign-up, bounds what a
// running agent renews and hands on. Real routes and database, as in
// removed_app_agents_test.go.

type answer struct {
	Code      int
	Token     string `json:"access_token"`
	ExpiresIn int    `json:"expires_in"`
	ErrorCode string `json:"error_code"`
	Detail    string `json:"detail"`
	body      string
}

func (b *broker) ask(t *testing.T, a agent, path, body string) answer {
	t.Helper()
	rec := b.post(path, body, a.tok, b.proof(a, path))
	got := answer{Code: rec.Code, body: rec.Body.String()}
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("%s: body not JSON: %v", path, err)
	}
	if got.Token != "" { // failures print the body
		got.body = strings.ReplaceAll(got.body, got.Token, "TOKEN")
	}
	return got
}

func (b *broker) askRenew(t *testing.T, a agent) answer {
	t.Helper()
	return b.ask(t, a, "/v1/token/renew", "")
}

func (b *broker) askHandOn(t *testing.T, from, to agent, ttl int, scope ...string) answer {
	t.Helper()
	body, err := json.Marshal(map[string]any{"delegate_to": to.id, "scope": scope, "ttl": ttl})
	if err != nil {
		t.Fatal(err)
	}
	return b.ask(t, from, "/v1/delegate", string(body))
}

// limited registers an app through the service, with the given limit.
func (b *broker) limited(t *testing.T, name string, scope ...string) string {
	t.Helper()
	reg, err := b.apps.RegisterApp(name, scope, "admin", 0)
	if err != nil {
		t.Fatalf("register app: %v", err)
	}
	return reg.AppID
}

func (b *broker) setLimit(t *testing.T, appID string, scope ...string) {
	t.Helper()
	if err := b.apps.UpdateApp(appID, scope, "admin"); err != nil {
		t.Fatalf("set limit: %v", err)
	}
}

func (b *broker) claims(t *testing.T, tok string) *token.TknClaims {
	t.Helper()
	c, err := b.tkn.Verify(tok)
	if err != nil {
		t.Fatalf("token must be valid: %v", err)
	}
	return c
}

// onlyRefusal checks that the log holds one entry, of a refusal, and no token.
func (b *broker) onlyRefusal(t *testing.T, a agent, kind, detail string) {
	t.Helper()
	ev := b.log.Events()
	if len(ev) != 1 {
		t.Fatalf("%d entries, want 1: %+v", len(ev), ev)
	}
	if e := ev[0]; e.EventType != kind || e.Outcome != "denied" || e.AgentID != a.id || e.Detail != detail {
		t.Errorf("entry = %s/%s by %s\n %s\nwant %s/denied by %s\n %s", e.EventType, e.Outcome, e.AgentID, e.Detail, kind, a.id, detail)
	}
	if strings.Contains(ev[0].Detail, a.tok) {
		t.Error("the entry holds the token")
	}
}

func list(scope []string) string { return "[" + strings.Join(scope, " ") + "]" }

func TestLoweredLimit_Renewal(t *testing.T) {
	for _, tc := range []struct {
		name      string
		held, now []string
		refused   bool
	}{
		{"inside the new limit", []string{"read:data:*"}, []string{"read:data:*"}, false},
		{"above the new limit", []string{"write:data:*"}, []string{"read:data:*"}, true},
		{"one of two above", []string{"read:data:*", "write:data:*"}, []string{"read:data:*"}, true},
		{"one item under a wildcard limit", []string{"read:data:x"}, []string{"read:data:*"}, false},
		{"wildcard held, one item allowed", []string{"read:data:*"}, []string{"read:data:x"}, true},
		{"another item allowed", []string{"read:data:x"}, []string{"read:data:y"}, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			b := newBroker(t)
			// A name with a word that the log masks must not hide what follows it.
			id := b.limited(t, "secret-keeper", "read:data:*", "write:data:*")
			a := b.agentWith(t, id, "task", 300, tc.held...)
			b.setLimit(t, id, tc.now...)

			got := b.askRenew(t, a)
			if !tc.refused {
				if got.Code != http.StatusOK {
					t.Fatalf("renew = %d %s", got.Code, got.body)
				}
				if c := b.claims(t, got.Token); !slices.Equal(c.Scope, tc.held) || got.ExpiresIn != 300 {
					t.Errorf("scope %v for %d seconds, want %v for 300", c.Scope, got.ExpiresIn, tc.held)
				}
				return
			}
			if got.Code != http.StatusForbidden || got.ErrorCode != "scope_violation" || got.Token != "" ||
				got.Detail != "the token's scope exceeds the app's current limit; register again" {
				t.Errorf("answer = %d %s", got.Code, got.body)
			}
			c := b.claims(t, a.tok) // the refusal leaves the agent's own token alone
			b.onlyRefusal(t, a, audit.EventTokenRenewalFailed, "token renewal refused for agent="+a.id+
				" | scope exceeds the app's current limit | requested="+list(tc.held)+" | app_limit="+list(tc.now)+
				" | app_id="+id+" | jti="+c.Jti)
		})
	}
}

func TestLoweredLimit_HandOn(t *testing.T) {
	b := newBroker(t)
	id := b.limited(t, "reports", "read:data:*", "write:data:*")
	giver := b.agentWith(t, id, "task", 300, "read:data:*", "write:data:*")
	second := b.agent(t, id)
	before := b.askHandOn(t, giver, second, 200, "read:data:*", "write:data:*")
	if before.Code != http.StatusOK {
		t.Fatalf("before the change: %d %s", before.Code, before.body)
	}
	held := agent{id: second.id, priv: second.priv, tok: before.Token}
	b.setLimit(t, id, "read:data:*")
	late := b.agent(t, id) // signs up after the change

	for _, tc := range []struct {
		name  string
		from  agent
		to    agent
		scope []string
		want  int
	}{
		{"above the limit", giver, second, []string{"write:data:x"}, 403},
		{"to an agent from after the change", giver, late, []string{"write:data:x"}, 403},
		{"one of two above", giver, second, []string{"read:data:x", "write:data:x"}, 403},
		{"handed-on access, one step further", held, late, []string{"write:data:x"}, 403},
		// What the giver holds does not matter, only what it hands on.
		{"inside the limit", giver, second, []string{"read:data:x"}, 200},
		{"handed-on access inside the limit", held, late, []string{"read:data:x"}, 200},
	} {
		t.Run(tc.name, func(t *testing.T) {
			seen := len(b.log.Events())
			got := b.askHandOn(t, tc.from, tc.to, 60, tc.scope...)
			if got.Code != tc.want {
				t.Fatalf("answer = %d %s, want %d", got.Code, got.body, tc.want)
			}
			if tc.want == http.StatusOK {
				if c := b.claims(t, got.Token); !slices.Equal(c.Scope, tc.scope) {
					t.Errorf("scope = %v, want %v", c.Scope, tc.scope)
				}
				return
			}
			if got.ErrorCode != "scope_violation" || got.Detail != "delegated scope exceeds the app's current limit" || got.Token != "" {
				t.Errorf("answer = %s", got.body)
			}
			ev := b.log.Events()[seen:]
			want := "delegation refused | caller=" + tc.from.id + " | target=" + tc.to.id +
				" | scope exceeds the app's current limit | requested=" + list(tc.scope) + " | app_limit=[read:data:*] | app_id=" + id +
				" | jti=" + b.claims(t, tc.from.tok).Jti
			if len(ev) != 1 || ev[0].EventType != audit.EventDelegationAttenuationViolation || ev[0].Outcome != "denied" ||
				ev[0].AgentID != tc.from.id || ev[0].Detail != want {
				t.Errorf("entries = %+v\nwant one: %s", ev, want)
			}
		})
	}
}

func TestLoweredLimit_Lifetime(t *testing.T) {
	b := newBroker(t)
	id := b.limited(t, "brief", "read:data:*")
	a, peer := b.agent(t, id), b.agent(t, id)
	handOn := func(ask, want int) {
		t.Helper()
		if got := b.askHandOn(t, a, peer, ask, "read:data:*"); got.Code != http.StatusOK || got.ExpiresIn != want {
			t.Errorf("handing on for %d = %d, %d seconds, want %d", ask, got.Code, got.ExpiresIn, want)
		}
	}
	renew := func(want int) {
		t.Helper()
		got := b.askRenew(t, a)
		if got.Code != http.StatusOK || got.ExpiresIn != want {
			t.Fatalf("renew = %d, %d seconds, want 200 and %d", got.Code, got.ExpiresIn, want)
		}
		if c := b.claims(t, got.Token); c.Exp-c.Iat != int64(want) {
			t.Errorf("the token lasts %d seconds, the answer said %d", c.Exp-c.Iat, want)
		}
		a.tok = got.Token
	}
	set := func(ttl int) {
		t.Helper()
		if err := b.st.UpdateAppTTL(id, ttl); err != nil { // the store, so that 0 can be tested too
			t.Fatal(err)
		}
	}

	set(0) // no limit stored: the token's own lifetime counts, as at sign-up
	renew(300)
	handOn(200, 200)
	set(100)
	handOn(200, 100) // longer than the app's: shortened, not refused
	handOn(0, 60)    // none asked for: the default
	handOn(30, 30)
	renew(100)
	handOn(86400, 100)
	set(1800)
	renew(100) // raising the limit does not give a running agent more time
}

// The change lands after the check and before the new token: that renewal still
// goes through, like one that finished a moment earlier, and is the last one.
func TestLoweredLimit_MidRenewal(t *testing.T) {
	b := newBroker(t)
	id := b.limited(t, "midway", "read:data:*", "write:data:*")
	a := b.agentWith(t, id, "task", 300, "write:data:*")
	b.saves.onSave = func() { b.setLimit(t, id, "read:data:*") }
	a.tok = must(t, "the renewal under way")(b.renew(t, a))
	if got := b.askRenew(t, a); got.Code != http.StatusForbidden {
		t.Errorf("the next renewal = %d, want 403", got.Code)
	}
}

func TestLoweredLimit_RaisedAgain(t *testing.T) {
	b := newBroker(t)
	id := b.limited(t, "changing", "read:data:*", "write:data:*")
	a := b.agentWith(t, id, "task", 300, "write:data:*")
	b.setLimit(t, id, "read:data:*")
	if got := b.askRenew(t, a); got.Code != http.StatusForbidden {
		t.Fatalf("renew = %d, want 403", got.Code)
	}
	b.setLimit(t, id, "read:data:*", "write:data:*")
	must(t, "the same token renews once the limit allows it")(b.renew(t, a))
}

// The database fails: no new token, nothing canceled, and the same token renews
// once the database is back.
func TestCurrentLimit_NotReadable(t *testing.T) {
	b := newBroker(t)
	id := b.limited(t, "waiting", "read:data:*")
	a, peer := b.agent(t, id), b.agent(t, id)
	b.st.Close()
	jti := b.claims(t, a.tok).Jti

	for i, tc := range []struct {
		got                answer
		kind, detailBefore string
	}{
		{b.askRenew(t, a), audit.EventTokenRenewalFailed, "token renewal refused for agent=" + a.id},
		{b.askHandOn(t, a, peer, 60, "read:data:*"), audit.EventScopeViolation, "delegation refused | caller=" + a.id + " | target=" + peer.id},
	} {
		if tc.got.Code != http.StatusServiceUnavailable || tc.got.ErrorCode != "service_unavailable" ||
			tc.got.Detail != "the app's current limit could not be checked; retry" {
			t.Errorf("answer = %d %s", tc.got.Code, tc.got.body)
		}
		ev := b.log.Events()
		if len(ev) != 2 {
			t.Fatalf("%d entries, want 2: %+v", len(ev), ev)
		}
		want := tc.detailBefore + " | the app's current limit could not be checked | app_id=" + id + " | jti=" + jti
		if ev[i].EventType != tc.kind || ev[i].Outcome != "denied" || ev[i].Detail != want {
			t.Errorf("entry = %+v\nwant %s", ev[i], want)
		}
	}
	b = b.restart(t)
	must(t, "retry")(b.renew(t, a))
}

// Usually its agents' tokens are revoked and never get this far. This is what
// holds when that revocation was not saved, or the app has no record.
func TestCurrentLimit_AppRemoved(t *testing.T) {
	b := newBroker(t)
	id := b.limited(t, "gone", "read:data:*")
	a, peer := b.agent(t, id), b.agent(t, id)
	if err := b.st.UpdateAppStatus(id, "inactive"); err != nil {
		t.Fatal(err)
	}
	if got := b.askRenew(t, a); got.Code != http.StatusUnauthorized || got.Detail != "token renewal failed" {
		t.Errorf("renew = %d %s", got.Code, got.body)
	}
	b.onlyRefusal(t, a, audit.EventTokenRenewalFailed, "token renewal refused for agent="+a.id+
		" | the app was removed | app_id="+id+" | jti="+b.claims(t, a.tok).Jti)
	if got := b.askHandOn(t, a, peer, 60, "read:data:*"); got.Code != http.StatusForbidden || got.ErrorCode != "forbidden" ||
		got.Detail != "the receiving agent, its task or the access being handed on has been revoked" {
		t.Errorf("hand-on = %d %s", got.Code, got.body)
	}

	c := *b.claims(t, a.tok)
	unknown, err := b.tkn.Issue(token.IssueReq{Sub: c.Sub, Scope: c.Scope, AppId: "app-nobody", TTL: 60, StartSession: true, Cnf: c.Cnf})
	if err != nil {
		t.Fatal(err)
	}
	a.tok = unknown.AccessToken
	if got := b.askRenew(t, a); got.Code != http.StatusUnauthorized {
		t.Errorf("app without a record: renew = %d, want 401", got.Code)
	}
}

// A token that names no app has no app limit to be held to.
func TestCurrentLimit_TokenWithoutApp(t *testing.T) {
	b := newBroker(t)
	a, peer := b.agent(t, ""), b.agent(t, "")
	if got := b.askHandOn(t, a, peer, 120, "read:data:*"); got.Code != http.StatusOK || got.ExpiresIn != 120 {
		t.Errorf("hand-on = %d %s", got.Code, got.body)
	}
	if got := b.askRenew(t, a); got.Code != http.StatusOK || got.ExpiresIn != 300 {
		t.Errorf("renew = %d %s", got.Code, got.body)
	}

	// Issued before tokens named their app. Renewal knows no app to ask; handing
	// on reads the app from the broker's own record of the giver.
	id := b.limited(t, "older", "read:data:*", "write:data:*")
	old, target := b.agentWith(t, id, "task", 300, "write:data:*"), b.agent(t, id)
	c := b.claims(t, old.tok)
	unnamed, err := b.tkn.Issue(token.IssueReq{Sub: c.Sub, Scope: c.Scope, TTL: 300, StartSession: true, Cnf: c.Cnf})
	if err != nil {
		t.Fatal(err)
	}
	old.tok = unnamed.AccessToken
	b.setLimit(t, id, "read:data:*")
	if got := b.askHandOn(t, old, target, 60, "write:data:*"); got.Code != http.StatusForbidden {
		t.Errorf("hand-on above the recorded app's limit = %d, want 403", got.Code)
	}
	must(t, "renew without the claim")(b.renew(t, old))
}

// The operator who lowered a limit looks up which of the app's agents hit it.
func TestLoweredLimit_FoundByAgentAndByApp(t *testing.T) {
	b := newBroker(t)
	id, other := b.limited(t, "lowered", "read:data:*", "write:data:*"), b.limited(t, "other", "read:data:*", "write:data:*")
	a, peer := b.agentWith(t, id, "task", 300, "write:data:*"), b.agent(t, id)
	stranger := b.agentWith(t, other, "task", 300, "write:data:*")
	b.setLimit(t, id, "read:data:*")
	b.setLimit(t, other, "read:data:*")
	b.askRenew(t, a)
	b.askHandOn(t, a, peer, 60, "write:data:*")
	b.askRenew(t, stranger)
	for who, want := range map[string]int{a.id: 2, "app:" + id: 2, "app:" + other: 1, stranger.id: 1, peer.id: 0, "app:" + id[1:]: 0} {
		if _, n := b.log.Query(audit.QueryFilters{AgentID: who, Outcome: "denied"}); n != want {
			t.Errorf("search by %s finds %d, want %d", who, n, want)
		}
	}
}
