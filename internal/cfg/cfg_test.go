// SPDX-License-Identifier: LicenseRef-PolyForm-Internal-Use-1.0.0

package cfg

import (
	"os"
	"strconv"
	"strings"
	"testing"
)

func TestLoad_DBPathDefault(t *testing.T) {
	t.Setenv("AA_ADMIN_SECRET", "test-cfg-secret")
	os.Unsetenv("AA_DB_PATH")
	c, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if c.DBPath != "./data.db" {
		t.Fatalf("expected default ./data.db, got %q", c.DBPath)
	}
}

func TestLoad_DBPathCustom(t *testing.T) {
	t.Setenv("AA_ADMIN_SECRET", "test-cfg-secret")
	os.Setenv("AA_DB_PATH", "/tmp/test.db")
	defer os.Unsetenv("AA_DB_PATH")
	c, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if c.DBPath != "/tmp/test.db" {
		t.Fatalf("expected /tmp/test.db, got %q", c.DBPath)
	}
}

func TestLoad_TLSModeDefault(t *testing.T) {
	t.Setenv("AA_ADMIN_SECRET", "test-cfg-secret")
	os.Unsetenv("AA_TLS_MODE")
	c, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if c.TLSMode != "none" {
		t.Fatalf("expected default TLSMode 'none', got %q", c.TLSMode)
	}
}

func TestLoad_TLSModeSet(t *testing.T) {
	t.Setenv("AA_ADMIN_SECRET", "test-cfg-secret")
	os.Setenv("AA_TLS_MODE", "mtls")
	defer os.Unsetenv("AA_TLS_MODE")
	c, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if c.TLSMode != "mtls" {
		t.Fatalf("expected TLSMode 'mtls', got %q", c.TLSMode)
	}
}

func TestLoad_AudienceDefault(t *testing.T) {
	t.Setenv("AA_ADMIN_SECRET", "test-cfg-secret")
	os.Unsetenv("AA_AUDIENCE")
	c, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	// Unset audience = empty = skip validation. No brand-coupled default.
	if c.Audience != "" {
		t.Fatalf("expected empty audience when unset (skip validation), got %q", c.Audience)
	}
}

func TestLoad_AudienceCustom(t *testing.T) {
	t.Setenv("AA_ADMIN_SECRET", "test-cfg-secret")
	os.Setenv("AA_AUDIENCE", "my-broker")
	defer os.Unsetenv("AA_AUDIENCE")
	c, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if c.Audience != "my-broker" {
		t.Fatalf("expected audience 'my-broker', got %q", c.Audience)
	}
}

func TestLoad_AudienceEmpty(t *testing.T) {
	t.Setenv("AA_ADMIN_SECRET", "test-cfg-secret")
	os.Setenv("AA_AUDIENCE", "")
	defer os.Unsetenv("AA_AUDIENCE")
	c, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if c.Audience != "" {
		t.Fatalf("expected empty audience, got %q", c.Audience)
	}
}

func TestLoad_AdminTokenTTLDefault(t *testing.T) {
	t.Setenv("AA_ADMIN_SECRET", "test-cfg-secret")
	os.Unsetenv("AA_ADMIN_TOKEN_TTL")
	c, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if c.AdminTokenTTL != 300 {
		t.Fatalf("expected default AdminTokenTTL 300 (5 min), got %d", c.AdminTokenTTL)
	}
}

func TestLoad_AdminTokenTTLCustom(t *testing.T) {
	t.Setenv("AA_ADMIN_SECRET", "test-cfg-secret")
	os.Setenv("AA_ADMIN_TOKEN_TTL", "600")
	defer os.Unsetenv("AA_ADMIN_TOKEN_TTL")
	c, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if c.AdminTokenTTL != 600 {
		t.Fatalf("expected AdminTokenTTL 600, got %d", c.AdminTokenTTL)
	}
}

func TestLoad_AppTokenTTLDefault(t *testing.T) {
	t.Setenv("AA_ADMIN_SECRET", "test-cfg-secret")
	os.Unsetenv("AA_APP_TOKEN_TTL")
	c, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if c.AppTokenTTL != 1800 {
		t.Fatalf("expected default AppTokenTTL 1800, got %d", c.AppTokenTTL)
	}
}

func TestLoad_AppTokenTTLCustom(t *testing.T) {
	t.Setenv("AA_ADMIN_SECRET", "test-cfg-secret")
	os.Setenv("AA_APP_TOKEN_TTL", "3600")
	defer os.Unsetenv("AA_APP_TOKEN_TTL")
	c, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if c.AppTokenTTL != 3600 {
		t.Fatalf("expected AppTokenTTL 3600, got %d", c.AppTokenTTL)
	}
}

