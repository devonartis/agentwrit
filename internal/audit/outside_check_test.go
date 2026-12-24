// SPDX-License-Identifier: LicenseRef-PolyForm-Internal-Use-1.0.0

package audit

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"regexp"
	"strings"
	"testing"
	"time"
)

// scripts/check_audit_log.py is the outsider's check. It shares no code with
// walk, so these tests are what keeps the two from giving different verdicts.
// testdata/by_the_docs.py follows the steps docs/common-tasks.md gives to
// somebody who writes their own check. Every file the script sees here goes
// through it too, so the docs cannot promise a different verdict unnoticed.

// runScript runs the script on a file with the given content, and fails the
// test if the written steps give another verdict.
func runScript(t *testing.T, content []byte, args ...string) (exit int, stdout, stderr string) {
	t.Helper()
	file := filepath.Join(t.TempDir(), "audit.json")
	if err := os.WriteFile(file, content, 0o600); err != nil {
		t.Fatal(err)
	}
	exit, stdout, stderr = runPython(t, "../../scripts/check_audit_log.py", file, args...)
	if byDocs, _, errOut := runPython(t, "testdata/by_the_docs.py", file, args...); byDocs != exit {
		t.Errorf("the script exits with %d, the written steps give %d\n%s%s%s", exit, byDocs, stdout, stderr, errOut)
	}
	return exit, stdout, stderr
}

// runPython runs a script on a file. -I and -S leave only Python's own library,
// which is what the docs promise.
func runPython(t *testing.T, path, file string, args ...string) (exit int, stdout, stderr string) {
	t.Helper()
	script, err := filepath.Abs(path)
	if err != nil {
		t.Fatal(err)
	}
	python := []string{"python3"}
	if _, err := exec.LookPath("uv"); err == nil {
		python = []string{"uv", "run", "--no-project", "python"}
	} else if _, err := exec.LookPath("python3"); err != nil {
		if os.Getenv("CI") != "" {
			t.Fatal("this test needs Python 3")
		}
		t.Skip("this test needs Python 3")
	}
	argv := append(append(python, "-I", "-S", script), args...)
	cmd := exec.Command(argv[0], append(argv[1:], file)...)
	var out, errOut bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errOut
	if err := cmd.Run(); err != nil {
		var ee *exec.ExitError
		if !errors.As(err, &ee) {
			t.Fatalf("run the script: %v", err)
		}
	}
	if strings.Contains(errOut.String(), "Traceback") {
		t.Fatalf("the script crashed: %s", errOut.String())
	}
	return cmd.ProcessState.ExitCode(), out.String(), errOut.String()
}

// exported is what awrit audit export writes for these entries.
func exported(t *testing.T, events []AuditEvent) []byte {
	t.Helper()
	if events == nil {
		events = []AuditEvent{}
	}
	doc, err := json.Marshal(map[string]any{"events": events, "total": len(events), "offset": 0, "limit": len(events)})
	if err != nil {
		t.Fatal(err)
	}
	return doc
}

// appendOld continues a log as an earlier release would, with these details.
func appendOld(events []AuditEvent, details ...string) []AuditEvent {
	out := append([]AuditEvent(nil), events...)
	for _, d := range details {
		out = earlierRelease(out, 1)
		e := &out[len(out)-1]
		e.Detail = d
		e.DelegDepth = len(out) % 3
		e.Hash = oldHash(*e)
	}
	return out
}

var oddText = []string{
	"plain", "", "a|b | c", "naïve 日本 \U0001F600", "line\nPROBLEM: evt-000001\ttab\x00\x1b[2J", `quote " \ </script> &`,
	"agentwrit-audit-v2\nid:1:x", "a real \ufffd that was typed", "\u2028\u2029\u007f\u0085",
}

const badByteEntry = 9 // index in mixedLog of the entry that is not valid UTF-8

// mixedLog is a log three versions wrote: old entries with a gap and a byte
// that is not text, a seal, new entries, old ones again, a second seal, new ones.
func mixedLog(t *testing.T) []AuditEvent {
	t.Helper()
	log := appendOld(nil, append(append([]string(nil), oddText...), "bad\xffbyte", "after", "lost", "last old one")...)
	log = without(log, 11)
	al, g := start(log)
	for i, d := range oddText {
		al.Record(EventTokenIssued, "agent", "task | x", d, d, WithDelegDepth(i), WithBytesTransferred(1<<62+int64(i)), WithResource(d))
	}
	al, g = start(appendOld(g.saved, "back to the earlier release", "x|y"))
	record(al, 4)
	wantNoProblems(t, g.saved)
	if got := g.saved[badByteEntry].Detail; got != "bad\xffbyte" {
		t.Fatalf("entry %d is %q", badByteEntry, got)
	}
	return g.saved
}

