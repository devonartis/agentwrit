// SPDX-License-Identifier: LicenseRef-PolyForm-Internal-Use-1.0.0

package revoke

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/devonartis/agentwrit/internal/token"
)

// mockRevStore implements RevocationStore for testing. Set err to make the
// save fail the way a locked database does; nothing is stored while it is set.
type mockRevStore struct {
	saved []struct{ Level, Target string }
	err   error
}

func (m *mockRevStore) SaveRevocation(level, target string) error {
	if m.err != nil {
		return m.err
	}
	m.saved = append(m.saved, struct{ Level, Target string }{level, target})
	return nil
}

// nopRevStore is a no-op RevocationStore for tests that don't need persistence.
type nopRevStore struct{}

func (nopRevStore) SaveRevocation(_, _ string) error { return nil }

func TestNewRevSvc_NilStorePanics(t *testing.T) {
	defer func() {
		r := recover()
		if r == nil {
			t.Fatal("NewRevSvc(nil) should panic")
		}
		msg, ok := r.(string)
		if !ok || !strings.Contains(msg, "must not be nil") {
			t.Errorf("panic = %v, want 'must not be nil'", r)
		}
	}()
	NewRevSvc(nil)
}

func TestRevoke_PersistsToStore(t *testing.T) {
	ms := &mockRevStore{}
	svc := NewRevSvc(ms)

	_, err := svc.Revoke("token", "jti-abc")
	if err != nil {
		t.Fatal(err)
	}

	if len(ms.saved) != 1 {
		t.Fatalf("expected 1 save call, got %d", len(ms.saved))
	}
	if ms.saved[0].Level != "token" || ms.saved[0].Target != "jti-abc" {
		t.Fatalf("unexpected save: %+v", ms.saved[0])
	}
}

func TestRevSvc_LoadFromEntries(t *testing.T) {
	svc := NewRevSvc(nopRevStore{})
	entries := []struct{ Level, Target string }{
		{"token", "jti-1"},
		{"agent", "agent-a"},
		{"task", "task-1"},
		{"chain", "chain-root"},
	}
	svc.LoadFromEntries(entries)

	claims := &token.TknClaims{Jti: "jti-1", Sub: "agent-a"}
	if !svc.IsRevoked(claims) {
		t.Fatal("expected revoked by JTI")
	}
}

func TestRevoke_InvalidLevel(t *testing.T) {
	svc := NewRevSvc(nopRevStore{})
	_, err := svc.Revoke("invalid", "target")
	if err != ErrInvalidLevel {
		t.Fatalf("expected ErrInvalidLevel, got %v", err)
	}
}

func TestRevoke_MissingTarget(t *testing.T) {
	svc := NewRevSvc(nopRevStore{})
	for _, level := range []string{"token", "agent", "task", "chain"} {
		_, err := cancel(svc, level, "app-a", "")
		if err != ErrMissingTarget {
			t.Fatalf("level %q: expected ErrMissingTarget, got %v", level, err)
		}
	}
}

func TestRevoke_AllLevels(t *testing.T) {
	svc := NewRevSvc(nopRevStore{})
	for _, level := range []string{"token", "agent", "task", "chain"} {
		n, err := cancel(svc, level, "app-a", "target-"+level)
		if err != nil {
			t.Fatalf("level %q: unexpected error: %v", level, err)
		}
		if n != 1 {
			t.Fatalf("level %q: expected count 1, got %d", level, n)
		}
	}
}

func TestIsRevoked_Token(t *testing.T) {
	svc := NewRevSvc(nopRevStore{})
	claims := &token.TknClaims{Jti: "jti-1", Sub: "agent-a"}

	if svc.IsRevoked(claims) {
		t.Fatal("should not be revoked before any revocation")
	}

	_, _ = svc.Revoke("token", "jti-1") //nolint:errcheck // test setup: error checked in dedicated test
	if !svc.IsRevoked(claims) {
		t.Fatal("should be revoked after token-level revocation")
	}
}

func TestIsRevoked_Agent(t *testing.T) {
	svc := NewRevSvc(nopRevStore{})
	claims := &token.TknClaims{Jti: "jti-2", Sub: "spiffe://example/agent/a"}

	_, _ = svc.Revoke("agent", "spiffe://example/agent/a") //nolint:errcheck // test setup
	if !svc.IsRevoked(claims) {
		t.Fatal("should be revoked after agent-level revocation")
	}
}

