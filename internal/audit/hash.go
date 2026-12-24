// SPDX-License-Identifier: LicenseRef-PolyForm-Internal-Use-1.0.0

// hash.go holds the two rules for an entry's hash. New entries use only
// computeHash. An auditor recomputes both from the API's JSON, so any change
// here makes saved logs stop checking; docs/concepts.md describes them. The
// exception is the old hash of an entry with bytes that are not text: the JSON
// does not show those bytes, so only the seal covers it (see SealOldEntries).

package audit

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

// genesisHash is the PrevHash of the first entry.
var genesisHash = strings.Repeat("0", 64)

var hexHash = regexp.MustCompile(`^[0-9a-f]{64}$`)

// computeHash is the rule for every new entry: a first line naming the rule,
// then one line name:length:value for each field that has a value, sorted by
// name. The length is in bytes and says where the value ends, so text inside a
// value can never be read as another field.
//
// An empty or zero field is left out, also detail, which the JSON shows even when
// it is empty. That lets a field be added later without changing the hash of
// entries that do not have it. A new field must be text or a whole number, and
// must be added here;
// TestComputeHash_CoversEveryFieldTheAPIReturns fails if it is not.
func computeHash(e AuditEvent) string {
	h := hexSum(appendNewRule(nil, &e))
	return string(h[:])
}

// appendNewRule appends to b the text that computeHash hashes. The walk of a
// whole log reuses one buffer for it.
func appendNewRule(b []byte, e *AuditEvent) []byte {
	b = append(b, "agentwrit-audit-v2\n"...)
	text := func(name, value string) {
		if value == "" {
			return
		}
		if !utf8.ValidString(value) {
			// Only entries saved by early releases. One U+FFFD for each bad byte
			// is what the API's JSON shows, so it is what an auditor can hash.
			value = string([]rune(value))
		}
		b = append(b, name...)
		b = append(b, ':')
		b = strconv.AppendInt(b, int64(len(value)), 10)
		b = append(b, ':')
		b = append(b, value...)
		b = append(b, '\n')
	}
	number := func(name string, value int64) {
		if value != 0 {
			text(name, strconv.FormatInt(value, 10))
		}
	}
	text("agent_id", e.AgentID)
	number("bytes_transferred", e.BytesTransferred)
	text("deleg_chain_hash", e.DelegChainHash)
	number("deleg_depth", int64(e.DelegDepth))
	text("detail", e.Detail)
	text("event_type", e.EventType)
	text("id", e.ID)
	text("orch_id", e.OrchID)
	text("outcome", e.Outcome)
	text("prev_hash", e.PrevHash)
	text("resource", e.Resource)
	text("task_id", e.TaskID)
	text("timestamp", e.Timestamp.Format(time.RFC3339Nano))
	return b
}

// appendOldRule appends the text every release hashed before computeHash. It is
// for checking saved entries only, never for new ones: it does not mark where a
// field ends. Never add a field to it.
func appendOldRule(b []byte, e *AuditEvent) []byte {
	return fmt.Appendf(b, "%s|%s|%s|%s|%s|%s|%s|%s|%s|%s|%d|%s|%d",
		e.PrevHash, e.ID, e.Timestamp.Format(time.RFC3339Nano),
		e.EventType, e.AgentID, e.TaskID, e.OrchID, e.Detail,
		e.Resource, e.Outcome, e.DelegDepth, e.DelegChainHash, e.BytesTransferred)
}

// hexSum is the SHA-256 of b in lowercase hex.
func hexSum(b []byte) (out [2 * sha256.Size]byte) {
	h := sha256.Sum256(b)
	hex.Encode(out[:], h[:])
	return out
}