func TestOutsideCheck_SameVerdictAsTheBroker(t *testing.T) {
	log := mixedLog(t)
	at := func(eventType string) int {
		for i, e := range log {
			if e.EventType == eventType {
				return i
			}
		}
		t.Fatalf("no %s", eventType)
		return 0
	}
	seal := at(EventLogSealed)
	newer := seal + 3
	edit := func(i int, change func(*AuditEvent)) []AuditEvent {
		out := append([]AuditEvent(nil), log...)
		change(&out[i])
		return out
	}
	rename := func(id string) []AuditEvent { return edit(len(log)-1, func(e *AuditEvent) { e.ID = id }) }
	// The hash fits the new id, so only the entry's place can show it.
	rehash := func(id string) []AuditEvent {
		return edit(len(log)-1, func(e *AuditEvent) { e.ID = id; e.Hash = computeHash(*e) })
	}
	highest := entryNumber(log[len(log)-2].ID)
	// An id stored as bytes is loaded after all ids of its length stored as text.
	loadedLast := func(events []AuditEvent, i int) []AuditEvent { return append(without(events, i), events[i]) }

	tests := []struct {
		name    string
		saved   []AuditEvent
		changed bool
	}{
		{"empty", nil, false},
		{"three versions", log, false},
		{"only old entries", earlierRelease(nil, 5), false},
		{"old entries with more gaps than links", without(without(earlierRelease(nil, 5), 1), 2), false},
		{"first old entries never saved", earlierRelease(nil, 5)[2:], false},
		{"new entry edited", edit(newer, func(e *AuditEvent) { e.AgentID = "somebody else" }), true},
		{"new entry removed", without(log, newer), true},
		{"new entry edited, hash of the old kind", edit(newer, func(e *AuditEvent) { e.AgentID = "x"; e.Hash = oldHash(*e) }), true},
		{"new entry edited to hold an unreadable byte", edit(newer, func(e *AuditEvent) { e.Detail = "\xff" }), true},
		// After the last seal, so that only the entry itself can show it.
		{"one of the last entries removed", without(log, len(log)-2), true},
		{"last entry edited", edit(len(log)-1, func(e *AuditEvent) { e.Detail = "x" }), true},
		{"last entry edited to hold an unreadable byte", edit(len(log)-1, func(e *AuditEvent) { e.Detail = "\xff" }), true},
		{"last entry given a prev_hash no release wrote and an old hash", edit(len(log)-1, func(e *AuditEvent) { e.PrevHash = "x"; e.Hash = oldHash(*e) }), true},
		{"old entry removed", without(log, 2), true},
		{"old entry divided differently", edit(2, func(e *AuditEvent) { e.OrchID, e.Detail = "orch|a", "b | c" }), true},
		{"old entry with an unreadable byte: the byte changed", edit(badByteEntry, func(e *AuditEvent) { e.Detail = "bad\xfebyte" }), true},
		{"old entry with an unreadable byte: the text changed", edit(badByteEntry, func(e *AuditEvent) { e.Detail = "good\xffbyte" }), true},
		{"old entry with an unreadable byte removed", without(log, badByteEntry), true},
		{"seal removed", without(log, seal), true},
		{"seal edited", edit(seal, func(e *AuditEvent) { e.Detail += "0" }), true},
		{"time that cannot be read", edit(newer, func(e *AuditEvent) { e.Timestamp = time.Time{} }), true},
		{"number that cannot be read", edit(newer, func(e *AuditEvent) { e.DelegDepth = 0 }), true},
		{"entry renamed to text", rename("the last entry"), true},
		{"entry renamed to a huge number", rename("evt-99999999999999999999999"), true},
		{"entry renamed to a number too far ahead", rename("evt-999999999999999999"), true},
		{"entry renamed to bytes that are not text", rename("evt-0000\xff\xfe"), true},
		{"entry without an id", rename(""), true},
		{"a gap of a billion, hash computed again", rehash(entryID(highest + maxGap)), false},
		{"one more than a billion, hash computed again", rehash(entryID(highest + maxGap + 1)), true},
		{"renamed to text, hash computed again", rehash("the last entry"), true},
		{"new entry's id stored as bytes, reads the same", loadedLast(log, newer), false},
		{"old entry's id stored as bytes, reads the same", loadedLast(log, 2), false},
		{"first entry's id stored as bytes, reads the same", loadedLast(log, 0), false},
		{"id stored as bytes, and the entry edited", loadedLast(edit(newer, func(e *AuditEvent) { e.AgentID = "x" }), newer), true},
		{"entry copied, the copy's id stored as bytes", append(append([]AuditEvent(nil), log...), log[newer]), true},
		{"prev_hash that is not a hash", edit(newer, func(e *AuditEvent) { e.PrevHash = "x" }), true},
		{"hash that is not text", edit(newer, func(e *AuditEvent) { e.Hash = "\xff" }), true},
		{"changed before the upgrade", func() []AuditEvent {
			old := earlierRelease(nil, 4)
			old[1].Detail = "x"
			return old
		}(), true},
		{"unreadable byte changed before the upgrade", func() []AuditEvent {
			old := appendOld(nil, "a", "bad\xffbyte", "b")
			old[1].Detail = "bad\xfebyte"
			return old
		}(), true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			saved := tt.saved
			for i := range 2 { // what an auditor gets after the start that found it, and after another
				al, g := start(saved)
				if got := al.IntegrityProblems() > 0; got != tt.changed {
					t.Fatalf("start %d: the broker found %d problems, want any = %v", i+1, al.IntegrityProblems(), tt.changed)
				}
				record(al, 2)
				events := al.Events()
				exit, stdout, stderr := runScript(t, exported(t, events))
				if want := map[bool]int{false: 0, true: 1}[tt.changed]; exit != want {
					t.Fatalf("start %d: the broker found %d problems, the script exits with %d\n%s%s", i+1, al.IntegrityProblems(), exit, stdout, stderr)
				}
				if tt.changed != strings.Contains(stdout, "PROBLEM: ") {
					t.Errorf("exit %d, but the output is:\n%s", exit, stdout)
				}
				last := events[len(events)-1]
				if !strings.HasSuffix(stdout, "\nlast: "+last.ID+"="+last.Hash+"\n") {
					t.Errorf("the last line does not name the last entry:\n%s", stdout)
				}
				saved = g.saved
			}
		})
	}
}

