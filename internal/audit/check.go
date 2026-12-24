// SPDX-License-Identifier: LicenseRef-PolyForm-Internal-Use-1.0.0

// check.go checks a saved log at startup, tells the operator what is wrong with
// it, and seals the entries earlier releases wrote.

package audit

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"hash"
	"strings"

	"github.com/devonartis/agentwrit/internal/obs"
)

// walkResult is what a walk of the log found.
type walkResult struct {
	oldEntries int // entries under the old rule
	unsealed   int // of those, the ones after the last seal that fits
	// oldGaps counts entries under the old rule that do not link to the entry
	// before them. Early releases could drop an entry when a save failed, so
	// this is not proof of a change by itself.
	oldGaps  int
	changed  int // entries whose hash fits neither rule
	missing  int // entries not under the old rule that do not link to the one before
	badSeals int // seals that do not fit what comes before them
	// first holds the ids of the first few entries at which a problem was found.
	first []string
	// sealHash has taken in every entry walked, see addToSeal.
	sealHash hash.Hash
}

// problems counts what no release leaves behind by itself, with one exception:
// a seal can also stop fitting after going back to v1.0.0, see seal. It is
// counted all the same. Leaving out the late entries shows whether a sealed entry
// was changed or removed, but not who added the late ones. The broker leaves that
// check to the operator, see docs/troubleshooting.md.
func (r *walkResult) problems() int { return r.changed + r.missing + r.badSeals }

// maxFirst bounds walkResult.first.
const maxFirst = 5

// walk checks every entry in log order. Entries carry no mark saying which rule
// they use: a mark could be forged, so both rules are tried, the new one first.
func walk(events []AuditEvent) walkResult {
	r := walkResult{sealHash: sha256.New()}
	prev := genesisHash
	var buf []byte
	for i := range events {
		e := &events[i]
		before := r.problems()
		buf = appendNewRule(buf[:0], e)
		newRule := hexSum(buf)
		isNew := string(newRule[:]) == e.Hash
		isOld := false
		// Every release wrote a 64-digit prev_hash. Requiring it means the text
		// hashed under one rule can never be the text hashed under the other.
		if !isNew && hexHash.MatchString(e.PrevHash) {
			buf = appendOldRule(buf[:0], e)
			h := hexSum(buf)
			isOld = string(h[:]) == e.Hash
		}
		switch {
		case isOld:
			r.oldEntries++
			r.unsealed++
		case !isNew:
			r.changed++
		}
		if e.PrevHash != prev {
			if isOld {
				r.oldGaps++
			} else {
				r.missing++
			}
		}
		if isNew && e.EventType == EventLogSealed {
			if strings.HasSuffix(e.Detail, " sha256="+hex.EncodeToString(r.sealHash.Sum(nil))) {
				r.unsealed = 0
			} else {
				// It covers nothing. The next seal does, and this one stays bad.
				r.badSeals++
			}
		}
		// After the seal check: a seal covers what is before it, not itself.
		buf = addToSeal(r.sealHash, buf, newRule[:], e.Hash)
		if r.problems() > before && len(r.first) < maxFirst {
			r.first = append(r.first, e.ID)
		}
		prev = e.Hash
	}
	return r
}

// addToSeal adds one entry to the hash a seal holds: "<hash under the new rule>
// <saved hash>\n". It returns buf for reuse.
func addToSeal(h hash.Hash, buf, newRule []byte, saved string) []byte {
	buf = append(append(buf[:0], newRule...), ' ')
	buf = append(append(buf, saved...), '\n')
	h.Write(buf)
	return buf
}

// Check walks the saved log once and tells the operator what it found. The
// broker calls it at startup, before it serves, so nothing else writes yet.
//
// It never stops the broker. If it did, anyone able to change one row could turn
// off every credential. Instead [AuditLog.IntegrityProblems] stays above 0 until
// the log is replaced, and every start writes one [EventLogCheckFailed] entry.
//
// The check needs no key, so it cannot find a log in which every later hash was
// computed again while the broker was stopped, or one cut off at the end. The
// line LogLastSaved writes, kept somewhere else, is what shows those.
func (a *AuditLog) Check() {
	a.mu.Lock()
	defer a.mu.Unlock()

	a.logLastSaved("start")
	r := walk(a.events)
	if r.oldGaps > 0 {
		obs.Warn("audit", "check", "the part of the audit log an earlier version wrote has gaps; "+
			"those versions could leave one when a save failed, so they are not counted as problems",
			fmt.Sprintf("old_gaps=%d", r.oldGaps))
	}
	if n := r.problems(); n > 0 {
		a.problems.Store(int64(n))
		obs.AuditIntegrityProblems.Set(float64(n))
		a.reportProblems(&r)
	}
	// Last, so what is wrong is reported first and the seal covers the report.
	if r.unsealed > 0 {
		a.seal(&r)
	}
}