func TestIsRevoked_Task(t *testing.T) {
	svc := NewRevSvc(nopRevStore{})
	claims := &token.TknClaims{Jti: "jti-3", Sub: "agent-b", TaskId: "task-42", AppId: "app-a"}

	_, _ = svc.RevokeTask("app-a", "task-42") //nolint:errcheck // test setup
	if !svc.IsRevoked(claims) {
		t.Fatal("should be revoked after task-level revocation")
	}
}

func TestIsRevoked_Chain(t *testing.T) {
	svc := NewRevSvc(nopRevStore{})
	rootAgent := "spiffe://example/agent/root"

	// Simulate a 2-level delegation chain: root → mid → leaf.
	// DelegChain[0].Agent is the root delegator.
	claims := &token.TknClaims{
		Jti: "leaf-jti",
		Sub: "spiffe://example/agent/leaf",
		DelegChain: []token.DelegRecord{
			{Agent: rootAgent, Scope: []string{"read:res:*"}, DelegatedAt: time.Now()},
			{Agent: "spiffe://example/agent/mid", Scope: []string{"read:res:*"}, DelegatedAt: time.Now()},
		},
	}

	if svc.IsRevoked(claims) {
		t.Fatal("should not be revoked before chain revocation")
	}

	// Revoke the chain by the root delegator's agent ID.
	_, _ = svc.Revoke("chain", rootAgent) //nolint:errcheck // test setup

	if !svc.IsRevoked(claims) {
		t.Fatal("delegated token should be revoked after chain-level revocation of root agent")
	}
}