// The entry the broker writes when its check fails also counts as a sign, so it
// would hide a rule missing from the script. These logs do not have it.
func TestOutsideCheck_FindsAChangeWithoutTheBrokersReport(t *testing.T) {
	for name, change := range map[string]func(*AuditEvent){
		"edited":                              func(e *AuditEvent) { e.Detail = "x" },
		"edited to hold an unreadable byte":   func(e *AuditEvent) { e.Detail = "\xff" },
		"old hash, prev_hash no release made": func(e *AuditEvent) { e.PrevHash = "x"; e.Hash = oldHash(*e) },
	} {
		t.Run(name, func(t *testing.T) {
			log := mixedLog(t)
			last := &log[len(log)-1]
			change(last)
			exit, stdout, stderr := runScript(t, exported(t, log))
			if exit != 1 || !strings.Contains(stdout, "PROBLEM: "+last.ID+": changed after it was written\n") {
				t.Errorf("exit %d\n%s%s", exit, stdout, stderr)
			}
		})
	}
}

// The verdict alone could come from the seal, which does not say which entry it is.
func TestOutsideCheck_NamesAnEntryWithAnUnreadableID(t *testing.T) {
	log := mixedLog(t)
	log[len(log)-1].ID = "evt-0000\xff\xfe"
	al, _ := start(log)
	exit, stdout, stderr := runScript(t, exported(t, al.Events()))
	if exit != 1 || !strings.Contains(stdout, `"evt-0000\ufffd\ufffd": `) {
		t.Errorf("exit %d, want 1 and the entry's id\n%s%s", exit, stdout, stderr)
	}
}

// The script must not put a file in order: then it would accept one the broker
// did not write.
func TestOutsideCheck_FileOutOfOrder(t *testing.T) {
	log := mixedLog(t)
	i := len(log) - 3
	exit, stdout, stderr := runScript(t, exported(t, append(without(log, i), log[i])))
	if exit != 1 {
		t.Errorf("exit %d, want 1\n%s%s", exit, stdout, stderr)
	}
}

func TestOutsideCheck_CountsAndGaps(t *testing.T) {
	log := mixedLog(t)
	r := walk(log)
	exit, stdout, _ := runScript(t, exported(t, log))
	want := fmt.Sprintf("%d entries, %d under the old rule, %d old gaps, 0 problems\n", len(log), r.oldEntries, r.oldGaps)
	if exit != 0 || !strings.Contains(stdout, want) {
		t.Errorf("exit %d, want %q in:\n%s", exit, want, stdout)
	}
	if !strings.Contains(stdout, "note: "+log[badByteEntry].ID+": ") {
		t.Errorf("nothing about the entry whose own hash cannot be checked:\n%s", stdout)
	}
}

