// SPDX-License-Identifier: LicenseRef-PolyForm-Internal-Use-1.0.0

package authz

import (
	"crypto/ed25519"
	"crypto/rand"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"

	"github.com/devonartis/agentwrit/internal/authz/keyprooftest"
	"github.com/devonartis/agentwrit/internal/token"
)

// P2-1: the whole address in a proof is compared, not only the path, so a
// proof an agent made for another host cannot be used here.

func mustURL(t *testing.T, s string) *url.URL {
	t.Helper()
	u, err := url.Parse(s)
	if err != nil {
		t.Fatalf("parse %q: %v", s, err)
	}
	return u
}

func addressFixture(t *testing.T) (ed25519.PrivateKey, *token.TknClaims) {
	t.Helper()
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatalf("key: %v", err)
	}
	return priv, &token.TknClaims{Sub: kpSub, Cnf: &token.Cnf{Jkt: token.Thumbprint(pub)}}
}

func TestKeyProofBrokerAddress(t *testing.T) {
	priv, claims := addressFixture(t)
	cases := []struct {
		name   string
		public string // "" = AA_PUBLIC_URL unset
		htu    string
		ok     bool
	}{
		{"unset: localhost", "", "http://localhost:8080/v1/token/release", true},
		{"unset: 127.0.0.1", "", "http://127.0.0.1:8080/v1/token/release", true},
		{"unset: another local port", "", "http://localhost:9999/v1/token/release", false},
		{"unset: other scheme", "", "https://localhost:8080/v1/token/release", false},
		{"unset: ::1", "", "http://[::1]:8080/v1/token/release", true},
		{"unset: another host", "", "https://bad.example/v1/token/release", false},
		{"unset: localhost look-alike", "", "http://localhost.bad.example/v1/token/release", false},
		{"set: same", "https://broker.example", "https://broker.example/v1/token/release", true},
		{"set: default port and case", "https://broker.example", "HTTPS://Broker.Example:443/v1/token/release", true},
		{"set: other host", "https://broker.example", "https://bad.example/v1/token/release", false},
		{"set: other scheme", "https://broker.example", "http://broker.example/v1/token/release", false},
		{"set: other port", "https://broker.example", "https://broker.example:8443/v1/token/release", false},
		{"set: localhost no longer accepted", "https://broker.example", "http://localhost/v1/token/release", false},
		{"set: path prefix", "https://example.com/broker/", "https://example.com/broker/v1/token/release", true},
		{"set: path prefix missing", "https://example.com/broker", "https://example.com/v1/token/release", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			public := LocalAddress("http", "8080")
			if tc.public != "" {
				public = mustURL(t, tc.public)
			}
			c := NewKeyProofChecker(&fakeProofIDs{used: map[string]bool{}}, nil, func() time.Time { return kpNow }, public)
			r := httptest.NewRequest(http.MethodPost, "/v1/token/release", nil)
			r.Header.Set(ProofHeader, keyprooftest.New(priv, http.MethodPost, tc.htu, kpToken, kpNow))
			err := c.Check(r, claims, kpToken)
			if tc.ok && err != nil {
				t.Fatalf("Check = %v, want nil", err)
			}
			if !tc.ok && !errors.Is(err, ErrProofWrongRoute) {
				t.Fatalf("Check = %v, want ErrProofWrongRoute", err)
			}
		})
	}
}

func TestKeyProofCheckRemote(t *testing.T) {
	priv, claims := addressFixture(t)
	const svc = "https://api.example/orders"
	proof := func() string { return keyprooftest.New(priv, http.MethodPost, svc, kpToken, kpNow) }
	cases := []struct {
		name, proof, method, url string
		want                     error
	}{
		{"good", proof(), "POST", svc, nil},
		{"query ignored", proof(), "POST", svc + "?page=2", nil},
		{"no proof", "", "POST", svc, ErrProofMissing},
		{"no method", proof(), "", svc, ErrProofWrongRoute},
		{"no url", proof(), "POST", "", ErrProofWrongRoute},
		{"other method", proof(), "GET", svc, ErrProofWrongRoute},
		{"other service", proof(), "POST", "https://other.example/orders", ErrProofWrongRoute},
		{"other path", proof(), "POST", "https://api.example/refunds", ErrProofWrongRoute},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			al := &fakeAudit{}
			c := NewKeyProofChecker(&fakeProofIDs{used: map[string]bool{}}, al, func() time.Time { return kpNow }, nil)
			err := c.CheckRemote(claims, kpToken, tc.proof, tc.method, tc.url)
			if !errors.Is(err, tc.want) || (tc.want == nil && err != nil) {
				t.Fatalf("CheckRemote = %v, want %v", err, tc.want)
			}
			if tc.want != nil && (len(al.events) != 1 || al.events[0].ev.Resource != "/v1/token/validate") {
				t.Fatalf("want one audit entry for validate, got %+v", al.events)
			}
		})
	}
}

func TestKeyProofCheckRemoteOnce(t *testing.T) {
	priv, claims := addressFixture(t)
	c := NewKeyProofChecker(&fakeProofIDs{used: map[string]bool{}}, nil, func() time.Time { return kpNow }, nil)
	p := keyprooftest.New(priv, "GET", "https://api.example/a", kpToken, kpNow)
	if err := c.CheckRemote(claims, kpToken, p, "GET", "https://api.example/a"); err != nil {
		t.Fatalf("first use: %v", err)
	}
	if err := c.CheckRemote(claims, kpToken, p, "GET", "https://api.example/a"); !errors.Is(err, ErrProofReplayed) {
		t.Fatalf("second use = %v, want ErrProofReplayed", err)
	}
}