// A chain cancel stops the tree that starts at the target's own access: the
// target's own token and everything handed down from it (private #27).
func TestIsRevoked_ChainTree(t *testing.T) {
	const a, b, c, e = "agent-a", "agent-b", "agent-c", "agent-e"
	rec := func(agents ...string) []token.DelegRecord {
		out := make([]token.DelegRecord, len(agents))
		for i, ag := range agents {
			out[i] = token.DelegRecord{Agent: ag, Scope: []string{"read:res:*"}, DelegatedAt: time.Now()}
		}
		return out
	}

	tests := []struct {
		name   string
		target string
		sub    string
		chain  []token.DelegRecord
		want   bool
	}{
		{"root's own token", a, a, nil, true},
		{"handed on by the root", a, b, rec(a), true},
		{"two hops from the root", a, c, rec(a, b), true},
		{"unrelated agent", a, e, nil, false},
		{"received by the target from another agent", a, a, rec(e), false},
		{"downstream agent's own token", a, b, nil, false},
		{"middle target: its own token", b, b, nil, true},
		{"middle target: handed on from its own token", b, c, rec(b), true},
		{"middle target: what it was given", b, b, rec(a), false},
		{"middle target: what it passed on from that", b, c, rec(a, b), false},
		{"middle target: the root above it", b, a, nil, false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			claims := &token.TknClaims{Jti: "j", Sub: tc.sub, DelegChain: tc.chain}

			live := NewRevSvc(nopRevStore{})
			_, _ = live.Revoke("chain", tc.target) //nolint:errcheck // test setup
			if got := live.IsRevoked(claims); got != tc.want {
				t.Errorf("after cancel: IsRevoked = %v, want %v", got, tc.want)
			}

			restarted := NewRevSvc(nopRevStore{})
			restarted.LoadFromEntries([]struct{ Level, Target string }{{"chain", tc.target}})
			if got := restarted.IsRevoked(claims); got != tc.want {
				t.Errorf("after reload: IsRevoked = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestIsRevoked_ChainSubDelegation(t *testing.T) {
	svc := NewRevSvc(nopRevStore{})
	rootAgent := "spiffe://example/agent/root"

	// A sub-delegation (3 levels) still has the root as DelegChain[0].Agent.
	claims := &token.TknClaims{
		Jti: "sub-deleg-jti",
		Sub: "spiffe://example/agent/deep",
		DelegChain: []token.DelegRecord{
			{Agent: rootAgent, Scope: []string{"read:res:*"}, DelegatedAt: time.Now()},
			{Agent: "spiffe://example/agent/mid", Scope: []string{"read:res:*"}, DelegatedAt: time.Now()},
			{Agent: "spiffe://example/agent/leaf", Scope: []string{"read:res:*"}, DelegatedAt: time.Now()},
		},
	}

	_, _ = svc.Revoke("chain", rootAgent) //nolint:errcheck // test setup

	if !svc.IsRevoked(claims) {
		t.Fatal("sub-delegated token should be revoked when root is chain-revoked")
	}
}

func TestIsRevoked_ChainWrongRoot(t *testing.T) {
	svc := NewRevSvc(nopRevStore{})

	// Revoke a different root — should not affect this chain.
	claims := &token.TknClaims{
		Jti: "other-jti",
		Sub: "spiffe://example/agent/leaf",
		DelegChain: []token.DelegRecord{
			{Agent: "spiffe://example/agent/root-A", Scope: []string{"read:res:*"}, DelegatedAt: time.Now()},
		},
	}

	_, _ = svc.Revoke("chain", "spiffe://example/agent/root-B") //nolint:errcheck // test setup

	if svc.IsRevoked(claims) {
		t.Fatal("chain revocation of a different root should not affect this token")
	}
}

func TestIsRevoked_EmptyDelegChainSkipsChainCheck(t *testing.T) {
	svc := NewRevSvc(nopRevStore{})

	claims := &token.TknClaims{
		Jti: "no-chain-jti",
		Sub: "spiffe://example/agent/solo",
	}

	// Revoke something at chain level — shouldn't match a non-delegated token.
	_, _ = svc.Revoke("chain", "no-chain-jti") //nolint:errcheck // test setup

	if svc.IsRevoked(claims) {
		t.Fatal("non-delegated token should not match chain revocation even if JTI matches target")
	}
}

// A cancel that cannot be saved must say so. The token is still blocked in
// memory so an operator's emergency cancel has some effect until the next
// restart (D1); the caller is told it is not permanent.
func TestRevoke_SaveFails_ReturnsErrNotSaved(t *testing.T) {
	cases := []struct {
		level, target string
		claims        *token.TknClaims
	}{
		{"token", "jti-1", &token.TknClaims{Jti: "jti-1"}},
		{"agent", "agent-1", &token.TknClaims{Sub: "agent-1"}},
		{"task", "task-1", &token.TknClaims{TaskId: "task-1", AppId: "app-a"}},
		{"chain", "root-1", &token.TknClaims{DelegChain: []token.DelegRecord{{Agent: "root-1"}}}},
	}
	for _, tc := range cases {
		t.Run(tc.level, func(t *testing.T) {
			ms := &mockRevStore{err: errors.New("database is locked")}
			svc := NewRevSvc(ms)

			n, err := cancel(svc, tc.level, "app-a", tc.target)

			if n != 0 {
				t.Errorf("count = %d, want 0", n)
			}
			if !errors.Is(err, ErrNotSaved) {
				t.Fatalf("err = %v, want ErrNotSaved", err)
			}
			if !svc.IsRevoked(tc.claims) {
				t.Error("token should stay blocked in memory when the save fails (D1)")
			}
		})
	}
}

func TestRevoke_SaveFails_RetrySucceeds(t *testing.T) {
	ms := &mockRevStore{err: errors.New("database is locked")}
	svc := NewRevSvc(ms)
	if _, err := svc.Revoke("token", "jti-1"); !errors.Is(err, ErrNotSaved) {
		t.Fatalf("first call err = %v, want ErrNotSaved", err)
	}

	ms.err = nil
	n, err := svc.Revoke("token", "jti-1")

	if err != nil || n != 1 {
		t.Fatalf("retry = (%d, %v), want (1, nil)", n, err)
	}
	if len(ms.saved) != 1 || ms.saved[0].Level != "token" || ms.saved[0].Target != "jti-1" {
		t.Fatalf("store holds %+v, want the one token entry", ms.saved)
	}
}

// Release and renewal save first and mark memory only after the save works
// (D2), so the caller can retry with a token that is still valid.
func TestRevokeByJTI_SaveFails_LeavesTokenValid(t *testing.T) {
	ms := &mockRevStore{err: errors.New("database is locked")}
	svc := NewRevSvc(ms)

	err := svc.RevokeByJTI("jti-x")

	if !errors.Is(err, ErrNotSaved) {
		t.Fatalf("err = %v, want ErrNotSaved", err)
	}
	if svc.IsRevoked(&token.TknClaims{Jti: "jti-x"}) {
		t.Error("token must stay valid when its cancel could not be saved (D2)")
	}
	if len(ms.saved) != 0 {
		t.Errorf("store holds %+v, want nothing", ms.saved)
	}
}

func TestRevokeByJTI_SaveWorks_MarksRevoked(t *testing.T) {
	ms := &mockRevStore{}
	svc := NewRevSvc(ms)

	if err := svc.RevokeByJTI("jti-y"); err != nil {
		t.Fatal(err)
	}

	if !svc.IsRevoked(&token.TknClaims{Jti: "jti-y"}) {
		t.Error("token should be revoked after a save that worked")
	}
	if len(ms.saved) != 1 || ms.saved[0].Level != "token" || ms.saved[0].Target != "jti-y" {
		t.Errorf("store holds %+v, want token/jti-y", ms.saved)
	}
}

func TestRevokeByJTI_EmptyJTI(t *testing.T) {
	ms := &mockRevStore{}
	svc := NewRevSvc(ms)

	err := svc.RevokeByJTI("")

	if err != ErrMissingTarget {
		t.Fatalf("err = %v, want ErrMissingTarget", err)
	}
	if len(ms.saved) != 0 {
		t.Errorf("store holds %+v, want nothing", ms.saved)
	}
}

// Canceling an agent also stops every token handed on through it, at any
// depth, and still does after the cancel list is reloaded.
func TestRevoke_AgentReachesHandedOnTokens(t *testing.T) {
	chain := func(ids ...string) []token.DelegRecord {
		var out []token.DelegRecord
		for _, id := range ids {
			out = append(out, token.DelegRecord{Agent: id})
		}
		return out
	}
	tests := []struct {
		name string
		sub  string
		via  []token.DelegRecord
		want bool
	}{
		{name: "the canceled agent itself", sub: "b", via: chain("a"), want: true},
		{name: "one step below", sub: "c", via: chain("a", "b"), want: true},
		{name: "several steps below", sub: "f", via: chain("a", "b", "c", "d", "e"), want: true},
		{name: "canceled agent started the chain", sub: "c", via: chain("b"), want: true},
		{name: "giver above", sub: "a"},
		{name: "same agents, not through it", sub: "c", via: chain("a")},
		{name: "unrelated agent", sub: "e"},
	}
	ms := &mockRevStore{}
	svc := NewRevSvc(ms)
	if _, err := svc.Revoke("agent", "b"); err != nil {
		t.Fatal(err)
	}
	restarted := NewRevSvc(nopRevStore{})
	restarted.LoadFromEntries(ms.saved)

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			claims := &token.TknClaims{Jti: "j", Sub: tc.sub, DelegChain: tc.via}
			if got := svc.IsRevoked(claims); got != tc.want {
				t.Errorf("IsRevoked = %v, want %v", got, tc.want)
			}
			if got := restarted.IsRevoked(claims); got != tc.want {
				t.Errorf("after reload IsRevoked = %v, want %v", got, tc.want)
			}
		})
	}
}

// ADR 030: the entry saved when an app is removed (agent level, app:<id>)
// also stops every token that names the app, and still does after a reload.
func TestRevoke_AppReachesItsAgents(t *testing.T) {
	const canceled = "app-a"
	handedOn := []token.DelegRecord{{Agent: "x"}, {Agent: "y"}}
	tests := []struct {
		name   string
		level  string
		target string
		claims token.TknClaims
		want   bool
	}{
		{"the app's own token", "agent", "app:" + canceled, token.TknClaims{Sub: "app:" + canceled}, true},
		{"its agent", "agent", "app:" + canceled, token.TknClaims{Sub: "x", AppId: canceled}, true},
		{"token handed on twice", "agent", "app:" + canceled, token.TknClaims{Sub: "z", AppId: canceled, DelegChain: handedOn}, true},
		{"another app's agent", "agent", "app:" + canceled, token.TknClaims{Sub: "x", AppId: "app-b"}, false},
		{"app whose ID starts the same", "agent", "app:" + canceled, token.TknClaims{Sub: "x", AppId: canceled + "b"}, false},
		{"agent token that names no app", "agent", "app:" + canceled, token.TknClaims{Sub: "x"}, false},
		{"operator token", "agent", "app:" + canceled, token.TknClaims{Sub: "admin"}, false},
		{"target is not an app entry", "agent", canceled, token.TknClaims{Sub: "x", AppId: canceled}, false},
		{"empty app entry stops nobody", "agent", "app:", token.TknClaims{Sub: "x"}, false},
		{"task named like the app entry", "task", "app:" + canceled, token.TknClaims{Sub: "x", AppId: canceled}, false},
		{"chain cancel on the app", "chain", "app:" + canceled, token.TknClaims{Sub: "x", AppId: canceled}, false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			ms := &mockRevStore{}
			svc := NewRevSvc(ms)
			if _, err := cancel(svc, tc.level, canceled, tc.target); err != nil {
				t.Fatal(err)
			}
			restarted := NewRevSvc(nopRevStore{})
			restarted.LoadFromEntries(ms.saved)
			tc.claims.Jti = "j"
			if got := svc.IsRevoked(&tc.claims); got != tc.want {
				t.Errorf("IsRevoked = %v, want %v", got, tc.want)
			}
			if got := restarted.IsRevoked(&tc.claims); got != tc.want {
				t.Errorf("after reload IsRevoked = %v, want %v", got, tc.want)
			}
		})
	}
}