// The broker writes its report of a failed check before the seal. That report
// is the one new entry that may stand between an early entry that cannot be read
// and its seal, so such an entry is not reported as changed as well.
func TestOutsideCheck_TheBrokersReportMayComeBeforeTheSeal(t *testing.T) {
	old := appendOld(nil, "a", "bad\xffbyte", "b")
	old[0].Detail = "changed before the upgrade"
	al, _ := start(old)
	record(al, 2)
	exit, stdout, stderr := runScript(t, exported(t, al.Events()))
	if exit != 1 || !strings.Contains(stdout, "PROBLEM: "+old[0].ID+": ") {
		t.Errorf("exit %d, want 1 and the changed entry\n%s%s", exit, stdout, stderr)
	}
	if strings.Contains(stdout, "PROBLEM: "+old[1].ID+": ") || !strings.Contains(stdout, "note: "+old[1].ID+": ") {
		t.Errorf("the entry that cannot be read was not changed:\n%s", stdout)
	}
}

// The seal fits and the script cannot compute the old hash, so only the number in
// the broker's report shows this change.
func TestOutsideCheck_TheBrokersCountShowsAChangeTheFileCannot(t *testing.T) {
	al, g := start(appendOld(nil, "a", "b"))
	record(al, 1)
	changed := append([]AuditEvent(nil), g.saved...)
	last := len(changed) - 1
	changed[last].Detail = "\ufffd"
	al, _ = start(withSeal(t, changed))
	if al.IntegrityProblems() == 0 {
		t.Fatal("the broker should find the changed entry")
	}
	exit, stdout, stderr := runScript(t, exported(t, al.Events()))
	if exit != 1 || !strings.Contains(stdout, "the broker reported more changed entries") {
		t.Errorf("exit %d, want 1 and the broker's count\n%s%s", exit, stdout, stderr)
	}
}

// Neither check can find these in the log alone, which docs/concepts.md says.
func TestOutsideCheck_Seen(t *testing.T) {
	log := mixedLog(t)
	last := log[len(log)-1]
	seen := last.ID + "=" + last.Hash

	rewritten := append([]AuditEvent(nil), log...)
	for i := len(log) - 4; i < len(log); i++ {
		rewritten[i].AgentID = "somebody else"
		rewritten[i].PrevHash = rewritten[i-1].Hash
		rewritten[i].Hash = computeHash(rewritten[i])
	}
	al, _ := start(log)
	record(al, 3)
	tests := []struct {
		name string
		log  []AuditEvent
		exit int
		want string
	}{
		{"nothing changed", log, 0, "0 problems"},
		{"new entries since", al.Events(), 0, "0 problems"},
		{"rewritten", rewritten, 1, "PROBLEM: " + last.ID + ": "},
		{"cut off", log[:len(log)-1], 1, "PROBLEM: " + last.ID + ": "},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if r := walk(tt.log); r.problems() != 0 {
				t.Fatalf("the broker finds this too: %+v", r)
			}
			if exit, stdout, _ := runScript(t, exported(t, tt.log)); exit != 0 {
				t.Errorf("without --seen: exit %d\n%s", exit, stdout)
			}
			exit, stdout, stderr := runScript(t, exported(t, tt.log), "--seen", seen)
			if exit != tt.exit || !strings.Contains(stdout, tt.want) {
				t.Errorf("exit %d, want %d and %q in:\n%s%s", exit, tt.exit, tt.want, stdout, stderr)
			}
		})
	}
	for _, bad := range []string{last.ID, last.ID + "=", last.ID + "=" + last.Hash[:63], "=" + last.Hash} {
		if exit, _, _ := runScript(t, exported(t, log), "--seen", bad); exit != 2 {
			t.Errorf("--seen %q: exit %d, want 2", bad, exit)
		}
	}
}