func TestLoad_SigningKeyPathDefault(t *testing.T) {
	t.Setenv("AA_ADMIN_SECRET", "test-cfg-secret")
	os.Unsetenv("AA_SIGNING_KEY_PATH")
	c, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if c.SigningKeyPath != "./signing.key" {
		t.Fatalf("expected default ./signing.key, got %q", c.SigningKeyPath)
	}
}

func TestLoad_SigningKeyPathCustom(t *testing.T) {
	t.Setenv("AA_ADMIN_SECRET", "test-cfg-secret")
	os.Setenv("AA_SIGNING_KEY_PATH", "/data/signing.key")
	defer os.Unsetenv("AA_SIGNING_KEY_PATH")
	c, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if c.SigningKeyPath != "/data/signing.key" {
		t.Fatalf("expected /data/signing.key, got %q", c.SigningKeyPath)
	}
}

func TestLoad_MaxTTL_Default(t *testing.T) {
	t.Setenv("AA_ADMIN_SECRET", "test-secret-for-cfg-maxttl")
	c, err := Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if c.MaxTTL != 86400 {
		t.Errorf("MaxTTL = %d, want 86400", c.MaxTTL)
	}
}

func TestLoad_MaxTTL_Custom(t *testing.T) {
	t.Setenv("AA_ADMIN_SECRET", "test-secret-for-cfg-maxttl-custom")
	t.Setenv("AA_MAX_TTL", "3600")
	c, err := Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if c.MaxTTL != 3600 {
		t.Errorf("MaxTTL = %d, want 3600", c.MaxTTL)
	}
}

func TestLoad_TLSFields(t *testing.T) {
	t.Setenv("AA_ADMIN_SECRET", "test-cfg-secret")
	os.Setenv("AA_TLS_CERT", "/etc/certs/cert.pem")
	os.Setenv("AA_TLS_KEY", "/etc/certs/key.pem")
	os.Setenv("AA_TLS_CLIENT_CA", "/etc/certs/ca.pem")
	defer os.Unsetenv("AA_TLS_CERT")
	defer os.Unsetenv("AA_TLS_KEY")
	defer os.Unsetenv("AA_TLS_CLIENT_CA")
	c, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if c.TLSCert != "/etc/certs/cert.pem" {
		t.Fatalf("expected TLSCert '/etc/certs/cert.pem', got %q", c.TLSCert)
	}
	if c.TLSKey != "/etc/certs/key.pem" {
		t.Fatalf("expected TLSKey '/etc/certs/key.pem', got %q", c.TLSKey)
	}
	if c.TLSClientCA != "/etc/certs/ca.pem" {
		t.Fatalf("expected TLSClientCA '/etc/certs/ca.pem', got %q", c.TLSClientCA)
	}
}

// TestLoad_MaxSessionTTL pins P0-3: the session limit is read strictly. A
// value that is not a whole number of seconds above 0 stops the broker
// instead of silently falling back, because a typing mistake must never
// remove the limit. Unset or empty means the 3600 s default (empty because
// docker-compose passes the variable through empty when it is not set).
func TestLoad_MaxSessionTTL(t *testing.T) {
	const unset = "<unset>"
	cases := []struct {
		name    string
		value   string
		want    int
		wantErr bool
	}{
		{"unset gives the default", unset, 3600, false},
		{"empty gives the default", "", 3600, false},
		{"120", "120", 120, false},
		{"1", "1", 1, false},
		{"zero", "0", 0, true},
		{"negative", "-1", 0, true},
		{"letters", "abc", 0, true},
		{"duration form", "1h", 0, true},
		{"leading space", " 120", 0, true},
		{"plus sign", "+120", 0, true},
		{"overflow", "99999999999999999999", 0, true},
		{"30 days, the largest accepted", "2592000", 2592000, false},
		{"one second over 30 days", "2592001", 0, true},
		// Fits in an int but would wrap now+limit negative in TknSvc.Issue.
		{"largest int64", "9223372036854775807", 0, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("AA_ADMIN_SECRET", "test-cfg-secret")
			t.Setenv("AA_MAX_SESSION_TTL", tc.value)
			if tc.value == unset {
				os.Unsetenv("AA_MAX_SESSION_TTL")
			}
			c, err := Load()
			if tc.wantErr {
				if err == nil {
					t.Fatalf("Load accepted AA_MAX_SESSION_TTL=%q (got %d), want an error", tc.value, c.MaxSessionTTL)
				}
				msg := err.Error()
				for _, want := range []string{"AA_MAX_SESSION_TTL", "whole number of seconds greater than 0", strconv.Quote(tc.value)} {
					if !strings.Contains(msg, want) {
						t.Errorf("error %q does not contain %q", msg, want)
					}
				}
				return
			}
			if err != nil {
				t.Fatalf("Load: %v", err)
			}
			if c.MaxSessionTTL != tc.want {
				t.Errorf("MaxSessionTTL = %d, want %d", c.MaxSessionTTL, tc.want)
			}
		})
	}
}