// reportProblems writes one log line and one entry, and adds that entry to r's
// seal hash. The ids come from the file, so they can be any text.
func (a *AuditLog) reportProblems(r *walkResult) {
	counts := []string{fmt.Sprintf("changed=%d", r.changed), fmt.Sprintf("missing=%d", r.missing),
		fmt.Sprintf("bad_seals=%d", r.badSeals)}
	first := make([]string, len(r.first))
	for i, id := range r.first {
		first[i] = fromFile(id)
	}
	msg := "the saved audit log does not check out: entries were changed or removed. " +
		"The broker keeps serving. Keep the database file as evidence and see docs/troubleshooting.md"
	if r.badSeals == r.problems() {
		msg = "the saved audit log does not check out: a seal does not fit the entries before it. Either entries " +
			"were changed, removed or added, or this broker went back to v1.0.0 for a while on a log with gaps and " +
			"wrote in front of the seal. The broker keeps serving. Keep the database file as evidence; " +
			"docs/troubleshooting.md says how to check the sealed entries"
	}
	obs.Fail("audit", "check", msg, append(counts, "first="+strings.Join(first, " "))...)

	a.record(EventLogCheckFailed, "", "", "", strings.Join(counts, " ")+" first="+first[0])
	e := &a.events[len(a.events)-1]
	addToSeal(r.sealHash, nil, []byte(e.Hash), e.Hash)
}

// IntegrityProblems is the number of problems Check found when the broker
// started. Read by GET /v1/health.
func (a *AuditLog) IntegrityProblems() int { return int(a.problems.Load()) }

// LogLastSaved writes the number of saved entries and the id and hash of the
// last one to the broker log. An operator who keeps that log elsewhere can
// later see that this entry was rewritten or cut off. Check writes the same line
// at startup; the broker calls this one at a clean stop. when is "start" or
// "stop".
func (a *AuditLog) LogLastSaved(when string) {
	a.mu.RLock()
	defer a.mu.RUnlock()
	a.logLastSaved(when)
}

// logLastSaved is LogLastSaved for a caller that holds mu. Entries that are not
// saved do not count: they are lost if the broker stops, and their ids are then
// used again.
func (a *AuditLog) logLastSaved(when string) {
	ctx := []string{fmt.Sprintf("entries=%d", a.saved)}
	if a.saved > 0 {
		last := &a.events[a.saved-1]
		ctx = append(ctx, "last_id="+fromFile(last.ID), "last_hash="+fromFile(last.Hash))
	}
	obs.Ok("audit", when, "saved audit log", ctx...)
}

// fromFile formats an id or hash read from the database, which somebody may have
// replaced with other text, for a log line or a detail. The limit is the length
// of a hash.
func fromFile(s string) string {
	if len(s) > 64 {
		s = s[:64] + "..."
	}
	return Value(s)
}

// seal records one [EventLogSealed] entry. Check calls it when the log holds
// entries under the old rule that no fitting seal covers: at the first start
// after an upgrade, and again after going back to an earlier release and forward.
//
// A seal can stop fitting on a log nobody touched: v1.0.0 numbers entries by
// counting rows, so on a log with gaps it writes in front of an existing seal.
// The old entries then get a new seal, and the old seal stays as it is.
//
// Why: the old rule does not mark where a field ends, so an old entry's own hash
// cannot show every change to it. The seal holds a SHA-256 over one line for
// each entry before it, "<hash under the new rule> <saved hash>\n". From then on
// a change to those entries, or a removal, no longer fits the seal. Somebody who
// can write to the database file and also recomputes the seal and every later
// hash is not found: the hashes need no key. The seal says nothing about changes
// made before it was written.
//
// It covers every entry, not only the old ones, so that removing a new entry in
// front of an old one is not taken for a gap an earlier release left.
//
// Saved entries are never rewritten. If saving the seal fails it is held and
// retried like any entry; if the broker stops first, the next start writes it.
//
// The caller has held mu since the walk, so no entry can come in between.
func (a *AuditLog) seal(r *walkResult) {
	// Before the save: if that fails, its own log line follows.
	obs.Ok("audit", "seal", "sealing entries written by an earlier version",
		fmt.Sprintf("old_entries=%d", r.oldEntries), fmt.Sprintf("old_gaps=%d", r.oldGaps))
	a.record(EventLogSealed, "", "", "",
		fmt.Sprintf("old_entries=%d old_gaps=%d sha256=%s", r.oldEntries, r.oldGaps, hex.EncodeToString(r.sealHash.Sum(nil))),
		WithOutcome("success"))
}