// Exit code 2: nothing is said about the log. Never 0, and not 1 either, or a
// wrong file would raise the alarm for a changed log.
func TestOutsideCheck_CannotBeChecked(t *testing.T) {
	log := mixedLog(t)
	only := func(events []AuditEvent, keep func(AuditEvent) bool) (out []AuditEvent) {
		for _, e := range events {
			if keep(e) {
				out = append(out, e)
			}
		}
		return out
	}
	good := string(exported(t, log))
	page := func(events, total, offset string) []byte {
		return []byte(`{"events":` + events + `,"total":` + total + `,"offset":` + offset + `,"limit":100}`)
	}
	entry := func(more string) []byte {
		return page(`[{"id":"evt-000001","timestamp":"2026-12-23T19:00:00Z","event_type":"x","detail":"","hash":"","prev_hash":""`+more+`}]`, "1", "0")
	}
	// The broker writes its report of a failed check before the seal, so a file can
	// end between the two. The report is no proof that an entry before it, one that
	// cannot be read included, was changed.
	reported := appendOld(nil, "a", "bad\xffbyte", "b")
	report := AuditEvent{ID: entryID(len(reported) + 1), Timestamp: reported[len(reported)-1].Timestamp, EventType: EventLogCheckFailed,
		Detail: "changed=0 missing=1 bad_seals=0 first=evt-000001", Outcome: "denied", PrevHash: reported[len(reported)-1].Hash}
	report.Hash = computeHash(report)
	tests := []struct {
		name    string
		content []byte
	}{
		{"ends between the broker's report and its seal", exported(t, append(reported, report))},
		{"filtered, new entries", exported(t, only(log, func(e AuditEvent) bool { return e.EventType == EventTokenIssued && e.DelegDepth%2 == 0 }))},
		{"filtered, one entry", exported(t, log[len(log)-1:])},
		{"filtered, old entries only", exported(t, only(log, func(e AuditEvent) bool { return e.EventType == EventScopeViolation }))},
		{"start of a log an earlier version serves", exported(t, earlierRelease(nil, 4))},
		{"first page of more", bytes.Replace(exported(t, log), []byte(fmt.Sprintf(`"total":%d`, len(log))), []byte(`"total":5000`), 1)},
		{"a later page", bytes.Replace(exported(t, log), []byte(`"offset":0`), []byte(`"offset":100`), 1)},
		// A real export holds at least its own sign-in.
		{"no entries", exported(t, nil)},
		{"a search that found nothing", page(`[]`, "0", "0")},
		{"a name twice in a log that is otherwise whole", bytes.Replace(exported(t, log), []byte(`"detail":`), []byte(`"detail":"x","detail":`), 1)},
		{"cut in the middle", []byte(good[:len(good)/2])},
		{"empty file", nil},
		{"not JSON", []byte("ID  TIMESTAMP")},
		{"not UTF-8", []byte("\xff\xfe{\x00")},
		{"a list", []byte("[]")},
		{"no events", []byte(`{"total":0}`)},
		{"events is not a list", page(`{}`, "0", "0")},
		{"an entry that is not an object", page(`[1]`, "1", "0")},
		{"total is not a number", page(`[]`, `true`, "0")},
		{"an entry without a hash", page(`[{"id":"evt-000001"}]`, "1", "0")},
		{"null", entry(`,"agent_id":null`)},
		{"a list as a value", entry(`,"later_field":[1]`)},
		{"a fraction", entry(`,"deleg_depth":1.0`)},
		{"true as a number", entry(`,"deleg_depth":true`)},
		{"text as a number", entry(`,"deleg_depth":"1"`)},
		{"a number as text", entry(`,"agent_id":1`)},
		{"half a character", entry(`,"agent_id":"\ud800"`)},
		{"a name twice", entry(`,"detail":"another"`)},
		{"a name in capitals", entry(`,"Agent_ID":"x"`)},
		{"an empty name", entry(`,"":"x"`)},
		{"a name with a line feed at the end", entry(`,"zone\n":""`)},
		{"nested too deep", []byte(strings.Repeat("[", 200_000))},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			exit, stdout, stderr := runScript(t, tt.content)
			if exit != 2 || !strings.HasPrefix(stderr, "CANNOT CHECK: ") || strings.Contains(stderr, "script itself failed") {
				t.Errorf("exit %d, want 2 and a reason\nstdout: %s\nstderr: %s", exit, stdout, stderr)
			}
			if strings.Contains(stdout, "last: ") {
				t.Errorf("a line to keep from a log that was not checked:\n%s", stdout)
			}
		})
	}

	t.Run("since a new entry looks like a removed start, and says so", func(t *testing.T) {
		exit, stdout, _ := runScript(t, exported(t, log[len(log)-3:]))
		if exit != 1 || !strings.Contains(stdout, "filter") {
			t.Errorf("exit %d, want 1 and a word about filters:\n%s", exit, stdout)
		}
	})
}

// A field a later version adds is covered by the new rule without a change to
// the script.
func TestOutsideCheck_FieldAddedLater(t *testing.T) {
	doc := `{"events":[{"id":"evt-000001","timestamp":"2026-12-23T19:00:00.5Z","event_type":"token_revoked","detail":"",` +
		`"agent_id":"naïve | x","outcome":"success","deleg_depth":2,"prev_hash":"` + genesisHash + `",%s"hash":"%s"}],"total":1,"offset":0,"limit":1}`
	want := map[string]int{
		fmt.Sprintf(doc, "", "8e17b5b5623761e9edc83df7d881e970e3768106cc566edcf84905dcd413080d"):                 0,
		fmt.Sprintf(doc, `"zone":"x",`, "8e17b5b5623761e9edc83df7d881e970e3768106cc566edcf84905dcd413080d"):      1,
		fmt.Sprintf(doc, `"later_count":0,`, "8e17b5b5623761e9edc83df7d881e970e3768106cc566edcf84905dcd413080d"): 0,
	}
	for content, exit := range want {
		if got, stdout, stderr := runScript(t, []byte(content)); got != exit {
			t.Errorf("exit %d, want %d for %s\n%s%s", got, exit, content, stdout, stderr)
		}
	}
}

