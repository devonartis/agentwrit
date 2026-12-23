// SPDX-License-Identifier: LicenseRef-PolyForm-Internal-Use-1.0.0

package deleg

import (
	"testing"

	"github.com/devonartis/agentwrit/internal/revoke"
	"github.com/devonartis/agentwrit/internal/token"
)

type discardRevStore struct{}

func (discardRevStore) SaveRevocation(_, _ string) error { return nil }

// Tokens made by real hand-offs A -> B -> C -> D: cancelling B must stop
// B's, C's and D's tokens at verification, and leave A's working.
func TestDelegate_CancelMiddleAgentStopsLaterTokens(t *testing.T) {
	delegSvc, tknSvc, st := newTestDelegSvc(t)
	revSvc := revoke.NewRevSvc(discardRevStore{})
	tknSvc.SetRevoker(revSvc)

	ids := []string{
		"spiffe://test/agent/o/t/a",
		"spiffe://test/agent/o/t/b",
		"spiffe://test/agent/o/t/c",
		"spiffe://test/agent/o/t/d",
	}
	for _, id := range ids {
		registerAgent(t, st, id)
	}
	iss, err := tknSvc.Issue(token.IssueReq{Sub: ids[0], Scope: []string{"read:data:*"}, TTL: 300})
	if err != nil {
		t.Fatalf("issue: %v", err)
	}
	tokens := []string{iss.AccessToken}
	claims := iss.Claims
	for _, next := range ids[1:] {
		resp, err := delegSvc.Delegate(claims, DelegReq{DelegateTo: next, Scope: []string{"read:data:*"}})
		if err != nil {
			t.Fatalf("delegate to %s: %v", next, err)
		}
		if claims, err = tknSvc.Verify(resp.AccessToken); err != nil {
			t.Fatalf("verify token of %s: %v", next, err)
		}
		tokens = append(tokens, resp.AccessToken)
	}

	if _, err := revSvc.Revoke("agent", ids[1]); err != nil {
		t.Fatalf("revoke: %v", err)
	}

	for i, tok := range tokens {
		_, err := tknSvc.Verify(tok)
		if stopped, want := err != nil, i >= 1; stopped != want {
			t.Errorf("%s: stopped = %v, want %v (err %v)", ids[i], stopped, want, err)
		}
	}
}
