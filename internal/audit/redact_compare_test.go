// SPDX-License-Identifier: LicenseRef-PolyForm-Internal-Use-1.0.0

package audit

import (
	"strings"
	"testing"
)

// developRedaction is the redaction as it was before caller values were quoted.
// Kept as the floor: a secret it hid must never be stored now, with one
// exception, see storedPermission.
func developRedaction(detail string) string {
	words := []string{"secret", "password", "token_value", "private_key"}
	found := false
	for _, w := range words {
		found = found || strings.Contains(strings.ToLower(detail), w)
	}
	if !found {
		return detail
	}
	for _, sep := range []string{"=", ": "} {
		parts := strings.SplitN(detail, sep, 2)
		if len(parts) == 2 {
			for _, w := range words {
				if strings.Contains(strings.ToLower(parts[0]), w) {
					return parts[0] + sep + "***REDACTED***"
				}
			}
		}
	}
	return detail
}

// storedPermission is the exception to the floor. A list made only of
// well-formed permissions is stored as written, because the operator must be
// able to read what was granted, whatever a permission is named. These are the
// shapes of the table below that are such a list.
var storedPermission = map[string]bool{
	"list read:data:secret is: HUNTER2":  true,
	"comma read:data:secret is: HUNTER2": true,
}

func TestSanitizeHidesAllThatDevelopHid(t *testing.T) {
	const s = "HUNTER2"
	values := []string{
		"secret=" + s, "secret: " + s, "secret key: " + s, "client secret for x: " + s,
		"password is: " + s, "secret.value=" + s, "secret(v2)=" + s, "secret/prod=" + s,
		"secret:x=" + s, "my-secret key = " + s, "SECRET KEY: " + s, "a=b password: " + s,
		`password="` + s + `"`, `{"password": "` + s + `"}`, "private_key of the app: " + s,
		"token_value [prod]: " + s, "secret, then more: " + s, "passwords | all: " + s,
		"reason=wrong_secret: " + s, "read:data:secret is: " + s, "secret\tkey: " + s,
		`password "abc: ` + s + `"`,
	}
	lists := [][]string{
		{"password=", s}, {"password=A", s}, {"secret key: " + s}, {"read:data:x", "secret: " + s},
		{"secret", "a: " + s}, {"my password", "=" + s}, {"password:", "is: " + s},
		{"read:secret:x", "a=" + s}, {"password=", "a]b", s},
	}
	type shape struct{ name, detail, tail string }
	var shapes []shape
	const tail = " max_ttl=300 app_id=a"
	for _, v := range values {
		shapes = append(shapes,
			shape{"quoted " + v, "issued for agent=" + Value(v) + tail, tail},
			shape{"list " + v, "scope=" + Values([]string{"read:data:x", v}, " ") + tail, tail},
			shape{"comma " + v, "actual=" + Values([]string{v, "read:data:x"}, ",") + " | path=/v1/x", " | path=/v1/x"},
			shape{"raw " + v, "reason " + v, ""})
	}
	for _, l := range lists {
		name := strings.Join(l, "/")
		shapes = append(shapes,
			shape{"list " + name, "scope=" + Values(l, " ") + tail, tail},
			shape{"comma " + name, "actual=" + Values(l, ",") + " | path=/v1/x", " | path=/v1/x"})
	}
	hid := 0
	for _, tc := range shapes {
		if strings.Contains(developRedaction(tc.detail), s) {
			continue
		}
		hid++
		got := sanitizePII(tc.detail)
		if storedPermission[tc.name] {
			if got != tc.detail {
				t.Errorf("%s: permission list changed: %s", tc.name, got)
			}
		} else if strings.Contains(got, s) {
			t.Errorf("%s: stored %s", tc.name, got)
		} else if tc.tail != "" && !strings.HasSuffix(got, tc.tail) {
			t.Errorf("%s: lost the broker's fields: %s", tc.name, got)
		}
	}
	if hid < len(values)*3 {
		t.Fatalf("only %d shapes were hidden by develop; the table is not testing much", hid)
	}
}

// A refused renewal names its owner and then a reason. A real secret in the
// reason stays masked, whatever the owner is called.
func TestSanitizeMasksSecretAfterOwner(t *testing.T) {
	for _, owner := range []string{"spiffe://d/agent/o/t/i", "spiffe://d/agent/reset-password/rotate-secrets/i", "app:app-secret-x-0a1b"} {
		d := "token renewal failed for agent=" + owner + " | password: hunter2 jti=0a1b"
		if got := sanitizePII(d); strings.Contains(got, "hunter2") {
			t.Errorf("stored %q", got)
		}
	}
}

// Text the broker writes around a word such as "secret" stays.
func TestSanitizeKeepsBrokerFields(t *testing.T) {
	for _, d := range []string{
		"registered with scope [read:secret:x] app_id=a",
		"registered with scope [read:data:secret] app_id=a",
		"scope violation: requested [secret:data:x] exceeds allowed [read:data:*] app_id=a",
		"client_id=x reason=wrong_secret app_id=a",
		"issued for agent=secret scope=[read:data:*] max_ttl=300",
		"app=secret-app client_id=sa-1 scopes=[read:data:*] token_ttl=60",
		"token renewal refused for owner=app:app-secret-x-0a1b | only agent tokens can be renewed jti=0a1b",
		"token renewal failed for agent=spiffe://d/agent/reset-password/rotate-secrets/i | session limit reached sid=1 jti=2",
		"delegation from spiffe://d/agent/o/secret/i to x scope=[read:data:x] depth=1",
		"scope_violation | required=a:b:c | path=/v1/secrets | reason=caller_kind",
	} {
		if got := sanitizePII(d); got != d {
			t.Errorf("changed %q to %q", d, got)
		}
	}
}
