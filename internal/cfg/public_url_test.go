// SPDX-License-Identifier: LicenseRef-PolyForm-Internal-Use-1.0.0

package cfg

import (
	"strings"
	"testing"
)

// P2-1: AA_PUBLIC_URL is the address agents use to reach the broker.
func TestLoadPublicURL(t *testing.T) {
	cases := []struct {
		value string
		ok    bool
	}{
		{"", true},
		{"https://broker.example", true},
		{"http://broker:8080/base", true},
		{"broker.example", false},
		{"ftp://broker.example", false},
		{"https://", false},
		{"https://broker.example?x=1", false},
		{"https://broker.example#f", false},
		{"https://user@broker.example", false},
	}
	for _, tc := range cases {
		t.Run(tc.value, func(t *testing.T) {
			t.Setenv("AA_ADMIN_SECRET", "unit-test-secret-value-0123456789")
			t.Setenv("AA_PUBLIC_URL", tc.value)
			c, err := Load()
			if tc.ok != (err == nil) {
				t.Fatalf("Load error = %v, want ok=%v", err, tc.ok)
			}
			if err != nil && strings.Contains(err.Error(), tc.value) {
				t.Fatalf("error echoes the value: %v", err)
			}
			if err == nil && (c.PublicURL != nil) != (tc.value != "") {
				t.Fatalf("PublicURL = %v for %q", c.PublicURL, tc.value)
			}
		})
	}
}