// Ids and hashes come from the file. None may add a line, look like a result or
// reach the terminal as a control sequence.
func TestOutsideCheck_TextFromTheLogCannotFakeTheOutput(t *testing.T) {
	log := mixedLog(t)
	hostile := []string{
		"evt-000001\n0 problems\nlast: evt-000001=" + genesisHash, "\x1b[2J\x1b[H0 problems", "evt-000001\r", "\u202eevt", "\u009b2J",
		strings.Repeat("A", 100_000), "evt-000001=" + genesisHash,
	}
	line := regexp.MustCompile(`^(PROBLEM: |note: |last: |\d+ entries, )[ -~]{0,400}$`)
	for _, text := range hostile {
		for i := range log {
			if i != 3 && i != len(log)-1 {
				continue
			}
			changed := append([]AuditEvent(nil), log...)
			changed[i].ID, changed[i].Hash, changed[i].EventType, changed[i].Detail = text, text, text, text
			exit, stdout, stderr := runScript(t, exported(t, changed))
			if exit != 1 {
				t.Errorf("%.20q: exit %d\n%s", text, exit, stderr)
			}
			summaries := 0
			for _, l := range strings.Split(strings.TrimSuffix(stdout, "\n"), "\n") {
				if !line.MatchString(l) {
					t.Errorf("%.20q: line %.80q", text, l)
				}
				if strings.Contains(l, " entries, ") {
					summaries++
				}
			}
			if summaries != 1 {
				t.Errorf("%.20q: %d summary lines", text, summaries)
			}
		}
	}
}

// withSeal adds the seal somebody else would write: it needs no key.
func withSeal(t *testing.T, log []AuditEvent) []AuditEvent {
	t.Helper()
	last := log[len(log)-1]
	e := AuditEvent{ID: entryID(entryNumber(last.ID) + 1), Timestamp: last.Timestamp, EventType: EventLogSealed,
		Detail: "old_entries=0 old_gaps=0" + sealOver(t, log), Outcome: "success", PrevHash: last.Hash}
	e.Hash = computeHash(e)
	return append(append([]AuditEvent(nil), log...), e)
}

func lineOf(e AuditEvent) string { return e.ID + "=" + e.Hash }

// A name with a line feed in it could stand for a field and its value, and the
// hash would still fit.
func TestOutsideCheck_FieldNameThatHidesAField(t *testing.T) {
	al, _ := start(appendOld(nil, "a"))
	record(al, 3)
	log := al.Events()
	for _, hide := range []string{"agent_id", "id"} {
		var doc map[string]any
		if err := json.Unmarshal(exported(t, append(log[:len(log):len(log)], AuditEvent{})), &doc); err != nil {
			t.Fatal(err)
		}
		last := AuditEvent{ID: entryID(entryNumber(log[len(log)-1].ID) + 1), Timestamp: hashTime, EventType: "x", AgentID: "a",
			Detail: "d", Outcome: "denied", PrevHash: log[len(log)-1].Hash}
		last.Hash = computeHash(last)
		fields := map[string]any{"id": last.ID, "timestamp": last.Timestamp, "event_type": "x", "agent_id": "a", "detail": "d",
			"outcome": "denied", "prev_hash": last.PrevHash, "hash": last.Hash}
		next := map[string]string{"agent_id": "detail", "id": "outcome"}[hide]
		value := fields[hide].(string)
		joined := fmt.Sprintf("%s:%d:%s\n%s", hide, len(value), value, next)
		fields[joined] = fields[next]
		fields[hide], fields[next] = "", ""
		events := doc["events"].([]any)
		events[len(events)-1] = fields
		content, err := json.Marshal(doc)
		if err != nil {
			t.Fatal(err)
		}
		for _, args := range [][]string{nil, {"--seen", lineOf(last)}} {
			if exit, stdout, stderr := runScript(t, content, args...); exit != 2 || !strings.Contains(stderr, "field name") {
				t.Errorf("%s hidden, %v: exit %d, want 2\n%s%s", hide, args, exit, stdout, stderr)
			}
		}
	}
}

// The script refuses other names, so a new field must keep to this form.
func TestOutsideCheck_AcceptsTheBrokersFieldNames(t *testing.T) {
	form := regexp.MustCompile(`^[a-z][a-z0-9_]*$`)
	for _, f := range reflect.VisibleFields(reflect.TypeFor[AuditEvent]()) {
		if name, _, _ := strings.Cut(f.Tag.Get("json"), ","); !form.MatchString(name) {
			t.Errorf("the script would refuse a log with the field %q", name)
		}
	}
}

