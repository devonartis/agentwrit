// SPDX-License-Identifier: LicenseRef-PolyForm-Internal-Use-1.0.0

package audit

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strings"
	"testing"
	"time"
)

// earlierRelease continues events with n entries as an earlier release wrote
// them: same chain, old rule.
func earlierRelease(events []AuditEvent, n int) []AuditEvent {
	out := append([]AuditEvent(nil), events...)
	for range n {
		prev, next := genesisHash, 1
		if len(out) > 0 {
			prev = out[len(out)-1].Hash
			if _, err := fmt.Sscanf(out[len(out)-1].ID, "evt-%d", &next); err != nil {
				panic(err)
			}
			next++
		}
		e := AuditEvent{ID: fmt.Sprintf("evt-%06d", next), Timestamp: hashTime.Add(time.Duration(next) * time.Second),
			EventType: EventScopeViolation, AgentID: "agent", TaskID: "task", OrchID: "orch",
			Detail: "refused | path=/v1/x", Outcome: "denied", PrevHash: prev}
		e.Hash = oldHash(e)
		out = append(out, e)
	}
	return out
}

// start is one broker start on a saved log: load, seal, save.
func start(saved []AuditEvent) (*AuditLog, *gateStore) {
	g := &gateStore{saved: append([]AuditEvent(nil), saved...)}
	al := NewAuditLogWithEvents(g, saved)
	al.SealOldEntries()
	return al, g
}

func without(events []AuditEvent, i int) []AuditEvent {
	return append(append([]AuditEvent(nil), events[:i]...), events[i+1:]...)
}

func seals(events []AuditEvent) (n int) {
	for _, e := range events {
		if e.EventType == EventLogSealed {
			n++
		}
	}
	return n
}

// sealOver is the detail suffix a seal must have, by the rule in
// docs/concepts.md and only from what the API returns.
func sealOver(t *testing.T, events []AuditEvent) string {
	t.Helper()
	text := ""
	for _, e := range events {
		text += hashFromJSON(t, e) + " " + e.Hash + "\n"
	}
	sum := sha256.Sum256([]byte(text))
	return " sha256=" + hex.EncodeToString(sum[:])
}

func wantNoProblems(t *testing.T, events []AuditEvent) walkResult {
	t.Helper()
	r := walk(events)
	if r.changed+r.missing+r.badSeals != 0 {
		t.Fatalf("problems in an untouched log: %+v", r)
	}
	return r
}

func TestSeal_NothingToSeal(t *testing.T) {
	al, g := start(nil)
	if len(g.saved) != 0 {
		t.Fatalf("an empty log got %d entries", len(g.saved))
	}
	record(al, 3)
	_, g = start(g.saved)
	if len(g.saved) != 3 {
		t.Fatalf("a log with new entries only got %d entries at start, want 3", len(g.saved))
	}
	wantNoProblems(t, g.saved)
}

func TestSeal_UpgradeSealsOnceAndChangesNothing(t *testing.T) {
	old := earlierRelease(nil, 5)
	old = without(old, 2) // as an early release left it after a failed save
	al, g := start(old)
	if len(g.saved) != len(old)+1 {
		t.Fatalf("saved %d entries, want the old ones and one seal", len(g.saved))
	}
	for i := range old {
		if g.saved[i] != old[i] {
			t.Errorf("old entry %s was changed", old[i].ID)
		}
	}
	seal := g.saved[len(old)]
	if seal.EventType != EventLogSealed || seal.Outcome != "success" || !strings.HasPrefix(seal.Detail, "old_entries=4 old_gaps=1 sha256=") {
		t.Errorf("seal = %+v", seal)
	}
	if !strings.HasSuffix(seal.Detail, sealOver(t, old)) {
		t.Errorf("seal = %q, want it to end in %q", seal.Detail, sealOver(t, old))
	}
	if seal.ID != "evt-000006" || seal.PrevHash != old[3].Hash {
		t.Errorf("the seal does not continue the chain: %s after %.8s", seal.ID, seal.PrevHash)
	}

	record(al, 2)
	_, g = start(g.saved)
	if len(g.saved) != len(old)+3 {
		t.Errorf("a second start added an entry: %d saved", len(g.saved))
	}
	if r := wantNoProblems(t, g.saved); r.oldGaps != 1 {
		t.Errorf("oldGaps = %d, want 1", r.oldGaps)
	}
}

func TestSeal_BackToAnEarlierReleaseAndForward(t *testing.T) {
	al, g := start(earlierRelease(nil, 3))
	record(al, 2)
	log := earlierRelease(g.saved, 2)
	_, g = start(log)
	if got := seals(g.saved); got != 2 {
		t.Fatalf("%d seals, want 2", got)
	}
	if last := g.saved[len(g.saved)-1]; !strings.HasPrefix(last.Detail, "old_entries=5 old_gaps=0 ") {
		t.Errorf("second seal = %q", last.Detail)
	}
	wantNoProblems(t, g.saved)
	_, g = start(g.saved)
	if got := seals(g.saved); got != 2 {
		t.Errorf("%d seals after another start, want 2", got)
	}
}

