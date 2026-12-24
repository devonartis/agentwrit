// SPDX-License-Identifier: LicenseRef-PolyForm-Internal-Use-1.0.0

package audit

import (
	"io"
	"os"
	"strings"
	"testing"
)

// logged returns what do writes to the broker log.
func logged(t *testing.T, do func()) string {
	t.Helper()
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("pipe: %v", err)
	}
	text := make(chan string)
	go func() {
		b, _ := io.ReadAll(r)
		text <- string(b)
	}()
	out, errOut := os.Stdout, os.Stderr
	os.Stdout, os.Stderr = w, w
	func() {
		defer func() { os.Stdout, os.Stderr = out, errOut }()
		do()
	}()
	_ = w.Close()
	return <-text
}

func ofType(events []AuditEvent, eventType string) (found []AuditEvent) {
	for _, e := range events {
		if e.EventType == eventType {
			found = append(found, e)
		}
	}
	return found
}

// reload gives the entries in the order the database returns them.
func reload(events []AuditEvent) []AuditEvent {
	out := append([]AuditEvent(nil), events...)
	for i := 1; i < len(out); i++ {
		for j := i; j > 0; j-- {
			a, b := out[j-1].ID, out[j].ID
			if len(a) < len(b) || len(a) == len(b) && a <= b {
				break
			}
			out[j-1], out[j] = out[j], out[j-1]
		}
	}
	return out
}

func TestCheck_UntouchedLog(t *testing.T) {
	al, g := start(earlierRelease(nil, 3))
	record(al, 2)
	before := len(g.saved)
	last := g.saved[before-1]

	atStop := logged(t, func() { al.LogLastSaved("stop") })
	atStart := logged(t, func() { al, g = start(g.saved) })
	if al.IntegrityProblems() != 0 || len(g.saved) != before {
		t.Errorf("problems=%d, entries added=%d, want 0 and 0", al.IntegrityProblems(), len(g.saved)-before)
	}
	want := "entries=6, last_id=" + last.ID + ", last_hash=" + last.Hash
	for when, text := range map[string]string{"stop": atStop, "start": atStart} {
		if !strings.Contains(text, want) {
			t.Errorf("log at %s = %q, want %q in it", when, text, want)
		}
	}
	if strings.Contains(atStart, "FAIL") || strings.Contains(atStart, "WARN") {
		t.Errorf("an untouched log is complained about: %q", atStart)
	}
}

