// SPDX-License-Identifier: LicenseRef-PolyForm-Internal-Use-1.0.0

package audit

import (
	"fmt"
	"testing"
)

// The operator must be able to read every permission an entry lists, and the
// broker's fields after it, whatever a permission is named. Each line below is
// built the way its call site builds it.
func TestSanitize_PermissionListsAreStoredWhole(t *testing.T) {
	lines := []struct {
		name  string
		build func(perms []string) string
	}{
		{"app_registered", func(p []string) string {
			return fmt.Sprintf("app=a client_id=c scopes=%s token_ttl=60", Values(p, " "))
		}},
		{"app_updated", func(p []string) string {
			return fmt.Sprintf("app_id=a scopes=%s updated_by=admin", Values(p, " "))
		}},
		{"launch_token_issued", func(p []string) string {
			return fmt.Sprintf("launch token issued for agent=a scope=%s max_ttl=30 created_by=c app_id=a", Values(p, " "))
		}},
		{"scope_ceiling_exceeded", func(p []string) string {
			return fmt.Sprintf("app=a requested=%s ceiling=%s", Values(p, " "), Values(p, " "))
		}},
		{"registration over the launch token", func(p []string) string {
			return fmt.Sprintf("scope violation: requested %s exceeds allowed %s", Values(p, " "), Values(p, " "))
		}},
		{"registration over the app's limit", func(p []string) string {
			return fmt.Sprintf("scope violation: requested %s exceeds the app's current limit %s app_id=a", Values(p, " "), Values(p, " "))
		}},
		{"agent_registered", func(p []string) string {
			return "Agent registered with scope " + Values(p, " ") + " app_id=a"
		}},
		{"delegation refused", func(p []string) string {
			return fmt.Sprintf("delegation_attenuation_violation | delegator=d | target=t | requested=%s | allowed=%s", Values(p, " "), Values(p, " "))
		}},
		{"delegation_created", func(p []string) string {
			return fmt.Sprintf("delegation from d to t scope=%s depth=1", Values(p, " "))
		}},
		{"scope_violation", func(p []string) string {
			return "scope_violation | required=a:b:c | actual=" + Values(p, ",") + " | path=/v1/x | reason=caller_kind"
		}},
		{"scope_violation, any of", func(p []string) string {
			return fmt.Sprintf("scope_violation | required_any=%v | actual=%s | path=/v1/x", []string{"a:b:c"}, Values(p, ","))
		}},
	}
	names := []string{
		"read:data:secret=x",
		"read:data:secret: x",
		"read:data:client secret for x: y",
		"read:secret:a=b",
		"read:data:password=",
		"read:data:PRIVATE_KEY = x",
		`read:data:token_value]="x": y`,
		"read:password:*",
	}
	for _, line := range lines {
		for _, name := range names {
			t.Run(line.name+"/"+name, func(t *testing.T) {
				// Twice the same name, then others: nothing after it may go.
				d := line.build([]string{name, "write:data:everything", name, "read:data:last"})
				if got := sanitizePII(d); got != d {
					t.Errorf("stored %s\n  want %s", got, d)
				}
			})
		}
	}
}

// Anything in a list that is not a well-formed permission keeps the earlier
// masking, to the end of the list.
func TestSanitize_OtherListsStayMasked(t *testing.T) {
	cases := []struct{ name, detail, want string }{
		{"no action and resource", "requested " + Values([]string{"secret=x", "read:data:y"}, " ") + " app_id=a",
			`requested ["secret=***REDACTED***"] app_id=a`},
		{"empty part", "scope " + Values([]string{"read::secret=x"}, " ") + " app_id=a",
			`scope ["read::secret=***REDACTED***"] app_id=a`},
		{"split over elements", "scope " + Values([]string{"read:secret:x", "a=HUNTER2"}, " ") + " app_id=a",
			`scope [read:secret:x "a=***REDACTED***"] app_id=a`},
		{"comma list", "actual=" + Values([]string{"password=", "HUNTER2"}, ",") + " | path=/v1/x",
			`actual="password=***REDACTED***" | path=/v1/x`},
		{"one value, not a list", `name="read:data:secret=x" app_id=a`, `name="read:data:secret=***REDACTED***" app_id=a`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := sanitizePII(tc.detail); got != tc.want {
				t.Errorf("stored %s\n  want %s", got, tc.want)
			}
		})
	}
}