func TestSeal_SavingFails(t *testing.T) {
	old := earlierRelease(nil, 3)
	locked := func() (*AuditLog, *gateStore) {
		g := &gateStore{down: true, saved: append([]AuditEvent(nil), old...)}
		al := NewAuditLogWithEvents(g, old)
		al.SealOldEntries()
		if al.Unsaved() != 1 {
			t.Fatalf("Unsaved() = %d, want the seal to be held", al.Unsaved())
		}
		record(al, 1)
		return al, g
	}

	t.Run("saved later, before newer entries", func(t *testing.T) {
		al, g := locked()
		g.down = false
		al.Flush(context.Background())
		wantSameAsMemory(t, al, g.saved)
		wantNoProblems(t, g.saved)
		if _, g = start(g.saved); seals(g.saved) != 1 {
			t.Errorf("%d seals after a restart, want 1", seals(g.saved))
		}
	})
	t.Run("broker stops before it is saved", func(t *testing.T) {
		_, g := locked()
		if _, g = start(g.saved); seals(g.saved) != 1 {
			t.Errorf("%d seals after a restart, want 1", seals(g.saved))
		}
		wantNoProblems(t, g.saved)
	})
}

// Entries held in memory come before the seal, in memory and in the store.
func TestSeal_CoversEntriesWaitingToBeSaved(t *testing.T) {
	old := earlierRelease(nil, 3)
	g := &gateStore{down: true, saved: append([]AuditEvent(nil), old...)}
	al := NewAuditLogWithEvents(g, old)
	record(al, 2)
	al.SealOldEntries()
	g.down = false
	al.Flush(context.Background())
	wantSameAsMemory(t, al, g.saved)
	wantNoProblems(t, g.saved)
}

func TestWalk_FindsWhatWasChangedAfterTheSeal(t *testing.T) {
	al, g := start(earlierRelease(nil, 4)) // 0-3 old, 4 seal
	record(al, 3)                          // 5-7 new
	log := earlierRelease(g.saved, 2)      // 8-9 old again
	al, g = start(log)                     // 10 second seal
	record(al, 2)                          // 11-12 new
	log = g.saved
	wantNoProblems(t, log)

	edit := func(i int, change func(*AuditEvent)) []AuditEvent {
		out := append([]AuditEvent(nil), log...)
		change(&out[i])
		return out
	}
	sameOldHash := edit(1, func(e *AuditEvent) {
		e.AgentID, e.TaskID, e.OrchID, e.Detail = "agent|task", "orch", "refused ", " path=/v1/x"
	})
	if oldHash(sameOldHash[1]) != sameOldHash[1].Hash {
		t.Fatal("the test entry should still fit the old rule")
	}
	tests := []struct {
		name                       string
		log                        []AuditEvent
		changed, missing, badSeals int
	}{
		{"old entry reads differently, same hash", sameOldHash, 0, 0, 2},
		{"old entry edited", edit(1, func(e *AuditEvent) { e.Detail = "x" }), 1, 0, 2},
		{"old entry removed", without(log, 1), 0, 0, 2},
		{"first seal removed", without(log, 4), 0, 1, 1},
		{"new entry edited", edit(6, func(e *AuditEvent) { e.Detail = "x" }), 1, 0, 1},
		{"new entry given an old hash", edit(11, func(e *AuditEvent) { e.Detail = "x"; e.Hash = oldHash(*e) }), 0, 1, 0},
		{"new entry removed", without(log, 6), 0, 1, 1},
		{"new entry in front of an old one removed", without(log, 7), 0, 0, 1},
		{"old entry with a prev_hash no release wrote", edit(1, func(e *AuditEvent) { e.PrevHash = "x"; e.Hash = oldHash(*e) }), 1, 1, 2},
		{"last seal edited", edit(10, func(e *AuditEvent) { e.Detail += "0" }), 1, 0, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := walk(tt.log)
			if r.changed != tt.changed || r.missing != tt.missing || r.badSeals != tt.badSeals {
				t.Errorf("changed=%d missing=%d badSeals=%d, want %d %d %d",
					r.changed, r.missing, r.badSeals, tt.changed, tt.missing, tt.badSeals)
			}
		})
	}
}