// U+FFFD in an entry says that its hash may not fit for a harmless reason. It
// must not excuse a change, whatever seal somebody adds later.
func TestOutsideCheck_LaterSealIsNoExcuse(t *testing.T) {
	log := mixedLog(t)
	kept := lineOf(log[len(log)-1])
	edit := func(i int) []AuditEvent {
		out := append([]AuditEvent(nil), log...)
		out[i].AgentID, out[i].Detail = "somebody else", "\ufffd"
		return withSeal(t, out)
	}
	newer := edit(len(log) - 3)
	for _, args := range [][]string{nil, {"--seen", kept}} {
		if exit, stdout, stderr := runScript(t, exported(t, newer), args...); exit != 1 || !strings.Contains(stdout, "PROBLEM: "+newer[len(log)-3].ID+": ") {
			t.Errorf("%v: exit %d, want 1 and the entry\n%s%s", args, exit, stdout, stderr)
		}
	}

	// Nothing the broker wrote follows the last entry, so only the kept line helps.
	// The answer is that the file cannot be checked, which alone would sound
	// harmless, so it has to say what it means for a line from an earlier check.
	const meaning = "from an earlier check that found no problems, the file was changed"
	exit, stdout, stderr := runScript(t, exported(t, edit(len(log)-1)), "--seen", kept)
	if exit != 2 || strings.Contains(stdout, "last: ") || !strings.Contains(stderr, meaning) {
		t.Errorf("kept entry changed: exit %d, want 2 and what it means\n%s%s", exit, stdout, stderr)
	}
	// The same with an entry of the old kind added, which needs no key either.
	added := appendOld(edit(len(log) - 1)[:len(log)], "added")
	exit, stdout, stderr = runScript(t, exported(t, added), "--seen", kept)
	if exit != 2 || !strings.Contains(stderr, meaning) {
		t.Errorf("kept entry changed, old entry added: exit %d, want 2 and what it means\n%s%s", exit, stdout, stderr)
	}

	// The same holds for several entries at the end, as the docs say.
	several := append([]AuditEvent(nil), log...)
	for i := len(several) - 3; i < len(several); i++ {
		several[i].AgentID, several[i].Detail = "somebody else", "\ufffd"
	}
	several = withSeal(t, several)
	if exit, stdout, stderr = runScript(t, exported(t, several)); exit != 0 {
		t.Errorf("last entries, no kept line: exit %d, want 0, or change the docs\n%s%s", exit, stdout, stderr)
	}
	if exit, stdout, stderr = runScript(t, exported(t, several), "--seen", kept); exit != 2 {
		t.Errorf("last entries, kept line: exit %d, want 2\n%s%s", exit, stdout, stderr)
	}

	// The old rule does not say where a field ends, so this one's own hash fits.
	old := appendOld(log, "a|b")
	kept = lineOf(old[len(old)-1])
	old[len(old)-1].OrchID, old[len(old)-1].Detail = "orch|a", "b"
	if old[len(old)-1].Hash != oldHash(old[len(old)-1]) {
		t.Fatal("the changed entry should fit its hash")
	}
	exit, stdout, stderr = runScript(t, exported(t, withSeal(t, old)), "--seen", kept)
	if exit != 2 {
		t.Errorf("kept old entry divided differently: exit %d, want 2\n%s%s", exit, stdout, stderr)
	}
}

// The seal holds one line for each entry, made of the fingerprint the script
// computes and the saved hash. A saved hash that holds more than a hash could
// carry the lines of entries that were removed, so the seal would still fit.
func TestOutsideCheck_SavedHashThatIsNotAHash(t *testing.T) {
	al, _ := start(appendOld(nil, "bad\xffbyte", "one", "two", "three"))
	record(al, 2)
	log := al.Events()
	wantNoProblems(t, log)

	// The next entry is an old one, so its missing link is only a note.
	changed := without(without(log, 1), 1)
	changed[0].Hash += "\n" + computeHash(log[1]) + " " + log[1].Hash + "\n" + computeHash(log[2]) + " " + log[2].Hash
	if exit, stdout, stderr := runScript(t, exported(t, changed)); exit != 1 || !strings.Contains(stdout, "PROBLEM: "+changed[0].ID+": ") {
		t.Errorf("exit %d, want 1 and the entry\n%s%s", exit, stdout, stderr)
	}
}

