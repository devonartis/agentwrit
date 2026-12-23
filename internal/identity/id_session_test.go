// SPDX-License-Identifier: LicenseRef-PolyForm-Internal-Use-1.0.0

package identity

import (
	"crypto/ed25519"
	"crypto/rand"
	"fmt"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/devonartis/agentwrit/internal/audit"
	"github.com/devonartis/agentwrit/internal/cfg"
	"github.com/devonartis/agentwrit/internal/store"
	"github.com/devonartis/agentwrit/internal/token"
)

// TestRegister_StartsSession pins P0-3: registration is where a session
// starts. A launch token allowing 600 s under a 120 s session limit gives a
// first token shortened to the session end (D3), with a sid, and the
// token_issued audit entry states the real lifetime and the sid (D-E).
func TestRegister_StartsSession(t *testing.T) {
	sqlStore := store.NewSqlStore()
	if err := sqlStore.InitDB(filepath.Join(t.TempDir(), "test.db")); err != nil {
		t.Fatalf("InitDB: %v", err)
	}
	t.Cleanup(func() { sqlStore.Close() })
	if err := sqlStore.SaveApp(store.AppRecord{AppID: "app-1", Name: "a", ClientID: "c", ClientSecretHash: "h", Status: "active", ScopeCeiling: []string{"read:data:*", "write:data:*"}, TokenTTL: 1800}); err != nil {
		t.Fatalf("SaveApp: %v", err)
	}
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatalf("generate key: %v", err)
	}
	c := cfg.Cfg{LogLevel: "quiet", TrustDomain: "test.local", Issuer: "test-issuer", DefaultTTL: 300, MaxSessionTTL: 120}
	tknSvc := token.NewTknSvc(priv, pub, c)
	auditLog := audit.NewAuditLog(nil)
	idSvc := NewIdSvc(sqlStore, tknSvc, "test.local", auditLog, "")

	const lt = "p03-session-launch-token-0001"
	if err := sqlStore.SaveLaunchToken(store.LaunchTokenRecord{
		OrchID: "orch-lt", TaskID: "task-lt",
		Token: lt, AgentName: "a", AllowedScope: []string{"read:data:*"}, MaxTTL: 600, SingleUse: true,
		CreatedAt: time.Now(), ExpiresAt: time.Now().Add(30 * time.Second), CreatedBy: "app:app-1", AppID: "app-1",
	}); err != nil {
		t.Fatalf("save launch token: %v", err)
	}
	nonce := sqlStore.CreateNonce()
	_, agentPriv, _ := ed25519.GenerateKey(rand.Reader)
	pubB64, sigB64 := signNonce(t, nonce, agentPriv)

	resp, err := idSvc.Register(RegisterReq{
		LaunchToken: lt, Nonce: nonce, PublicKey: pubB64, Signature: sigB64,
		RequestedScope: []string{"read:data:x"},
	})
	if err != nil {
		t.Fatalf("Register: %v", err)
	}
	if resp.ExpiresIn > 120 {
		t.Errorf("expires_in = %d, want at most the 120 s session", resp.ExpiresIn)
	}
	claims, err := tknSvc.Verify(resp.AccessToken)
	if err != nil {
		t.Fatalf("Verify: %v", err)
	}
	if claims.Sid == "" {
		t.Error("registered token has no sid")
	}
	if claims.SessionExp != claims.Iat+120 {
		t.Errorf("session_exp = %d, want iat+120 = %d", claims.SessionExp, claims.Iat+120)
	}
	if claims.Exp != claims.SessionExp {
		t.Errorf("exp %d, want the session end %d", claims.Exp, claims.SessionExp)
	}

	var detail string
	for _, e := range auditLog.Events() {
		if e.EventType == "token_issued" {
			detail = e.Detail
		}
	}
	if detail == "" {
		t.Fatal("no token_issued audit entry")
	}
	for _, want := range []string{fmt.Sprintf("ttl=%d", resp.ExpiresIn), "sid=" + claims.Sid} {
		if !strings.Contains(detail, want) {
			t.Errorf("token_issued detail %q does not contain %q", detail, want)
		}
	}
	if strings.Contains(detail, "ttl=600") {
		t.Errorf("token_issued detail still states the launch token's 600 s: %q", detail)
	}
}
