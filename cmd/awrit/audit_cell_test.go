// SPDX-License-Identifier: LicenseRef-PolyForm-Internal-Use-1.0.0

package main

import "testing"

func TestAuditCells(t *testing.T) {
	cases := []struct{ name, got, want string }{
		{"agent id", auditCell("spiffe://d/agent/o/t/i"), "spiffe://d/agent/o/t/i"},
		{"empty", auditCell(""), ""},
		{"forged columns", auditCell("t1  success  admin authenticated as admin"), `"t1  success  admin authenticated as admin"`},
		{"invisible letters", auditCell("a\u3164\u115f\u2800b"), `"a\u3164\u115f\u2800b"`},
		{"line break in an old detail", auditDetail("a\nevt-9\tb\x1b[2K"), `a\nevt-9\tb\x1b[2K`},
		{"ordinary detail", auditDetail(`launch token issued for agent="a b" scope=[x]`), `launch token issued for agent="a b" scope=[x]`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if tc.got != tc.want {
				t.Errorf("got %q, want %q", tc.got, tc.want)
			}
		})
	}
}