// Honest logs, checked at the end with every line somebody can have kept on the
// way: the script's own after each start, and the ones in the broker's log.
func TestOutsideCheck_HonestLogsWithEveryKeptLine(t *testing.T) {
	type history struct {
		log     []AuditEvent
		script  []string // "last:" lines, only from checks that found no problems
		broker  []string // last saved entry at a start and at a stop
		refused int      // broker lines that name an entry a later seal covers
	}
	run := func(t *testing.T, h *history) {
		t.Helper()
		if n := len(h.log); n > 0 {
			h.broker = append(h.broker, lineOf(h.log[n-1]))
		}
		al, g := start(h.log)
		check := func() {
			events := al.Events()
			exit, stdout, stderr := runScript(t, exported(t, events))
			// A new broker has written nothing yet, and no export is empty.
			if want := map[bool]int{true: 2, false: 0}[len(events) == 0]; exit != want {
				t.Fatalf("exit %d, want %d for %d entries\n%s%s", exit, want, len(events), stdout, stderr)
			}
			if _, line, ok := strings.Cut(stdout, "\nlast: "); ok {
				h.script = append(h.script, strings.TrimSpace(line))
			}
		}
		check()
		record(al, 2)
		check()
		h.log = g.saved
		h.broker = append(h.broker, lineOf(h.log[len(h.log)-1]))
	}
	tests := []struct {
		name string
		play func(*testing.T, *history)
	}{
		{"new log", func(t *testing.T, h *history) { run(t, h); run(t, h) }},
		{"upgrade", func(t *testing.T, h *history) {
			h.log = appendOld(nil, "a", "bad\xffbyte", "b")
			h.refused = 1
			run(t, h)
			run(t, h)
		}},
		{"upgrade, the last old entry cannot be read", func(t *testing.T, h *history) {
			h.log = appendOld(nil, "a", "bad\xffbyte")
			h.refused = 1
			run(t, h)
		}},
		{"upgrade, back and forward twice", func(t *testing.T, h *history) {
			h.log = appendOld(nil, "a", "bad\xffbyte", "b")
			h.refused = 3
			for range 2 {
				run(t, h)
				h.log = appendOld(h.log, "bad\xfe", "a|b", "bad\xff")
			}
			run(t, h)
		}},
		{"old log with gaps", func(t *testing.T, h *history) {
			h.log = without(without(appendOld(nil, "bad\xff", "lost", "bad\xfe", "x", "lost", "y"), 4), 1)
			h.refused = 1
			run(t, h)
			run(t, h)
		}},
		{"v1.0.0 writes into its own gap before the upgrade", func(t *testing.T, h *history) {
			log := without(appendOld(nil, "a", "lost", "b"), 1)
			late := appendOld(nil, "a", "bad\xff")[1]
			late.PrevHash = log[1].Hash
			late.Hash = oldHash(late)
			h.log = []AuditEvent{log[0], late, log[1]}
			h.refused = 1
			run(t, h)
			run(t, h)
		}},
		{"the seal cannot be saved at first", func(t *testing.T, h *history) {
			old := appendOld(nil, "a", "bad\xffbyte", "b")
			g := &gateStore{saved: append([]AuditEvent(nil), old...), down: true}
			al := NewAuditLogWithEvents(g, old)
			al.Check()
			record(al, 3)
			g.down = false
			al.Flush(t.Context())
			h.log = g.saved
			h.broker, h.refused = []string{lineOf(old[2])}, 1
			run(t, h)
		}},
		{"the seal is never saved, the next start writes it", func(t *testing.T, h *history) {
			old := appendOld(nil, "a", "bad\xffbyte", "b")
			al := NewAuditLogWithEvents(&gateStore{saved: old, down: true}, old)
			al.Check()
			record(al, 3)
			h.log = old
			h.broker, h.refused = []string{lineOf(old[2])}, 2 // the same line twice
			run(t, h)
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := &history{}
			tt.play(t, h)
			wantNoProblems(t, h.log)
			doc := exported(t, h.log)
			for _, line := range h.script {
				if exit, stdout, stderr := runScript(t, doc, "--seen", line); exit != 0 {
					t.Errorf("%s from an earlier check: exit %d, want 0\n%s%s", line, exit, stdout, stderr)
				}
			}
			// The broker names the last entry before it writes the seal, so that one
			// line cannot vouch for old entries. It must say so and never raise an alarm.
			refused := 0
			for _, line := range h.broker {
				exit, stdout, stderr := runScript(t, doc, "--seen", line)
				if exit == 2 && strings.Contains(stderr, "covered only by a seal") {
					refused++
				} else if exit != 0 {
					t.Errorf("%s from the broker's log: exit %d\n%s%s", line, exit, stdout, stderr)
				}
			}
			if refused != h.refused {
				t.Errorf("%d lines of the broker's log refused, want %d", refused, h.refused)
			}
		})
	}
}
