// SPDX-License-Identifier: LicenseRef-PolyForm-Internal-Use-1.0.0

package app_test

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/devonartis/agentwrit/internal/app"
	"github.com/devonartis/agentwrit/internal/audit"
	"github.com/devonartis/agentwrit/internal/authz"
	"github.com/devonartis/agentwrit/internal/authz/keyprooftest"
	"github.com/devonartis/agentwrit/internal/cfg"
	"github.com/devonartis/agentwrit/internal/deleg"
	"github.com/devonartis/agentwrit/internal/handler"
	"github.com/devonartis/agentwrit/internal/identity"
	"github.com/devonartis/agentwrit/internal/revoke"
	"github.com/devonartis/agentwrit/internal/store"
	"github.com/devonartis/agentwrit/internal/token"
)

// ADR 030: removing an app stops its agents and what they handed on. These
// tests use the real routes, registration and database, wired as
// cmd/broker/main.go does, because the agent records are lost at a restart and
// the tokens are not: only a restart shows whether the cancel really holds.

const (
	brokerURL  = "http://broker.test"
	serviceURL = "https://service.test/data"
)

// revStore saves cancels to the real database unless fail is set. onSave runs
// before each save, so a test can act while a renewal is under way.
type revStore struct {
	*store.SqlStore
	fail   bool
	onSave func()
}

func (s *revStore) SaveRevocation(level, target string) error {
	if s.onSave != nil {
		s.onSave()
	}
	if s.fail {
		return errors.New("disk busy")
	}
	return s.SqlStore.SaveRevocation(level, target)
}

type broker struct {
	h       http.Handler
	apps    *app.AppSvc
	ids     *identity.IdSvc
	tkn     *token.TknSvc
	revs    *revoke.RevSvc
	st      *store.SqlStore
	saves   *revStore
	log     *audit.AuditLog // renewals and hand-offs only
	dbPath  string
	signing ed25519.PrivateKey
}

// startBroker opens dbPath and reloads its cancels, like a broker start.
func startBroker(t *testing.T, dbPath string, signing ed25519.PrivateKey) *broker {
	t.Helper()
	st := store.NewSqlStore()
	if err := st.InitDB(dbPath); err != nil {
		t.Fatalf("InitDB: %v", err)
	}
	t.Cleanup(func() { st.Close() })
	entries, err := st.LoadAllRevocations()
	if err != nil {
		t.Fatalf("load cancels: %v", err)
	}
	saves := &revStore{SqlStore: st}
	revs := revoke.NewRevSvc(saves)
	for _, e := range entries {
		revs.LoadFromEntries([]struct{ Level, Target string }{{e.Level, e.Target}})
	}
	pub, ok := signing.Public().(ed25519.PublicKey)
	if !ok {
		t.Fatal("signing key has no Ed25519 public key")
	}
	tkn := token.NewTknSvc(signing, pub, cfg.Cfg{DefaultTTL: 300, TrustDomain: "test.local", MaxSessionTTL: 3600})
	tkn.SetRevoker(revs)
	public, err := url.Parse(brokerURL)
	if err != nil {
		t.Fatal(err)
	}
	proofs := authz.NewKeyProofChecker(st, nil, time.Now, public)
	mw := authz.NewValMw(tkn, nil, "")
	log := audit.NewAuditLog(nil)
	mux := http.NewServeMux()
	mux.Handle("POST /v1/token/validate", handler.NewValHdl(tkn, revs, proofs))
	mux.Handle("POST /v1/token/renew", mw.Wrap(handler.NewRenewHdl(tkn, st, log, proofs)))
	mux.Handle("POST /v1/delegate", mw.Wrap(handler.NewDelegHdl(deleg.NewDelegSvc(tkn, st, log, signing), proofs)))
	mux.Handle("POST /v1/revoke", mw.Wrap(mw.RequireScope("admin:revoke:*", handler.NewRevokeHdl(revs, nil, st))))
	return &broker{
		h: mux, tkn: tkn, revs: revs, st: st, saves: saves, log: log, dbPath: dbPath, signing: signing,
		apps: app.NewAppSvc(st, tkn, revs, nil, "", 1800),
		ids:  identity.NewIdSvc(st, tkn, "test.local", nil, ""),
	}
}

func newBroker(t *testing.T) *broker {
	t.Helper()
	_, signing, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	return startBroker(t, filepath.Join(t.TempDir(), "broker.db"), signing)
}

