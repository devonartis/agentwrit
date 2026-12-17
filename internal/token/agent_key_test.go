// SPDX-License-Identifier: LicenseRef-PolyForm-Internal-Use-1.0.0

package token

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/hex"
	"testing"
)

// Security review M1 (P0-2): small-order Ed25519 public keys have no real
// private key behind them; a fixed signature (R = identity, S = 0) verifies
// for many messages. Agent keys must refuse them.

func mustHex(t *testing.T, s string) []byte {
	t.Helper()
	b, err := hex.DecodeString(s)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestUsableAgentKey(t *testing.T) {
	normal, _, _ := ed25519.GenerateKey(rand.Reader)
	cases := []struct {
		name string
		key  []byte
		want bool
	}{
		{"normal key", normal, true},
		{"identity key (report vector)", mustHex(t, "0100000000000000000000000000000000000000000000000000000000000000"), false},
		{"all-zero key (report vector)", make([]byte, 32), false},
		{"order 2 (p-1)", mustHex(t, "ecffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff7f"), false},
		{"order 8 a", mustHex(t, "26e8958fc2b227b045c3f489f2ef98f0d5dfac05d3c63339b13802886d53fc05"), false},
		{"order 8 b", mustHex(t, "c7176a703d4dd84fba3c0b760d10670f2a2053fa2c39ccc64ec7fd7792ac037a"), false},
		{"non-canonical 0 (p)", mustHex(t, "edffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff7f"), false},
		{"non-canonical 1 (p+1)", mustHex(t, "eeffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff7f"), false},
		{"identity with sign bit", mustHex(t, "0100000000000000000000000000000000000000000000000000000000000080"), false},
		{"order 8 a with sign bit", mustHex(t, "26e8958fc2b227b045c3f489f2ef98f0d5dfac05d3c63339b13802886d53fc85"), false},
		{"31 bytes", make([]byte, 31), false},
		{"33 bytes", make([]byte, 33), false},
		{"nil", nil, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := UsableAgentKey(tc.key); got != tc.want {
				t.Errorf("UsableAgentKey = %v, want %v", got, tc.want)
			}
		})
	}
}

// Every refused 32-byte encoding really is weak: the fixed signature
// verifies for at least one of 256 random messages (order 8 at worst gives
// about 1 in 8). A normal key never does. This keeps the list honest.
func TestUsableAgentKey_ListIsWeak(t *testing.T) {
	fixedSig := append(append([]byte{1}, make([]byte, 31)...), make([]byte, 32)...)
	verifiesSome := func(pub []byte) bool {
		for i := 0; i < 256; i++ {
			m := make([]byte, 32)
			_, _ = rand.Read(m)
			if ed25519.Verify(pub, m, fixedSig) {
				return true
			}
		}
		return false
	}
	for _, enc := range smallOrderKeys {
		for _, top := range []byte{0x00, 0x80} {
			k := enc
			k[31] |= top
			if !verifiesSome(k[:]) {
				t.Errorf("listed key %x is not weak under ed25519.Verify", k)
			}
		}
	}
	normal, _, _ := ed25519.GenerateKey(rand.Reader)
	if verifiesSome(normal) {
		t.Error("normal key verified the fixed signature")
	}
}
