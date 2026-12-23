// SPDX-License-Identifier: LicenseRef-PolyForm-Internal-Use-1.0.0

package identity

import (
	"crypto/ed25519"
	"crypto/rand"
	"errors"
	"strings"
	"testing"
)

// The launch token's names, not the agent's, decide who the agent is.
func TestRegister_NamesComeFromLaunchToken(t *testing.T) {
	cases := []struct {
		name, orch, task string
		wantErr          error
	}{
		{"agent sends none", "", "", nil},
		{"agent sends the same", "orch-lt", "task-lt", nil},
		{"agent claims another task", "", "payroll", ErrNameMismatch},
		{"agent claims another orchestrator", "finance", "", ErrNameMismatch},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			idSvc, sqlStore, al := setupIdSvc(t)
			lt := createLaunchToken(t, sqlStore, []string{"read:data:*"})
			register := func(orch, task string) (*RegisterResp, error) {
				nonce := sqlStore.CreateNonce()
				_, priv, _ := ed25519.GenerateKey(rand.Reader)
				pubB64, sigB64 := signNonce(t, nonce, priv)
				return idSvc.Register(RegisterReq{
					LaunchToken: lt, Nonce: nonce, PublicKey: pubB64, Signature: sigB64,
					OrchID: orch, TaskID: task, RequestedScope: []string{"read:data:*"},
				})
			}
			resp, err := register(tc.orch, tc.task)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("err = %v, want %v", err, tc.wantErr)
			}
			if tc.wantErr != nil {
				for _, e := range al.Events() {
					if e.TaskID != "task-lt" && e.TaskID != "" {
						t.Errorf("audit filed under %q", e.TaskID)
					}
					if strings.Contains(e.Detail, "payroll") || strings.Contains(e.Detail, "finance") {
						t.Errorf("audit echoes the claimed name: %q", e.Detail)
					}
				}
				// A refusal does not use up the launch token.
				if resp, err = register("", ""); err != nil {
					t.Fatalf("launch token unusable after refusal: %v", err)
				}
			}
			if !strings.Contains(resp.AgentID, "/agent/orch-lt/task-lt/") {
				t.Errorf("agent id = %q", resp.AgentID)
			}
		})
	}
}