func (b *broker) restart(t *testing.T) *broker {
	t.Helper()
	b.st.Close()
	return startBroker(t, b.dbPath, b.signing)
}

func (b *broker) app(t *testing.T, name string) string {
	t.Helper()
	reg, err := b.apps.RegisterApp(name, []string{"read:data:*"}, "admin", 0)
	if err != nil {
		t.Fatalf("register app: %v", err)
	}
	return reg.AppID
}

type agent struct {
	id   string
	priv ed25519.PrivateKey
	tok  string
}

func (b *broker) agent(t *testing.T, appID string) agent {
	t.Helper()
	return b.agentOn(t, appID, "task")
}

// agentOn registers an agent of the app on the named task.
func (b *broker) agentOn(t *testing.T, appID, task string) agent {
	t.Helper()
	return b.agentWith(t, appID, task, 300, "read:data:*")
}

// agentWith registers an agent that holds scope for maxTTL seconds.
func (b *broker) agentWith(t *testing.T, appID, task string, maxTTL int, scope ...string) agent {
	t.Helper()
	a, err := b.signUpWith(t, appID, task, maxTTL, scope...)
	if err != nil {
		t.Fatalf("register agent: %v", err)
	}
	return a
}

// signUp is agentOn for a registration that may be refused.
func (b *broker) signUp(t *testing.T, appID, task string) (agent, error) {
	t.Helper()
	return b.signUpWith(t, appID, task, 300, "read:data:*")
}

// signUpWith is agentWith for a registration that may be refused.
func (b *broker) signUpWith(t *testing.T, appID, task string, maxTTL int, scope ...string) (agent, error) {
	t.Helper()
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	nonce := b.st.CreateNonce()
	signed, err := hex.DecodeString(nonce)
	if err != nil {
		t.Fatal(err)
	}
	lt := "lt-" + nonce
	if err := b.st.SaveLaunchToken(store.LaunchTokenRecord{
		Token: lt, AgentName: "a", OrchID: "orch", TaskID: task, AppID: appID,
		AllowedScope: scope, MaxTTL: maxTTL, ExpiresAt: time.Now().Add(30 * time.Second),
	}); err != nil {
		t.Fatal(err)
	}
	resp, err := b.ids.Register(identity.RegisterReq{
		LaunchToken: lt, Nonce: nonce, RequestedScope: scope,
		PublicKey: base64.StdEncoding.EncodeToString(pub),
		Signature: base64.StdEncoding.EncodeToString(ed25519.Sign(priv, signed)),
	})
	if err != nil {
		return agent{}, err
	}
	return agent{id: resp.AgentID, priv: priv, tok: resp.AccessToken}, nil
}

func (b *broker) post(path, body, auth, proof string) *httptest.ResponseRecorder {
	r := httptest.NewRequest(http.MethodPost, path, strings.NewReader(body))
	if auth != "" {
		r.Header.Set("Authorization", "DPoP "+auth)
		r.Header.Set(authz.ProofHeader, proof)
	}
	rec := httptest.NewRecorder()
	b.h.ServeHTTP(rec, r)
	return rec
}

// proof is a fresh proof of a's key for a POST to the broker.
func (b *broker) proof(a agent, path string) string {
	return keyprooftest.New(a.priv, http.MethodPost, brokerURL+path, a.tok, time.Now())
}

