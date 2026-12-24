// SPDX-License-Identifier: LicenseRef-PolyForm-Internal-Use-1.0.0

package audit

import (
	"slices"
	"testing"
)

// The detail texts here are written out, not built with the package's own
// helpers: entries in this form are in saved logs and must stay findable.
func TestQuery_FindsNamesInDetail(t *testing.T) {
	const giver = "spiffe://d/agent/o/task-a/giver"
	const taker = "spiffe://d/agent/o/task-b/taker"
	al := NewAuditLog(nil)
	record := func(kind, agent, task, detail string) string {
		al.Record(kind, agent, task, "o", detail)
		ev := al.Events()
		return ev[len(ev)-1].ID
	}
	handOff := record(EventDelegationCreated, taker, "task-a",
		"delegation from "+giver+" to "+taker+" scope=[read:data:x] depth=1 requested_ttl=0 ttl=60 giver_task=task-a receiver_task=task-b")
	older := record(EventDelegationCreated, taker, "task-a", "delegation from "+giver+" to "+taker+" scope=[read:data:x] depth=1")
	one := record(EventTokenRevokedAccess, taker, "task-a", "revoked token used | path=/v1/delegate | canceled_tasks=[task-b]")
	two := record(EventTokenRevokedAccess, taker, "task-a", "revoked token used | path=/v1/delegate | canceled_tasks=[task-b task-c]")
	own := record(EventTokenRevokedAccess, giver, "task-a", "revoked token used | path=/v1/delegate")
	// The made-up task is inside the caller's path, so it is inside quotes.
	path := "/x | canceled_tasks=[forged]"
	forged := record(EventTokenRevokedAccess, taker, "task-a", "revoked token used | path="+Value(path))
	both := record(EventTokenRevokedAccess, taker, "task-a", "revoked token used | path="+Value(path)+" | canceled_tasks=[task-b]")
	// Other events may hold the same words; only the two kinds above are read.
	record(EventScopeViolation, "", "", "delegation from "+giver+" to x")
	record(EventScopeViolation, "", "", "x | canceled_tasks=[task-b]")
	record(EventDelegationCreated, "x", "", "delegation refused | target=\"delegation from "+giver+" to x\"")

	tests := []struct {
		name    string
		filters QueryFilters
		want    []string
	}{
		{"giver", QueryFilters{AgentID: giver}, []string{handOff, older, own}},
		{"receiver", QueryFilters{AgentID: taker}, []string{handOff, older, one, two, forged, both}},
		{"giver, hand-offs only", QueryFilters{AgentID: giver, EventType: EventDelegationCreated}, []string{handOff, older}},
		{"start of the giver's ID", QueryFilters{AgentID: giver[:len(giver)-1]}, nil},
		{"giver and more", QueryFilters{AgentID: giver + " to " + taker}, nil},
		{"canceled task", QueryFilters{TaskID: "task-b"}, []string{one, two, both}},
		{"second canceled task", QueryFilters{TaskID: "task-c"}, []string{two}},
		{"the task the token names", QueryFilters{TaskID: "task-a"}, []string{handOff, older, one, two, own, forged, both}},
		{"part of a task name", QueryFilters{TaskID: "task"}, nil},
		{"both names of the list", QueryFilters{TaskID: "task-b task-c"}, nil},
		{"task made up in a path", QueryFilters{TaskID: "forged"}, nil},
		{"task made up in a path, with the quote", QueryFilters{TaskID: `forged]"`}, nil},
		{"canceled task and agent", QueryFilters{TaskID: "task-b", AgentID: giver}, nil},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			events, total := al.Query(tc.filters)
			var got []string
			for _, e := range events {
				got = append(got, e.ID)
			}
			if !slices.Equal(got, tc.want) || total != len(tc.want) {
				t.Errorf("found %v (total %d), want %v", got, total, tc.want)
			}
		})
	}
}
