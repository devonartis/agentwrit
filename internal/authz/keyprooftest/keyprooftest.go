// SPDX-License-Identifier: LicenseRef-PolyForm-Internal-Use-1.0.0

// Package keyprooftest builds key proofs (RFC 9449 DPoP proofs, Ed25519) the
// way an agent does, for tests of the P0-2 key-proof check: authz unit tests
// and handler route tests. Test support only: imported by _test.go files,
// never by broker code, so it is not in the broker binary.
//
// Header and Payload return plain maps so a test can change or remove one
// field and Sign the result, to make each kind of bad proof.
package keyprooftest

import (
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"time"
)

// Ath returns the proof's ath value for a token: base64url (no padding)
// SHA-256 of the token string, as RFC 9449 section 4.2 defines it.
func Ath(token string) string {
	h := sha256.Sum256([]byte(token))
	return base64.RawURLEncoding.EncodeToString(h[:])
}

// Header returns a valid proof header for pub: typ dpop+jwt, alg EdDSA and
// the public key as an OKP JWK.
func Header(pub ed25519.PublicKey) map[string]any {
	return map[string]any{
		"typ": "dpop+jwt",
		"alg": "EdDSA",
		"jwk": map[string]any{
			"kty": "OKP",
			"crv": "Ed25519",
			"x":   base64.RawURLEncoding.EncodeToString(pub),
		},
	}
}

// Payload returns a valid proof payload for one call: a fresh random jti
// (32 hex characters), the method, the full URL, iat in Unix seconds and the
// token's ath.
func Payload(method, htu, token string, iat time.Time) map[string]any {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		panic("keyprooftest: crypto/rand failed: " + err.Error())
	}
	return map[string]any{
		"jti": hex.EncodeToString(b),
		"htm": method,
		"htu": htu,
		"iat": iat.Unix(),
		"ath": Ath(token),
	}
}

// Sign encodes header and payload as JSON, base64url (no padding), and
// signs "header.payload" with priv, giving a compact JWS. It panics if a
// map cannot be encoded as JSON, which only a broken test can cause.
func Sign(priv ed25519.PrivateKey, header, payload map[string]any) string {
	h, err := json.Marshal(header)
	if err != nil {
		panic("keyprooftest: header is not JSON: " + err.Error())
	}
	p, err := json.Marshal(payload)
	if err != nil {
		panic("keyprooftest: payload is not JSON: " + err.Error())
	}
	input := base64.RawURLEncoding.EncodeToString(h) + "." + base64.RawURLEncoding.EncodeToString(p)
	sig := ed25519.Sign(priv, []byte(input))
	return input + "." + base64.RawURLEncoding.EncodeToString(sig)
}

// New returns a valid proof made with priv for one call of method on htu
// with token, issued at iat.
func New(priv ed25519.PrivateKey, method, htu, token string, iat time.Time) string {
	pub, ok := priv.Public().(ed25519.PublicKey)
	if !ok {
		panic("keyprooftest: not an Ed25519 key")
	}
	return Sign(priv, Header(pub), Payload(method, htu, token, iat))
}
