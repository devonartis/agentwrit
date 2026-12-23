// SPDX-License-Identifier: LicenseRef-PolyForm-Internal-Use-1.0.0

// line_text.go keeps text a caller chose from being read as the broker's own
// words in an audit entry.

package audit

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

// plainValue matches a value that cannot be mistaken for anything else in a
// detail line: no space, "=", "|", quote, comma or bracket, and no colon at the
// end (the broker writes ": " itself).
var plainValue = regexp.MustCompile(`^[A-Za-z0-9._:/*@-]*[A-Za-z0-9._/*@-]$`)

// Value formats one caller-chosen value for an audit detail. Every call site
// that writes such a value (a name, a permission, a path, a target) must use it
// or [Values]; [AuditLog.Record] cannot tell caller text from broker text.
// Plain values come back unchanged, anything else quoted as Go ASCII.
func Value(s string) string {
	if plainValue.MatchString(s) {
		return s
	}
	return strconv.QuoteToASCII(s)
}

// Values formats a caller-chosen list as [a b], each element through [Value].
// sep is " " for the lists the broker prints in brackets; "," matches the
// held-permissions field of scope_violation, which has no brackets.
func Values(values []string, sep string) string {
	out := make([]string, len(values))
	for i, v := range values {
		out[i] = Value(v)
	}
	if sep == "," {
		return strings.Join(out, sep)
	}
	return "[" + strings.Join(out, sep) + "]"
}

// printable writes unprintable characters and broken UTF-8 as escapes, so one
// entry stays one line and the text read back from the database or the API is
// the text that was hashed. Record applies it to every text field a caller can
// reach, including structured ones, as a backstop to [Value].
func printable(s string) string {
	if utf8.ValidString(s) && !strings.ContainsFunc(s, func(r rune) bool { return !unicode.IsPrint(r) }) {
		return s
	}
	var b strings.Builder
	for i := 0; i < len(s); {
		r, size := utf8.DecodeRuneInString(s[i:])
		switch {
		case r == utf8.RuneError && size == 1:
			fmt.Fprintf(&b, `\x%02x`, s[i])
		case !unicode.IsPrint(r):
			q := strconv.QuoteRuneToASCII(r)
			b.WriteString(q[1 : len(q)-1])
		default:
			b.WriteRune(r)
		}
		i += size
	}
	return b.String()
}

const redacted = "***REDACTED***"

const quotedPattern = `"(?:\\.|[^"\\])*"`

var (
	sensitiveWord = regexp.MustCompile(`(?i)secret|password|private_key|token_value`)
	// The first sensitive word of a value and the first separator after it.
	wordThenSep = regexp.MustCompile(`(?is)(?:secret|password|private_key|token_value).*?(?:=|: )`)
	quotedText  = regexp.MustCompile(quotedPattern)
	// Where a caller's value sits in a detail line: a quoted string, a list as
	// [Values] writes it, or the comma list after "actual=".
	callerText = regexp.MustCompile(quotedPattern +
		`|\[(?:` + quotedPattern + `|[^\]"])*\]` +
		`|actual=(?:` + quotedPattern + `|[^\s",|]+)(?:,(?:` + quotedPattern + `|[^\s",|]+))*`)
	// An agent id written plain: the broker's own, so a task named "secret" in
	// it does not hide the rest of the entry.
	agentIDText = regexp.MustCompile(`spiffe://[A-Za-z0-9._/-]+(?:[ |,\]]|$)`)
)

// listItem matches one element of a list as [Values] writes it.
var listItem = regexp.MustCompile(quotedPattern + `|[^\s,\[\]"]+`)

// permissionList reports whether v is a list made only of well-formed
// permissions, action:resource:identifier with no part empty. That is the rule
// of authz.ParseScope, repeated here because authz imports this package. The
// only lists the audit callers write are permission lists.
func permissionList(v string) bool {
	list, comma := strings.CutPrefix(v, "actual=")
	if !comma && !strings.HasPrefix(v, "[") {
		return false
	}
	for _, item := range listItem.FindAllString(list, -1) {
		if unquoted, err := strconv.Unquote(item); err == nil {
			item = unquoted
		}
		parts := strings.SplitN(item, ":", 3)
		if len(parts) != 3 || parts[0] == "" || parts[1] == "" || parts[2] == "" {
			return false
		}
	}
	return true
}

// sanitizePII masks sensitive data in audit detail strings.
//
// A list of well-formed permissions is stored as written, so the operator can
// read everything that was granted or asked for. A permission is not treated as
// a secret: it is in the token's claims and the app record.
//
// Inside any other caller's value (see [Value] and [Values]) it masks from the
// first separator after a sensitive word to the end of that value or list, so a
// word such as "secret" in a name cannot remove the broker's own fields that
// follow. In all other text, a sensitive word before the line's first "=" or ": " masks
// everything after it.
func sanitizePII(detail string) string {
	cut := bareCut(detail)
	head := detail
	if cut >= 0 {
		head = detail[:cut]
	}
	head = callerText.ReplaceAllStringFunc(head, maskValue)
	if cut >= 0 {
		head += redacted
	}
	return head
}

// bareCut returns where to cut the line for a sensitive word outside any
// caller value, or -1. Words inside caller values are hidden from it first,
// except a quoted word that is itself a key ("password": x).
func bareCut(detail string) int {
	blank := func(s string) string {
		return sensitiveWord.ReplaceAllStringFunc(s, func(w string) string { return strings.Repeat("_", len(w)) })
	}
	bare := []byte(detail)
	for _, re := range []*regexp.Regexp{callerText, agentIDText} {
		for _, loc := range re.FindAllStringIndex(detail, -1) {
			after := detail[loc[1]:]
			if strings.HasPrefix(after, "=") || strings.HasPrefix(after, ": ") {
				continue
			}
			hidden := blank(detail[loc[0]:loc[1]])
			// A value right after "=" is a caller's: its separators must not
			// count for a plain word before it, such as agent=secret.
			if loc[0] > 0 && detail[loc[0]-1] == '=' {
				hidden = strings.NewReplacer("=", "_", ": ", "__").Replace(hidden)
			}
			copy(bare[loc[0]:loc[1]], hidden)
		}
	}
	for _, sep := range []string{"=", ": "} {
		if i := strings.Index(string(bare), sep); i >= 0 && sensitiveWord.Match(bare[:i]) {
			return i + len(sep)
		}
	}
	return -1
}

// maskValue masks one caller value and closes what the mask cut open. A
// permission list is left whole.
func maskValue(v string) string {
	loc := wordThenSep.FindStringIndex(v)
	if loc == nil || permissionList(v) {
		return v
	}
	closer := ""
	for _, q := range quotedText.FindAllStringIndex(v, -1) {
		if q[0] < loc[1] && loc[1] < q[1] {
			closer = `"`
		}
	}
	if strings.HasPrefix(v, "[") {
		closer += "]"
	}
	return v[:loc[1]] + redacted + closer
}