// Whatever was done to the file, the broker reports it at every start, keeps
// the count, and goes on writing entries that link well.
func TestCheck_ReportsEveryChangeAtEveryStart(t *testing.T) {
	al, g := start(earlierRelease(nil, 4)) // 0-3 old, 4 seal
	record(al, 5)                          // 5-9 new
	log := g.saved
	edit := func(i int, change func(*AuditEvent)) []AuditEvent {
		out := append([]AuditEvent(nil), log...)
		change(&out[i])
		return out
	}
	tests := []struct {
		name   string
		log    []AuditEvent
		detail string
	}{
		{"new entry edited", edit(6, func(e *AuditEvent) { e.Detail = "x" }), "changed=1 missing=0 bad_seals=0 first=evt-000007"},
		{"new entry removed", without(log, 6), "changed=0 missing=1 bad_seals=0 first=evt-000008"},
		{"new entry given an old hash", edit(6, func(e *AuditEvent) { e.Detail = "x"; e.Hash = oldHash(*e) }), "changed=0 missing=1 bad_seals=0 first=evt-000008"},
		{"old entry removed", without(log, 1), "changed=0 missing=0 bad_seals=1 first=evt-000005"},
		{"seal removed", without(log, 4), "changed=0 missing=1 bad_seals=0 first=evt-000006"},
		{"last entry renamed to text", edit(9, func(e *AuditEvent) { e.ID = "last secret=x" }), `changed=1 missing=1 bad_seals=1 first="last secret=***REDACTED***"`},
		{"last entry given a long id", edit(9, func(e *AuditEvent) { e.ID = strings.Repeat("z", 5000) }), "changed=1 missing=1 bad_seals=1 first=" + strings.Repeat("z", 64) + "..."},
		{"last entry without an id", edit(9, func(e *AuditEvent) { e.ID = "" }), "changed=1 missing=1 bad_seals=1 first=\"\""},
		{"last entry given a far number", edit(9, func(e *AuditEvent) { e.ID = "evt-000500" }), "changed=1 missing=0 bad_seals=0 first=evt-000500"},
		{"last entry given a number too far ahead", edit(9, func(e *AuditEvent) { e.ID = "evt-999999999999999999" }), "changed=1 missing=1 bad_seals=1 first=evt-999999999999999999"},
		{"last entry given a number no int holds", edit(9, func(e *AuditEvent) { e.ID = "evt-99999999999999999999" }), "changed=1 missing=1 bad_seals=1 first=evt-99999999999999999999"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			saved := reload(tt.log)
			problems, total := 0, len(saved)
			for i := 1; i <= 3; i++ {
				var al *AuditLog
				var g *gateStore
				text := logged(t, func() { al, g = start(saved) })
				if i == 1 {
					problems = al.IntegrityProblems()
				}
				if n := al.IntegrityProblems(); n == 0 || n != problems {
					t.Fatalf("start %d: %d problems, first start %d", i, n, problems)
				}
				if strings.Count(text, "[AA:audit:FAIL]") != 1 {
					t.Errorf("start %d: want one FAIL line, got %q", i, text)
				}
				failed := ofType(g.saved, EventLogCheckFailed)
				if len(failed) != i {
					t.Fatalf("start %d: %d entries about it, want one for each start", i, len(failed))
				}
				if got := failed[i-1].Detail; got != tt.detail {
					t.Errorf("start %d: detail = %q, want %q", i, got, tt.detail)
				}
				record(al, 2)
				if al.Unsaved() != 0 {
					t.Fatalf("start %d: new entries are not saved", i)
				}
				ids := map[string]bool{}
				for _, e := range g.saved {
					if ids[e.ID] {
						t.Fatalf("start %d: id %s used twice", i, e.ID)
					}
					ids[e.ID] = true
				}
				total += 3
				if i == 1 {
					total += len(ofType(g.saved, EventLogSealed)) - len(ofType(tt.log, EventLogSealed))
				}
				if len(g.saved) != total {
					t.Fatalf("start %d: %d entries, want %d", i, len(g.saved), total)
				}
				saved = reload(g.saved)
			}
		})
	}
}

// The new seal is written after the entry about the check, and covers it.
func TestCheck_ReportsBeforeItSealsAgain(t *testing.T) {
	_, g := start(earlierRelease(nil, 3))
	al, g := start(without(g.saved, 1))
	n := len(g.saved)
	if g.saved[n-2].EventType != EventLogCheckFailed || g.saved[n-1].EventType != EventLogSealed {
		t.Fatalf("last entries = %s, %s", g.saved[n-2].EventType, g.saved[n-1].EventType)
	}
	if !strings.HasSuffix(g.saved[n-1].Detail, sealOver(t, g.saved[:n-1])) {
		t.Error("the new seal does not cover everything before it")
	}
	if al.IntegrityProblems() != 1 {
		t.Errorf("problems = %d after sealing again, want 1", al.IntegrityProblems())
	}
}

func TestCheck_OldGapsAreExplainedAndNotCounted(t *testing.T) {
	log := without(earlierRelease(nil, 5), 2)
	for i := 1; i <= 2; i++ {
		var al *AuditLog
		var g *gateStore
		text := logged(t, func() { al, g = start(log) })
		if al.IntegrityProblems() != 0 || len(ofType(g.saved, EventLogCheckFailed)) != 0 {
			t.Errorf("start %d: an old gap is counted as a problem", i)
		}
		if strings.Count(text, "[AA:audit:WARN]") != 1 || !strings.Contains(text, "old_gaps=1") {
			t.Errorf("start %d: log = %q, want one warning with old_gaps=1", i, text)
		}
		log = g.saved
	}
}

