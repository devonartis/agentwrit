// SPDX-License-Identifier: LicenseRef-PolyForm-Internal-Use-1.0.0

package identity

import (
	"crypto/ed25519"
	"crypto/rand"
	"errors"
	"testing"
	"time"

	"github.com/devonartis/agentwrit/internal/audit"
	"github.com/devonartis/agentwrit/internal/store"
)

func saveLimitedApp(t *testing.T, s *store.SqlStore, id string) string {
	t.Helper()
	if err := s.SaveApp(store.AppRecord{AppID: id, Name: id, ClientID: id, ClientSecretHash: "h", Status: "active",
		ScopeCeiling: []string{"read:data:*", "write:data:*"}, TokenTTL: 1800}); err != nil {
		t.Fatal(err)
	}
	lt := "lt-" + id
	if err := s.SaveLaunchToken(store.LaunchTokenRecord{Token: lt, AgentName: "a", OrchID: "orch-lt", TaskID: "task-lt",
		AppID: id, AllowedScope: []string{"read:data:*", "write:data:*"}, MaxTTL: 300,
		ExpiresAt: time.Now().Add(30 * time.Second)}); err != nil {
		t.Fatal(err)
	}
	return lt
}

func limitReq(t *testing.T, s *store.SqlStore, lt string, scope ...string) RegisterReq {
	t.Helper()
	nonce := s.CreateNonce()
	_, priv, _ := ed25519.GenerateKey(rand.Reader)
	pubB64, sigB64 := signNonce(t, nonce, priv)
	return RegisterReq{LaunchToken: lt, Nonce: nonce, PublicKey: pubB64, Signature: sigB64, RequestedScope: scope}
}

// The app's limit as it is now, not as it was when the launch token was made,
// bounds the agent.
func TestRegister_NarrowedScopeLimit(t *testing.T) {
	idSvc, s, al := setupIdSvc(t)
	lt := saveLimitedApp(t, s, "app-narrow")
	if err := s.UpdateAppCeiling("app-narrow", []string{"read:data:*"}); err != nil {
		t.Fatal(err)
	}

	if _, err := idSvc.Register(limitReq(t, s, lt, "write:data:x")); !errors.Is(err, ErrScopeViolation) {
		t.Fatalf("err = %v, want ErrScopeViolation", err)
	}
	denied := 0
	for _, e := range al.Events() {
		if e.EventType == "registration_policy_violation" && e.Outcome == "denied" && e.TaskID == "task-lt" {
			denied++
		}
	}
	if denied != 1 {
		t.Errorf("refusals on the record = %d, want 1", denied)
	}
	if _, err := idSvc.Register(limitReq(t, s, lt, "read:data:x")); err != nil {
		t.Errorf("same launch token inside the new limit: %v", err)
	}
}

func TestRegister_LoweredTokenTTL(t *testing.T) {
	idSvc, s, _ := setupIdSvc(t)
	lt := saveLimitedApp(t, s, "app-short")
	if err := s.UpdateAppTTL("app-short", 60); err != nil {
		t.Fatal(err)
	}
	resp, err := idSvc.Register(limitReq(t, s, lt, "read:data:x"))
	if err != nil {
		t.Fatal(err)
	}
	if resp.ExpiresIn > 60 {
		t.Errorf("expires_in = %d, want at most the app's 60", resp.ExpiresIn)
	}
}

func TestRegister_LimitNarrowedMidway(t *testing.T) {
	idSvc, s, _ := setupIdSvc(t)
	lt := saveLimitedApp(t, s, "app-midway")
	idSvc.auditLog = audit.NewAuditLog(removeOnRegistered{func() error {
		return s.UpdateAppCeiling("app-midway", []string{"read:data:*"})
	}})
	if _, err := idSvc.Register(limitReq(t, s, lt, "write:data:x")); !errors.Is(err, ErrScopeViolation) {
		t.Fatalf("err = %v, want ErrScopeViolation", err)
	}
}
