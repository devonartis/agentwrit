package deleg

import (
	"errors"
	"testing"

	"github.com/devonartis/agentwrit/internal/token"
)

// An app is one customer's boundary: its agents' access stays inside it.
func TestDelegate_StaysInsideOneApp(t *testing.T) {
	const giver = "spiffe://test/agent/o/t/giver"
	const receiver = "spiffe://test/agent/o/t/receiver"
	tests := []struct {
		name                 string
		giverApp             string
		receiverApp          string
		giverUnknown, wantOK bool
	}{
		{name: "same app", giverApp: "app-a", receiverApp: "app-a", wantOK: true},
		{name: "another app", giverApp: "app-a", receiverApp: "app-b"},
		{name: "receiver has an app, giver none", receiverApp: "app-b"},
		{name: "giver has no record", receiverApp: "app-b", giverUnknown: true},
		{name: "giver has no record, receiver no app", giverUnknown: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			delegSvc, tknSvc, st := newTestDelegSvc(t)
			saveInApp := func(id, appID string) {
				registerAgent(t, st, id)
				rec, err := st.GetAgent(id)
				if err != nil {
					t.Fatalf("get agent: %v", err)
				}
				rec.AppID = appID
			}
			if !tc.giverUnknown {
				saveInApp(giver, tc.giverApp)
			}
			saveInApp(receiver, tc.receiverApp)
			iss, err := tknSvc.Issue(token.IssueReq{Sub: giver, Scope: []string{"read:data:*"}, TTL: 300})
			if err != nil {
				t.Fatalf("issue: %v", err)
			}
			_, err = delegSvc.Delegate(iss.Claims, DelegReq{DelegateTo: receiver, Scope: []string{"read:data:*"}})
			if tc.wantOK && err != nil {
				t.Fatalf("delegate: %v", err)
			}
			if !tc.wantOK && !errors.Is(err, ErrDelegateNotFound) {
				t.Fatalf("err = %v, want ErrDelegateNotFound", err)
			}
		})
	}
}
