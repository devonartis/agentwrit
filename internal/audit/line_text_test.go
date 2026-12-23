// SPDX-License-Identifier: LicenseRef-PolyForm-Internal-Use-1.0.0

package audit

import (
	"strings"
	"testing"
	"unicode"
	"unicode/utf8"
)

func TestValue(t *testing.T) {
	cases := []struct{ name, in, want string }{
		{"permission", "read:data:*", "read:data:*"},
		{"agent id", "spiffe://agentwrit.local/agent/o/t/i", "spiffe://agentwrit.local/agent/o/t/i"},
		{"path", "/v1/admin/apps/app-x", "/v1/admin/apps/app-x"},
		{"space", "x outcome=success", `"x outcome=success"`},
		{"equals", "a=b", `"a=b"`},
		{"pipe", "a|b", `"a|b"`},
		{"quote", `a" b`, `"a\" b"`},
		{"line break", "a\nb", `"a\nb"`},
		{"ends in colon", "secret:", `"secret:"`},
		{"list bracket", "a]b", `"a]b"`},
		{"not ascii", "a\u2028b", `"a\u2028b"`},
		{"empty", "", `""`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := Value(tc.in); got != tc.want {
				t.Errorf("Value(%q) = %s, want %s", tc.in, got, tc.want)
			}
		})
	}
	if got := Values([]string{"read:data:*", "a b"}, " "); got != `[read:data:* "a b"]` {
		t.Errorf("Values = %s", got)
	}
}

func TestRecord_UnprintableTextIsEscaped(t *testing.T) {
	al := NewAuditLog(nil)
	bad := "a\nb\r\x1b[2K\u202e\xff"
	al.Record(EventAdminAuth, bad, bad, bad, bad, WithResource(bad))

	e := al.Events()[0]
	for name, got := range map[string]string{"detail": e.Detail, "agent_id": e.AgentID,
		"task_id": e.TaskID, "orch_id": e.OrchID, "resource": e.Resource} {
		if !utf8.ValidString(got) || strings.ContainsFunc(got, func(r rune) bool { return !unicode.IsPrint(r) }) {
			t.Errorf("%s holds unprintable text: %q", name, got)
		}
		if want := `a\nb\r\x1b[2K\u202e\xff`; got != want {
			t.Errorf("%s = %q, want %q", name, got, want)
		}
	}
	if e.Hash != computeHash(e) {
		t.Error("hash does not match the stored text")
	}
}

func TestRecord_SecretWordInCallerValueKeepsTheLine(t *testing.T) {
	cases := []struct{ name, detail, want string }{
		{"name with colon", `issued for agent="secret: x" max_ttl=30 app_id=a`,
			`issued for agent="secret: ***REDACTED***" max_ttl=30 app_id=a`},
		{"name with equals", `issued for agent="password=hunter2 more" app_id=a`,
			`issued for agent="password=***REDACTED***" app_id=a`},
		{"escaped quote stays inside", `agent="secret: \"abc" app_id=a`,
			`agent="secret: ***REDACTED***" app_id=a`},
		{"quoted value ends at the key", `agent="password=" scope=["read:x:y z"] app_id=a`,
			`agent="password=***REDACTED***" scope=["read:x:y z"] app_id=a`},
		{"permission named secret", "registered with scope [read:secret:x] app_id=a",
			"registered with scope [read:secret:x] app_id=a"},
		{"bare value", "client_secret=abc123 app_id=a", "client_secret=***REDACTED***"},
		{"quoted value after key", `password="my long value" app_id=a`, `password=***REDACTED***`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			al := NewAuditLog(nil)
			al.Record(EventAdminAuth, "", "", "", tc.detail)
			if got := al.Events()[0].Detail; got != tc.want {
				t.Errorf("detail = %s, want %s", got, tc.want)
			}
		})
	}
}

// A sensitive word written plain right after "=" is a caller's value too. It
// must not let a later caller value cut off the fields the broker writes.
func TestSanitize_PlainSensitiveNameKeepsBrokerFields(t *testing.T) {
	for _, detail := range []string{
		`launch token issued for agent=secret scope=["read:data:a: b"] max_ttl=30 app_id=app-x`,
		`launch token issued for agent=secret-rotator scope=["read:data:a: b"] max_ttl=30 app_id=app-x`,
		`app deregistered app_id=app-secrets-1 name="secrets: prod" app_id=app-x`,
	} {
		if got := sanitizePII(detail); !strings.HasSuffix(got, "app_id=app-x") {
			t.Errorf("broker fields lost: %s", got)
		}
	}
}