// v1.0.0 numbered entries by counting rows. On a log with entries missing, what
// it writes after a downgrade gets a free number in front of the seal. Nobody
// touched that log, but its seal no longer fits and must not count as cover.
func TestSeal_OlderReleaseWritesInFrontOfTheSeal(t *testing.T) {
	old := earlierRelease(nil, 7)
	old = append(old[:3:3], old[6]) // 4-6 were never saved
	_, g := start(old)              // seal is evt-000008
	log := g.saved
	late := earlierRelease(log[:3], 3)[3:] // written last, numbered 4-6
	late = late[2:]                        // five rows in the file, so v1.0.0 goes on at 6
	seal := log[len(log)-1]
	late[0].Timestamp = seal.Timestamp.Add(time.Second)
	late[0].PrevHash = seal.Hash
	late[0].Hash = oldHash(late[0])
	log = append(append(append([]AuditEvent(nil), log[:3]...), late...), log[3:]...)

	if r := walk(log); r.badSeals != 1 || r.unsealed != 5 {
		t.Fatalf("badSeals=%d unsealed=%d, want 1 and all 5 old entries", r.badSeals, r.unsealed)
	}
	// docs/concepts.md: without the old entries dated after the seal it fits
	// again, unless a sealed entry was changed, even to a later date.
	fitsWithoutLate := func(log []AuditEvent) bool {
		var sealed []AuditEvent
		for _, e := range log {
			if e.ID == seal.ID {
				break
			}
			if e.Hash != oldHash(e) || !e.Timestamp.After(seal.Timestamp) {
				sealed = append(sealed, e)
			}
		}
		return strings.HasSuffix(seal.Detail, sealOver(t, sealed))
	}
	if !fitsWithoutLate(log) {
		t.Error("the untouched log cannot be told from a changed one")
	}
	for name, change := range map[string]func(*AuditEvent){
		"text": func(e *AuditEvent) { e.AgentID = "other" },
		"date": func(e *AuditEvent) { e.Timestamp = seal.Timestamp.Add(time.Hour) },
	} {
		touched := append([]AuditEvent(nil), log...)
		change(&touched[1])
		touched[1].Hash = oldHash(touched[1])
		if fitsWithoutLate(touched) {
			t.Errorf("changed %s of a sealed entry passes for the harmless case", name)
		}
	}
	if fitsWithoutLate(without(log, 1)) {
		t.Error("a removed sealed entry passes for the harmless case")
	}

	al, g := start(log)
	if got := seals(g.saved); got != 2 {
		t.Fatalf("%d seals, want a second one that fits", got)
	}
	if r := walk(g.saved); r.badSeals != 1 || r.unsealed != 0 || r.changed+r.missing != 0 {
		t.Errorf("after the second seal: %+v, want the first seal still bad and nothing else", r)
	}
	record(al, 1)
	_, g = start(g.saved)
	if got := seals(g.saved); got != 2 {
		t.Errorf("%d seals after another start, want 2", got)
	}
}

// The new seal protects the log as it is now. It must not hide that the first
// one was broken.
func TestSeal_ChangeBehindASealStaysVisible(t *testing.T) {
	_, g := start(earlierRelease(nil, 3))
	log := g.saved
	log[1].AgentID, log[1].TaskID, log[1].OrchID, log[1].Detail = "agent|task", "orch", "refused ", " path=/v1/x"
	for i, want := range []int{2, 2, 2} {
		_, g = start(log)
		log = g.saved
		if got := seals(log); got != want {
			t.Errorf("start %d: %d seals, want %d", i+1, got, want)
		}
		if r := walk(log); r.badSeals != 1 {
			t.Errorf("start %d: badSeals = %d, want 1", i+1, r.badSeals)
		}
	}
}

// v1.0.0 could save bytes that are not text. The API shows U+FFFD instead, so the
// entry's own old hash cannot be recomputed from outside, but its seal line can.
func TestSeal_CoversBytesTheAPICannotShow(t *testing.T) {
	old := earlierRelease(nil, 2)
	old[1].Detail = "refused | path=/bad\xffbyte"
	old[1].Hash = oldHash(old[1])
	_, g := start(old)
	wantNoProblems(t, g.saved)

	shown := old[1]
	shown.Detail = strings.ReplaceAll(shown.Detail, "\xff", "\ufffd")
	if oldHash(shown) == old[1].Hash {
		t.Error("the old hash can be recomputed from the API after all; correct docs/concepts.md")
	}
	if !strings.HasSuffix(g.saved[2].Detail, sealOver(t, old)) {
		t.Error("the seal cannot be recomputed from the API")
	}
	g.saved[1].Detail = "refused | path=/other\xffbyte"
	if r := walk(g.saved); r.badSeals != 1 {
		t.Errorf("badSeals = %d after a change to that entry, want 1", r.badSeals)
	}
}

// A new entry that was edited is not an old entry, and must not be sealed as one.
func TestSeal_EditedNewEntryIsNotSealed(t *testing.T) {
	al, g := start(nil)
	record(al, 3)
	g.saved[1].Detail = "x"
	_, g = start(g.saved)
	if seals(g.saved) != 0 {
		t.Error("an edited new entry was sealed as an old one")
	}
}
