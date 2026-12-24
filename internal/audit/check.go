// SPDX-License-Identifier: LicenseRef-PolyForm-Internal-Use-1.0.0

// check.go walks a saved log and seals the entries earlier releases wrote.

package audit

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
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
	missing  int // entries under the new rule that do not link to the one before
	badSeals int // seals that do not fit what comes before them
	// digest is what a seal written now would hold, see SealOldEntries.
	digest string
}

// walk checks every entry in log order. Entries carry no mark saying which rule
// they use: a mark could be forged, so both rules are tried, the new one first.
func walk(events []AuditEvent) walkResult {
	var r walkResult
	digest := sha256.New()
	prev := genesisHash
	var buf []byte
	for i := range events {
		e := &events[i]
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
			if strings.HasSuffix(e.Detail, " sha256="+hex.EncodeToString(digest.Sum(nil))) {
				r.unsealed = 0
			} else {
				// It covers nothing. The next seal does, and this one stays bad.
				r.badSeals++
			}
		}
		// After the seal check: a seal covers what is before it, not itself.
		buf = append(append(buf[:0], newRule[:]...), ' ')
		buf = append(append(buf, e.Hash...), '\n')
		digest.Write(buf)
		prev = e.Hash
	}
	r.digest = hex.EncodeToString(digest.Sum(nil))
	return r
}

// SealOldEntries records one [EventLogSealed] entry when the log holds entries
// under the old rule that no fitting seal covers: at the first start after an
// upgrade, and again after going back to an earlier release and forward. The
// broker calls it once at startup, before it serves.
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
func (a *AuditLog) SealOldEntries() {
	// Held throughout, so no entry can come between the walk and the seal.
	a.mu.Lock()
	defer a.mu.Unlock()

	r := walk(a.events)
	if r.unsealed == 0 {
		return
	}
	// Before the save: if that fails, its own log line follows.
	obs.Ok("audit", "seal", "sealing entries written by an earlier version",
		fmt.Sprintf("old_entries=%d", r.oldEntries), fmt.Sprintf("old_gaps=%d", r.oldGaps))
	a.record(EventLogSealed, "", "", "",
		fmt.Sprintf("old_entries=%d old_gaps=%d sha256=%s", r.oldEntries, r.oldGaps, r.digest),
		WithOutcome("success"))
}
