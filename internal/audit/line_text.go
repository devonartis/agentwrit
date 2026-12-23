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

// A sensitive key and its separator, such as "client_secret=" or "password: ".
const sensitiveKey = `(?i)(?:secret|password|private_key|token_value)[A-Za-z0-9_-]*(?:\\?["'])?\s*(?:=|:\s)\s*`

var (
	quotedText    = regexp.MustCompile(`"(?:\\.|[^"\\])*"`)
	keyInQuotes   = regexp.MustCompile(sensitiveKey)
	keyBareValue  = regexp.MustCompile(`(` + sensitiveKey + `)[^\s"|,\[\]]+`)
	keyAtTheEndOf = regexp.MustCompile(sensitiveKey + `$`)
)

// sanitizePII masks sensitive data in audit detail strings. It never reaches
// past the value: a caller who puts a word such as "secret" in a name must not
// be able to remove the rest of the entry. Inside quotes (see [Value]) it
// masks from the separator to the closing quote; outside, the one word or
// quoted text that follows the key.
func sanitizePII(detail string) string {
	var b strings.Builder
	rest, keyBefore := detail, false
	for {
		loc := quotedText.FindStringIndex(rest)
		if loc == nil {
			b.WriteString(keyBareValue.ReplaceAllString(rest, "${1}"+redacted))
			return b.String()
		}
		bare, quoted := rest[:loc[0]], rest[loc[0]:loc[1]]
		if bare != "" {
			keyBefore = keyAtTheEndOf.MatchString(bare)
			b.WriteString(keyBareValue.ReplaceAllString(bare, "${1}"+redacted))
		}
		inner := quoted[1 : len(quoted)-1]
		switch key := keyInQuotes.FindStringIndex(inner); {
		case keyBefore:
			b.WriteString(redacted)
		case key != nil:
			b.WriteString(`"` + inner[:key[1]] + redacted + `"`)
		default:
			b.WriteString(quoted)
		}
		rest, keyBefore = rest[loc[1]:], false
	}
}