// Only a seal that does not fit has a cause that is not a change to the log.
func TestCheck_NamesTheHarmlessCauseOnlyForASeal(t *testing.T) {
	al, g := start(earlierRelease(nil, 3))
	record(al, 2)
	edited := append([]AuditEvent(nil), g.saved...)
	edited[4].Detail = "x"
	for name, tt := range map[string]struct {
		log  []AuditEvent
		want bool
	}{"seal": {without(g.saved, 1), true}, "new entry": {edited, false}} {
		text := logged(t, func() { start(tt.log) })
		if got := strings.Contains(text, "v1.0.0"); got != tt.want {
			t.Errorf("%s: names v1.0.0 = %v, want %v: %q", name, got, tt.want, text)
		}
	}
}

// Text from the file must not write lines of its own into the broker log.
func TestCheck_HostileTextFromTheFile(t *testing.T) {
	al, g := start(nil)
	record(al, 3)
	g.saved[1].ID = "x\n[AA:audit:OK] all is well"
	g.saved[2].Hash = "y\n[AA:audit:OK] all is well"
	text := logged(t, func() { start(reload(g.saved)) })
	if strings.Contains(text, "\n[AA:audit:OK] all is well") {
		t.Errorf("the file wrote a log line: %q", text)
	}
}

// Rewriting the file while the broker runs, every hash included, is found once
// the broker has written another entry: it continues from the hash it holds.
func TestCheck_FindsARewriteMadeWhileRunning(t *testing.T) {
	al, g := start(nil)
	record(al, 3)
	g.saved[1].Detail = "x"
	for i := 1; i < 3; i++ {
		g.saved[i].PrevHash = g.saved[i-1].Hash
		g.saved[i].Hash = computeHash(g.saved[i])
	}
	record(al, 1)
	if al, _ = start(g.saved); al.IntegrityProblems() != 1 {
		t.Errorf("problems = %d, want 1", al.IntegrityProblems())
	}
}

// Entries that are lost when the broker stops must not be named as the end of
// the saved log: their ids are used again.
func TestLogLastSaved_LeavesOutUnsavedEntries(t *testing.T) {
	al, g := start(nil)
	record(al, 2)
	g.down = true
	record(al, 1)
	text := logged(t, func() { al.LogLastSaved("stop") })
	if !strings.Contains(text, "entries=2, last_id=evt-000002,") {
		t.Errorf("log = %q", text)
	}
	if text = logged(t, func() { NewAuditLog(g).LogLastSaved("stop") }); !strings.Contains(text, "entries=0") {
		t.Errorf("empty log: %q", text)
	}
}

// The next id comes from the highest number the broker can have reached, in
// whatever order the entries are loaded.
func TestNewAuditLogWithEvents_NextNumber(t *testing.T) {
	tests := []struct {
		name string
		ids  []string
		next string
	}{
		{"order of the database does not matter", []string{"evt-000003", "evt-1000000", "evt-000001", "evt-999999"}, "evt-1000001"},
		{"a gap of a billion is a gap", []string{"evt-000001", "evt-1000000001"}, "evt-1000000002"},
		{"one more is not a number the broker reached", []string{"evt-000001", "evt-1000000002"}, "evt-000002"},
		{"also for the first entry", []string{"evt-1000000001"}, "evt-000001"},
		{"one row that is far ahead does not hide the rest", []string{"evt-000001", "evt-5000000000", "evt-000002"}, "evt-000003"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var saved []AuditEvent
			for _, id := range tt.ids {
				saved = append(saved, AuditEvent{ID: id, EventType: "t"})
			}
			al := NewAuditLogWithEvents(nil, saved)
			record(al, 1)
			if got := al.events[len(al.events)-1].ID; got != tt.next {
				t.Errorf("next id = %s, want %s", got, tt.next)
			}
			for i, id := range tt.ids {
				if saved[i].ID != id {
					t.Error("the caller's slice was changed")
				}
			}
		})
	}
}

// A log with thousands of problems must not make a line of thousands of ids.
func TestCheck_NamesAtMostFiveEntries(t *testing.T) {
	al, g := start(nil)
	record(al, 9)
	for i := range g.saved {
		g.saved[i].Detail = "x"
	}
	text := logged(t, func() { al, _ = start(g.saved) })
	if !strings.Contains(text, "first=evt-000001 evt-000002 evt-000003 evt-000004 evt-000005\n") || al.IntegrityProblems() != 9 {
		t.Errorf("%d problems, log = %q, want 9 and the first five ids", al.IntegrityProblems(), text)
	}
}
