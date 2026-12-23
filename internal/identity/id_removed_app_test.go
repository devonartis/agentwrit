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

// A launch token outlives the app that made it only as a record: once the app
// is removed it registers nothing, and the refusal uses up nothing.
func TestRegister_RemovedApp(t *testing.T) {
	idSvc, sqlStore, al := setupIdSvc(t)
	if err := sqlStore.SaveApp(store.AppRecord{AppID: "app-gone", Name: "gone", ClientID: "c", ClientSecretHash: "h", Status: "active", ScopeCeiling: []string{"read:data:*", "write:data:*"}, TokenTTL: 1800}); err != nil {
		t.Fatal(err)
	}
	lt := "lt-removed-app"
	err := sqlStore.SaveLaunchToken(store.LaunchTokenRecord{
		Token: lt, AgentName: "a", OrchID: "orch-lt", TaskID: "task-lt", AppID: "app-gone",
		AllowedScope: []string{"read:data:*"}, MaxTTL: 300, ExpiresAt: time.Now().Add(30 * time.Second),
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := sqlStore.UpdateAppStatus("app-gone", "inactive"); err != nil {
		t.Fatal(err)
	}
	nonce := sqlStore.CreateNonce()
	_, priv, _ := ed25519.GenerateKey(rand.Reader)
	pubB64, sigB64 := signNonce(t, nonce, priv)
	req := RegisterReq{LaunchToken: lt, Nonce: nonce, PublicKey: pubB64, Signature: sigB64, RequestedScope: []string{"read:data:*"}}

	if _, err := idSvc.Register(req); !errors.Is(err, ErrAppRemoved) {
		t.Fatalf("err = %v, want ErrAppRemoved", err)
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
	// Neither the launch token nor the nonce was used.
	if err := sqlStore.UpdateAppStatus("app-gone", "active"); err != nil {
		t.Fatal(err)
	}
	if _, err := idSvc.Register(req); err != nil {
		t.Errorf("same request after the app is active again: %v", err)
	}
}

// removeOnRegistered removes the app while a registration is under way, at the
// last thing Register writes before it returns.
type removeOnRegistered struct{ remove func() error }

func (r removeOnRegistered) SaveAuditEvent(e audit.AuditEvent) error {
	if e.EventType == "agent_registered" {
		return r.remove()
	}
	return nil
}

func TestRegister_AppRemovedMidway(t *testing.T) {
	idSvc, sqlStore, _ := setupIdSvc(t)
	if err := sqlStore.SaveApp(store.AppRecord{AppID: "app-mid", Name: "mid", ClientID: "c-mid", ClientSecretHash: "h", Status: "active", ScopeCeiling: []string{"read:data:*", "write:data:*"}, TokenTTL: 1800}); err != nil {
		t.Fatal(err)
	}
	idSvc.auditLog = audit.NewAuditLog(removeOnRegistered{func() error { return sqlStore.UpdateAppStatus("app-mid", "inactive") }})
	lt := saveAppLaunchToken(t, sqlStore, "app-mid", store.LaunchTokenRecord{})

	if err := registerWith(t, idSvc, sqlStore, lt); !errors.Is(err, ErrAppRemoved) {
		t.Fatalf("err = %v, want ErrAppRemoved: no token once the app is removed", err)
	}
}
