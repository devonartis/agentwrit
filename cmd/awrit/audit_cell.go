// SPDX-License-Identifier: LicenseRef-PolyForm-Internal-Use-1.0.0

package main

import (
	"strconv"
	"strings"
	"unicode"

	"github.com/devonartis/agentwrit/internal/audit"
)

// auditCell formats a field that can hold a caller's text, such as the agent id
// of a revoke, for the audit table. The stored value and the filters are not
// changed: without this, spaces or invisible characters in it could draw
// columns that look like another entry.
func auditCell(s string) string {
	if s == "" {
		return ""
	}
	return audit.Value(s)
}

// auditDetail keeps one entry on one table line. Entries saved by earlier
// brokers can hold line breaks and tabs.
func auditDetail(s string) string {
	var b strings.Builder
	for _, r := range s {
		if unicode.IsPrint(r) {
			b.WriteRune(r)
			continue
		}
		q := strconv.QuoteRuneToASCII(r)
		b.WriteString(q[1 : len(q)-1])
	}
	return b.String()
}
