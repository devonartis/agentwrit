// SPDX-License-Identifier: LicenseRef-PolyForm-Internal-Use-1.0.0

package audit

import (
	"slices"
	"strings"
	"testing"
	"time"
)

// The detail texts here are written out, not built with the package's own
// helpers: entries in this form are in saved logs and must stay findable.
func TestQuery_FindsNamesInDetail(t *testing.T) {
	const giver = "spiffe://d/agent/o/task-a/giver"
	const taker = "spiffe://d/agent/o/task-b/taker"
	al := NewAuditLog(nil)
	record := func(kind, agent, task, detail string) string {
		al.Record(kind, agent, task, "o", detail, WithOutcome("denied"))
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
	named := record(EventTokenRevokedAccess, taker, "task-a", "revoked token used | path=/v1/delegate | jti=0a1b | canceled_tasks=[task-b]")
	path := "/x | canceled_tasks=[forged]"
	forged := record(EventTokenRevokedAccess, taker, "task-a", "revoked token used | path="+Value(path)+" | jti=0a1b")
	both := record(EventTokenRevokedAccess, taker, "task-a", "revoked token used | path="+Value(path)+" | canceled_tasks=[task-b]")
	limited := record(EventTokenRenewalFailed, giver, "task-a", "token renewal refused | x | app_id=app-secret-1 | jti=0a1b")
	record(EventTokenAuthFailed, "", "", "path="+Value("/x | app_id=app-made-up | jti=0a1b"))
	record(EventTokenAuthFailed, "", "", "path="+Value("/x | app_id=app-made-up")+" | jti=0a1b")
	// Other events may hold the same words; only the two kinds above are read.
	record(EventScopeViolation, "", "", "delegation from "+giver+" to x")
	record(EventScopeViolation, "", "", "x | canceled_tasks=[task-b]")
	record(EventDelegationCreated, "x", "", "delegation refused | target=\"delegation from "+giver+" to x\"")

	tests := []struct {
		name    string
		filters QueryFilters
		want    []string
	}{
		{"giver", QueryFilters{AgentID: giver}, []string{handOff, older, own, limited}},
		{"app", QueryFilters{AgentID: "app:app-secret-1"}, []string{limited}},
		{"start of the app's ID", QueryFilters{AgentID: "app:app-secret"}, nil},
		{"app without the prefix", QueryFilters{AgentID: "app-secret-1"}, nil},
		{"app made up in a path", QueryFilters{AgentID: "app:app-made-up"}, nil},
		{"receiver", QueryFilters{AgentID: taker}, []string{handOff, older, one, two, named, forged, both}},
		{"giver, hand-offs only", QueryFilters{AgentID: giver, EventType: EventDelegationCreated}, []string{handOff, older}},
		{"start of the giver's ID", QueryFilters{AgentID: giver[:len(giver)-1]}, nil},
		{"giver and more", QueryFilters{AgentID: giver + " to " + taker}, nil},
		{"canceled task", QueryFilters{TaskID: "task-b"}, []string{one, two, named, both}},
		{"second canceled task", QueryFilters{TaskID: "task-c"}, []string{two}},
		{"the task the token names", QueryFilters{TaskID: "task-a"}, []string{handOff, older, one, two, own, named, forged, both, limited}},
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

// The text a giver search looks for is the same for every entry, so the number
// of entries must not change how often it is built.
func TestQuery_BuildsTheGiverTextOnce(t *testing.T) {
	allocs := func(entries int) float64 {
		al := NewAuditLog(nil)
		for range entries {
			al.Record(EventDelegationCreated, "taker", "task", "o", HandOff("giver", "taker"))
		}
		return testing.AllocsPerRun(20, func() { al.Query(QueryFilters{AgentID: "someone else"}) })
	}
	if few, many := allocs(1), allocs(500); many > few+5 {
		t.Errorf("a search of 500 hand-offs allocates %v times, a search of 1 allocates %v times", many, few)
	}
}

// Only a detail that ends in a list is read through. Reading the whole text is
// timed on the same machine and the check has to be 10 times faster than that;
// it is thousands of times faster when the end is checked first.
func TestNamesCanceledTask_ChecksTheEndFirst(t *testing.T) {
	detail := "revoked token used | path=" + strings.Repeat("a", 8<<20)
	fastest := func(f func()) time.Duration {
		best := time.Hour
		for range 5 {
			start := time.Now()
			f()
			best = min(best, time.Since(start))
		}
		return best
	}
	whole := fastest(func() { strings.LastIndex(detail, canceledTasksLabel) })
	check := fastest(func() {
		if namesCanceledTask(detail, "task-b") {
			t.Error("found a task in a detail without a list")
		}
	})
	if check > whole/10 {
		t.Errorf("the check took %v, reading the whole text takes %v", check, whole)
	}
}