// asAgent calls a broker route with the agent's token and a fresh proof. It
// returns the status and the new token, if the answer holds one.
func (b *broker) asAgent(t *testing.T, a agent, path, body string) (int, string) {
	t.Helper()
	rec := b.post(path, body, a.tok, b.proof(a, path))
	var out struct {
		AccessToken string `json:"access_token"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatalf("%s: body not JSON: %v", path, err)
	}
	return rec.Code, out.AccessToken
}

func (b *broker) renew(t *testing.T, a agent) (int, string) {
	t.Helper()
	return b.asAgent(t, a, "/v1/token/renew", "")
}

func (b *broker) delegate(t *testing.T, from agent, to string) (int, string) {
	t.Helper()
	return b.asAgent(t, from, "/v1/delegate", `{"delegate_to":"`+to+`","scope":["read:data:*"],"ttl":120}`)
}

// valid asks the broker about a's token the way an outside service does.
func (b *broker) valid(t *testing.T, a agent) bool {
	t.Helper()
	body, err := json.Marshal(map[string]string{
		"token": a.tok, "method": http.MethodGet, "url": serviceURL,
		"proof": keyprooftest.New(a.priv, http.MethodGet, serviceURL, a.tok, time.Now()),
	})
	if err != nil {
		t.Fatal(err)
	}
	var out struct {
		Valid bool `json:"valid"`
	}
	if err := json.Unmarshal(b.post("/v1/token/validate", string(body), "", "").Body.Bytes(), &out); err != nil {
		t.Fatal(err)
	}
	return out.Valid
}

// appClaim reads app_id from the token itself, as a service that decodes it
// would. "(none)" means the token does not carry the claim.
func appClaim(t *testing.T, tok string) string {
	t.Helper()
	parts := strings.Split(tok, ".")
	if len(parts) != 3 {
		t.Fatal("not a JWT")
	}
	raw, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		t.Fatal(err)
	}
	var claims map[string]any
	if err := json.Unmarshal(raw, &claims); err != nil {
		t.Fatal(err)
	}
	id, ok := claims["app_id"].(string)
	if !ok {
		return "(none)"
	}
	return id
}

// must gives the token from a call that has to succeed.
func must(t *testing.T, what string) func(int, string) string {
	return func(code int, tok string) string {
		t.Helper()
		if code != http.StatusOK || tok == "" {
			t.Fatalf("%s: status %d", what, code)
		}
		return tok
	}
}

func TestRemovedApp_StopsItsAgentsAndWhatTheyHandedOn(t *testing.T) {
	b := newBroker(t)
	leaving, staying := b.app(t, "leaving"), b.app(t, "staying")

	first, second, third := b.agent(t, leaving), b.agent(t, leaving), b.agent(t, leaving)
	first.tok = must(t, "renew")(b.renew(t, first))
	handed := agent{id: second.id, priv: second.priv, tok: must(t, "delegate, depth 1")(b.delegate(t, first, second.id))}
	handedTwice := agent{id: third.id, priv: third.priv, tok: must(t, "delegate, depth 2")(b.delegate(t, handed, third.id))}
	other, otherPeer := b.agent(t, staying), b.agent(t, staying)
	otherHanded := agent{id: otherPeer.id, priv: otherPeer.priv, tok: must(t, "other app delegate")(b.delegate(t, other, otherPeer.id))}

	holders := []struct {
		name    string
		a       agent
		app     string
		stopped bool
	}{
		{"agent, renewed token", first, leaving, true},
		{"second agent's own token", second, leaving, true},
		{"handed-on token, depth 1", handed, leaving, true},
		{"handed-on token, depth 2", handedTwice, leaving, true},
		{"another app's agent", other, staying, false},
		{"another app's handed-on token", otherHanded, staying, false},
	}
	for _, h := range holders {
		if !b.valid(t, h.a) {
			t.Fatalf("before removal, %s: not valid", h.name)
		}
		if got := appClaim(t, h.a.tok); got != h.app {
			t.Errorf("%s: app_id = %s, want %s", h.name, got, h.app)
		}
	}

	if err := b.apps.DeregisterApp(leaving, "admin"); err != nil {
		t.Fatalf("remove: %v", err)
	}

	for _, phase := range []string{"at once", "after a restart"} {
		if phase == "after a restart" {
			b = b.restart(t)
		}
		for _, h := range holders {
			t.Run(phase+"/"+h.name, func(t *testing.T) {
				if got := b.valid(t, h.a); got == h.stopped {
					t.Errorf("valid = %v, want %v", got, !h.stopped)
				}
				if !h.stopped {
					return
				}
				if code, _ := b.renew(t, h.a); code != http.StatusUnauthorized {
					t.Errorf("renew = %d, want 401", code)
				}
				if code, _ := b.delegate(t, h.a, other.id); code != http.StatusUnauthorized {
					t.Errorf("delegate = %d, want 401", code)
				}
			})
		}
	}
	must(t, "another app's agent renews after all that")(b.renew(t, other))
}

// The broker forgets its agents at a restart; their tokens do not end there.
func TestRemovedApp_StopsAgentsFromBeforeARestart(t *testing.T) {
	b := newBroker(t)
	appID := b.app(t, "later")
	a := b.agent(t, appID)
	b = b.restart(t)
	if !b.valid(t, a) {
		t.Fatal("the agent must still work after the restart, or refusing it proves nothing")
	}
	if err := b.apps.DeregisterApp(appID, "admin"); err != nil {
		t.Fatalf("remove: %v", err)
	}
	if b.valid(t, a) {
		t.Error("still valid after its app was removed")
	}
	if code, _ := b.renew(t, a); code != http.StatusUnauthorized {
		t.Errorf("renew = %d, want 401", code)
	}
}

// removeOnRegistered removes the app while an agent's success is being written
// to the log: too late for the registration to be refused.
type removeOnRegistered struct{ remove func() error }

func (r removeOnRegistered) SaveAuditEvent(e audit.AuditEvent) error {
	if e.EventType == audit.EventAgentRegistered {
		return r.remove()
	}
	return nil
}

func TestRemovedApp_StopsAnAgentThatWasJustRegistering(t *testing.T) {
	b := newBroker(t)
	appID := b.app(t, "midway")
	var removed error
	b.ids = identity.NewIdSvc(b.st, b.tkn, "test.local", audit.NewAuditLog(removeOnRegistered{func() error {
		removed = b.apps.DeregisterApp(appID, "admin")
		return nil
	}}), "")
	a := b.agent(t, appID)
	if removed != nil {
		t.Fatalf("remove: %v", removed)
	}
	for _, phase := range []string{"at once", "after a restart"} {
		if phase == "after a restart" {
			b = b.restart(t)
		}
		if b.valid(t, a) {
			t.Errorf("%s: valid although its app was removed", phase)
		}
		if code, _ := b.renew(t, a); code != http.StatusUnauthorized {
			t.Errorf("%s: renew = %d, want 401", phase, code)
		}
	}
}

// A known limit: tokens issued before the claim existed do not name an app, so
// they behave as before. The operator cancels such an agent by its ID.
func TestRemovedApp_TokenWithoutTheClaim(t *testing.T) {
	b := newBroker(t)
	appID := b.app(t, "old")
	a := b.agent(t, appID)
	pub, ok := a.priv.Public().(ed25519.PublicKey)
	if !ok {
		t.Fatal("no public key")
	}
	issued, err := b.tkn.Issue(token.IssueReq{
		Sub: a.id, Scope: []string{"read:data:*"}, TTL: 300, StartSession: true,
		Cnf: &token.Cnf{Jkt: token.Thumbprint(pub)},
	})
	if err != nil {
		t.Fatal(err)
	}
	a.tok = issued.AccessToken
	if err := b.apps.DeregisterApp(appID, "admin"); err != nil {
		t.Fatalf("remove: %v", err)
	}
	a.tok = must(t, "renew without the claim")(b.renew(t, a))
	if got := appClaim(t, a.tok); got != "(none)" {
		t.Errorf("renewal added app_id %s", got)
	}
	if !b.valid(t, a) {
		t.Error("a token that names no app must behave as before")
	}
	if _, err := b.revs.Revoke("agent", a.id); err != nil {
		t.Fatal(err)
	}
	if b.valid(t, a) {
		t.Error("an agent cancel must still stop it")
	}
}

// A cancel that was not saved blocks the agents until the next restart only.
// The operator gets the error and removes the app again.
func TestRemovedApp_CancelNotSaved(t *testing.T) {
	b := newBroker(t)
	appID := b.app(t, "unsaved")
	a := b.agent(t, appID)

	b.saves.fail = true
	if err := b.apps.DeregisterApp(appID, "admin"); !errors.Is(err, revoke.ErrNotSaved) {
		t.Fatalf("err = %v, want ErrNotSaved", err)
	}
	if b.valid(t, a) {
		t.Error("the agent must be blocked at once even when the save fails")
	}

	b = b.restart(t)
	if !b.valid(t, a) {
		t.Fatal("an unsaved cancel cannot survive a restart; the error would be wrong")
	}
	if err := b.apps.DeregisterApp(appID, "admin"); err != nil {
		t.Fatalf("remove again: %v", err)
	}
	b = b.restart(t)
	if b.valid(t, a) {
		t.Error("after a saved removal the agent must stay blocked")
	}
}

// Only agent tokens name an app: an app's own token already does so in sub.
func TestAppTokenHasNoAppClaim(t *testing.T) {
	b := newBroker(t)
	reg, err := b.apps.RegisterApp("plain", []string{"read:data:*"}, "admin", 0)
	if err != nil {
		t.Fatal(err)
	}
	resp, err := b.apps.AuthenticateApp(reg.ClientID, reg.ClientSecret)
	if err != nil {
		t.Fatal(err)
	}
	if got := appClaim(t, resp.AccessToken); got != "(none)" {
		t.Errorf("app token carries app_id %s", got)
	}
}
