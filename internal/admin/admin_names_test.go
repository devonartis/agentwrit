// SPDX-License-Identifier: LicenseRef-PolyForm-Internal-Use-1.0.0

package admin

import (
	"errors"
	"strings"
	"testing"
)

func TestCreateLaunchToken_RequiresTaskNames(t *testing.T) {
	cases := []struct {
		name, orch, task string
		ok               bool
	}{
		{"both", "orch-1", "task.1_a", true},
		{"no orch", "", "task-1", false},
		{"no task", "orch-1", "", false},
		{"slash", "orch-1", "a/b", false},
		{"space", "my orch", "task-1", false},
		{"dot dot", "orch-1", "..", false},
		{"128 characters", "orch-1", strings.Repeat("a", 128), true},
		{"129 characters", "orch-1", strings.Repeat("a", 129), false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			svc := newTestAdminSvc(t)
			resp, err := svc.CreateLaunchToken(CreateLaunchTokenReq{
				AgentName: "a", AllowedScope: []string{"read:data:*"}, OrchID: tc.orch, TaskID: tc.task,
			}, "app:x", "x", 300)
			if !tc.ok {
				if !errors.Is(err, ErrLaunchTokenNames) {
					t.Fatalf("err = %v, want ErrLaunchTokenNames", err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			rec, err := svc.store.GetLaunchToken(resp.LaunchToken)
			if err != nil {
				t.Fatal(err)
			}
			if rec.OrchID != tc.orch || rec.TaskID != tc.task {
				t.Errorf("stored %q/%q", rec.OrchID, rec.TaskID)
			}
		})
	}
}
