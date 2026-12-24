// SPDX-License-Identifier: LicenseRef-PolyForm-Internal-Use-1.0.0

package authz

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/devonartis/agentwrit/internal/audit"
	"github.com/devonartis/agentwrit/internal/authz/keyprooftest"
	"github.com/devonartis/agentwrit/internal/store"
	"github.com/devonartis/agentwrit/internal/token"
)

// P0-2: renew, release and delegate of an agent token need a proof (DPoP
// header, RFC 9449, Ed25519) signed with the key named in the token's
// cnf.jkt. These tests run KeyProofChecker.Check alone, with a fixed clock,
// a fake proof-id store and a fake audit recorder.

var kpNow = time.Unix(1_800_000_000, 0)

const (
	kpToken    = "eyJhbGciOiJFZERTQSJ9.eyJzdWIiOiJhZ2VudCJ9.c2lnbmF0dXJl"
	kpSub      = "spiffe://test.local/agent/orch-1/task-1/inst"
	kpRenew    = "/v1/token/renew"
	kpRenewURL = "http://broker.example:8080/v1/token/renew"
)

type fakeProofIDs struct {
	used  map[string]bool
	calls []string
	until []time.Time
}

func (f *fakeProofIDs) UseProofID(id string, _, until time.Time) error {
	f.calls = append(f.calls, id)
	f.until = append(f.until, until)
	if f.used[id] {
		return errors.New("used")
	}
	f.used[id] = true
	return nil
}

type recorded struct {
	eventType, agentID, detail string
	ev                         audit.AuditEvent
}

type fakeAudit struct{ events []recorded }

func (f *fakeAudit) Record(eventType, agentID, _, _, detail string, opts ...audit.RecordOption) {
	var e audit.AuditEvent
	for _, o := range opts {
		o(&e)
	}
	f.events = append(f.events, recorded{eventType, agentID, detail, e})
}

type kpKeys struct {
	pub       ed25519.PublicKey
	priv      ed25519.PrivateKey
	otherPriv ed25519.PrivateKey
	jkt       string
	b64x      string
}

func kpPayloadJTI(t *testing.T, proof string) string {
	t.Helper()
	parts := strings.Split(proof, ".")
	raw, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		t.Fatalf("decode payload: %v", err)
	}
	var p struct {
		Jti string `json:"jti"`
	}
	if err := json.Unmarshal(raw, &p); err != nil {
		t.Fatalf("payload json: %v", err)
	}
	return p.Jti
}

func b64(s string) string { return base64.RawURLEncoding.EncodeToString([]byte(s)) }

func TestKeyProofCheck(t *testing.T) {
	pub, priv, _ := ed25519.GenerateKey(rand.Reader)
	_, otherPriv, _ := ed25519.GenerateKey(rand.Reader)
	k := kpKeys{pub: pub, priv: priv, otherPriv: otherPriv, jkt: token.Thumbprint(pub),
		b64x: base64.RawURLEncoding.EncodeToString(pub)}

	// valid returns a correct proof for a renew call, then lets mod change
	// the header or payload before signing with priv.
	valid := func(mod func(h, p map[string]any)) []string {
		h := keyprooftest.Header(k.pub)
		p := keyprooftest.Payload(http.MethodPost, kpRenewURL, kpToken, kpNow)
		if mod != nil {
			mod(h, p)
		}
		return []string{keyprooftest.Sign(k.priv, h, p)}
	}
	sig64 := base64.RawURLEncoding.EncodeToString(make([]byte, 64))

	cases := []struct {
		name    string
		method  string // default POST
		path    string // default /v1/token/renew
		noCnf   bool
		jkt     *string
		proof   []string
		wantErr error
		word    string
	}{
		{name: "valid", proof: valid(nil)},
		{name: "token without cnf", noCnf: true, proof: valid(nil), wantErr: ErrNoKeyBinding},

		{name: "no header", proof: nil, wantErr: ErrProofMissing, word: "missing"},
		{name: "empty header", proof: []string{""}, wantErr: ErrProofMissing, word: "missing"},
		{name: "two headers", proof: append(valid(nil), valid(nil)...), wantErr: ErrProofMalformed, word: "malformed"},
		{name: "8193 bytes", proof: valid(func(_, p map[string]any) { p["pad"] = strings.Repeat("x", 8193) }), wantErr: ErrProofMalformed, word: "malformed"},
		{name: "two parts", proof: []string{b64(`{}`) + "." + b64(`{}`)}, wantErr: ErrProofMalformed, word: "malformed"},
		{name: "bad base64", proof: []string{"!!!." + b64(`{}`) + "." + sig64}, wantErr: ErrProofMalformed, word: "malformed"},
		{name: "padded base64", proof: []string{b64(`{"a":1}`) + "=." + b64(`{}`) + "." + sig64}, wantErr: ErrProofMalformed, word: "malformed"},
		{name: "non-JSON header", proof: []string{b64("not json") + "." + b64(`{}`) + "." + sig64}, wantErr: ErrProofMalformed, word: "malformed"},
		{name: "signature not 64 bytes", proof: []string{strings.Join(strings.Split(valid(nil)[0], ".")[:2], ".") + "." + b64("short")}, wantErr: ErrProofMalformed, word: "malformed"},
		{name: "typ JWT", proof: valid(func(h, _ map[string]any) { h["typ"] = "JWT" }), wantErr: ErrProofMalformed, word: "malformed"},
		{name: "alg none", proof: valid(func(h, _ map[string]any) { h["alg"] = "none" }), wantErr: ErrProofMalformed, word: "malformed"},
		{name: "alg ES256", proof: valid(func(h, _ map[string]any) { h["alg"] = "ES256" }), wantErr: ErrProofMalformed, word: "malformed"},
		{name: "jwk missing", proof: valid(func(h, _ map[string]any) { delete(h, "jwk") }), wantErr: ErrProofMalformed, word: "malformed"},
		{name: "jwk RSA", proof: valid(func(h, _ map[string]any) { h["jwk"] = map[string]any{"kty": "RSA", "n": "AQAB", "e": "AQAB"} }), wantErr: ErrProofMalformed, word: "malformed"},
		{name: "jwk X25519", proof: valid(func(h, _ map[string]any) { h["jwk"] = map[string]any{"kty": "OKP", "crv": "X25519", "x": k.b64x} }), wantErr: ErrProofMalformed, word: "malformed"},
		{name: "jwk x 31 bytes", proof: valid(func(h, _ map[string]any) {
			h["jwk"] = map[string]any{"kty": "OKP", "crv": "Ed25519", "x": base64.RawURLEncoding.EncodeToString(k.pub[:31])}
		}), wantErr: ErrProofMalformed, word: "malformed"},
		{name: "jwk with d", proof: valid(func(h, _ map[string]any) {
			h["jwk"] = map[string]any{"kty": "OKP", "crv": "Ed25519", "x": k.b64x, "d": "secret-part"}
		}), wantErr: ErrProofMalformed, word: "malformed"},

		{name: "proof made with another key", proof: []string{keyprooftest.New(k.otherPriv, http.MethodPost, kpRenewURL, kpToken, kpNow)}, wantErr: ErrProofWrongKey, word: "wrong_key"},
		{name: "token with empty jkt", jkt: new(string), proof: valid(nil), wantErr: ErrProofWrongKey, word: "wrong_key"},
		{name: "bad signature", proof: []string{keyprooftest.Sign(k.otherPriv, keyprooftest.Header(k.pub), keyprooftest.Payload(http.MethodPost, kpRenewURL, kpToken, kpNow))}, wantErr: ErrProofBadSignature, word: "bad_signature"},

		{name: "iat missing", proof: valid(func(_, p map[string]any) { delete(p, "iat") }), wantErr: ErrProofMalformed, word: "malformed"},
		{name: "htu missing", proof: valid(func(_, p map[string]any) { delete(p, "htu") }), wantErr: ErrProofMalformed, word: "malformed"},
		{name: "ath missing", proof: valid(func(_, p map[string]any) { delete(p, "ath") }), wantErr: ErrProofMalformed, word: "malformed"},
		{name: "htm missing", proof: valid(func(_, p map[string]any) { delete(p, "htm") }), wantErr: ErrProofMalformed, word: "malformed"},
		{name: "iat as a string", proof: valid(func(_, p map[string]any) { p["iat"] = "1800000000" }), wantErr: ErrProofMalformed, word: "malformed"},
		{name: "iat not whole", proof: valid(func(_, p map[string]any) { p["iat"] = 1800000000.5 }), wantErr: ErrProofMalformed, word: "malformed"},
		{name: "jti 15 chars", proof: valid(func(_, p map[string]any) { p["jti"] = strings.Repeat("a", 15) }), wantErr: ErrProofMalformed, word: "malformed"},
		{name: "jti 129 chars", proof: valid(func(_, p map[string]any) { p["jti"] = strings.Repeat("a", 129) }), wantErr: ErrProofMalformed, word: "malformed"},
		{name: "jti 16 chars ok", proof: valid(func(_, p map[string]any) { p["jti"] = strings.Repeat("b", 16) })},
		{name: "jti 128 chars ok", proof: valid(func(_, p map[string]any) { p["jti"] = strings.Repeat("c", 128) })},
		{name: "relative htu", proof: valid(func(_, p map[string]any) { p["htu"] = kpRenew }), wantErr: ErrProofMalformed, word: "malformed"},
		{name: "ftp htu", proof: valid(func(_, p map[string]any) { p["htu"] = "ftp://broker.example" + kpRenew }), wantErr: ErrProofMalformed, word: "malformed"},

		{name: "htm GET", proof: valid(func(_, p map[string]any) { p["htm"] = http.MethodGet }), wantErr: ErrProofWrongRoute, word: "wrong_route"},
		{name: "other path", proof: valid(func(_, p map[string]any) { p["htu"] = "http://broker.example:8080/v1/token/release" }), wantErr: ErrProofWrongRoute, word: "wrong_route"},
		{name: "trailing slash", proof: valid(func(_, p map[string]any) { p["htu"] = kpRenewURL + "/" }), wantErr: ErrProofWrongRoute, word: "wrong_route"},
		{name: "other host", proof: valid(func(_, p map[string]any) { p["htu"] = "https://other.example:9443" + kpRenew }), wantErr: ErrProofWrongRoute, word: "wrong_route"},
		{name: "query and fragment ignored", proof: valid(func(_, p map[string]any) { p["htu"] = kpRenewURL + "?x=1#frag" })},

		{name: "iat 30 s old ok", proof: valid(func(_, p map[string]any) { p["iat"] = kpNow.Add(-30 * time.Second).Unix() })},
		{name: "iat 5 s ahead ok", proof: valid(func(_, p map[string]any) { p["iat"] = kpNow.Add(5 * time.Second).Unix() })},
		{name: "iat 31 s old", proof: valid(func(_, p map[string]any) { p["iat"] = kpNow.Add(-31 * time.Second).Unix() }), wantErr: ErrProofStale, word: "stale"},
		{name: "iat 6 s ahead", proof: valid(func(_, p map[string]any) { p["iat"] = kpNow.Add(6 * time.Second).Unix() }), wantErr: ErrProofStale, word: "stale"},

		{name: "ath of another token", proof: valid(func(_, p map[string]any) { p["ath"] = keyprooftest.Ath("another.token.value") }), wantErr: ErrProofWrongToken, word: "wrong_token"},

		{name: "registration-style signature", proof: []string{base64.StdEncoding.EncodeToString(ed25519.Sign(k.priv, []byte("0123456789abcdef")))}, wantErr: ErrProofMalformed, word: "malformed"},

		{name: "release path ok", path: "/v1/token/release", proof: []string{keyprooftest.New(k.priv, http.MethodPost, "http://broker.example:8080/v1/token/release", kpToken, kpNow)}},
		{name: "delegate path ok", path: "/v1/delegate", proof: []string{keyprooftest.New(k.priv, http.MethodPost, "http://broker.example:8080/v1/delegate", kpToken, kpNow)}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			method, path := http.MethodPost, kpRenew
			if tc.method != "" {
				method = tc.method
			}
			if tc.path != "" {
				path = tc.path
			}
			claims := &token.TknClaims{Sub: kpSub, Jti: "token-jti-0001", Cnf: &token.Cnf{Jkt: k.jkt}}
			if tc.noCnf {
				claims.Cnf = nil
			}
			if tc.jkt != nil {
				claims.Cnf = &token.Cnf{Jkt: *tc.jkt}
			}
			seen := &fakeProofIDs{used: map[string]bool{}}
			al := &fakeAudit{}
			c := NewKeyProofChecker(seen, al, func() time.Time { return kpNow }, mustURL(t, "http://broker.example:8080"))

			r := httptest.NewRequest(method, path, nil)
			for _, p := range tc.proof {
				r.Header.Add(ProofHeader, p)
			}
			err := c.Check(r, claims, kpToken)

			if !errors.Is(err, tc.wantErr) || (tc.wantErr == nil && err != nil) {
				t.Fatalf("Check = %v, want %v", err, tc.wantErr)
			}

			switch {
			case tc.wantErr == nil:
				if len(al.events) != 0 {
					t.Errorf("accepted proof wrote audit entries: %+v", al.events)
				}
				if len(seen.calls) != 1 {
					t.Fatalf("store calls = %d, want 1", len(seen.calls))
				}
				if want := k.jkt + "." + kpPayloadJTI(t, tc.proof[0]); seen.calls[0] != want {
					t.Errorf("proof id = %q, want %q", seen.calls[0], want)
				}
				raw, _ := base64.RawURLEncoding.DecodeString(strings.Split(tc.proof[0], ".")[1])
				var p struct {
					Iat int64 `json:"iat"`
				}
				if err := json.Unmarshal(raw, &p); err != nil {
					t.Fatalf("payload json: %v", err)
				}
				if want := time.Unix(p.Iat, 0).Add(ProofMaxAge); !seen.until[0].Equal(want) {
					t.Errorf("kept until %v, want iat + 30 s = %v", seen.until[0], want)
				}
			case errors.Is(tc.wantErr, ErrNoKeyBinding):
				if len(al.events) != 0 || len(seen.calls) != 0 {
					t.Errorf("unbound token: audit %d, store %d; want none", len(al.events), len(seen.calls))
				}
			default:
				if len(seen.calls) != 0 {
					t.Errorf("refused proof reached the store (%d calls)", len(seen.calls))
				}
				checkRefusalAudit(t, al, path, tc.word, k.jkt, tc.proof)
			}
		})
	}
}

// checkRefusalAudit: exactly one key_proof_failed entry with the reason word,
// and nothing secret or identifying of the proof in it (1e).
func checkRefusalAudit(t *testing.T, al *fakeAudit, path, word, jkt string, proofs []string) {
	t.Helper()
	if len(al.events) != 1 {
		t.Fatalf("audit entries = %d, want 1: %+v", len(al.events), al.events)
	}
	e := al.events[0]
	if e.eventType != audit.EventKeyProofFailed || e.agentID != kpSub || e.ev.Outcome != "denied" || e.ev.Resource != path {
		t.Errorf("entry %+v, want key_proof_failed / %s / denied / %s", e, kpSub, path)
	}
	if want := "key proof refused | route=" + path + " | reason=" + word + " | jti=token-jti-0001"; e.detail != want {
		t.Errorf("detail %q, want %q", e.detail, want)
	}
	forbidden := []string{kpToken, jkt}
	for _, p := range proofs {
		if len(p) >= 16 {
			forbidden = append(forbidden, p)
			for _, part := range strings.Split(p, ".") {
				if len(part) >= 16 {
					forbidden = append(forbidden, part)
				}
			}
		}
	}
	for _, f := range forbidden {
		if strings.Contains(e.detail, f) {
			t.Errorf("audit detail holds proof, token or jkt text %q", f)
		}
	}
}

func TestKeyProofCheck_ReplayRefused(t *testing.T) {
	_, priv, _ := ed25519.GenerateKey(rand.Reader)
	pub := priv.Public().(ed25519.PublicKey)
	claims := &token.TknClaims{Sub: kpSub, Jti: "token-jti-0001", Cnf: &token.Cnf{Jkt: token.Thumbprint(pub)}}
	seen := &fakeProofIDs{used: map[string]bool{}}
	al := &fakeAudit{}
	c := NewKeyProofChecker(seen, al, func() time.Time { return kpNow }, mustURL(t, "http://broker.example:8080"))
	proof := keyprooftest.New(priv, http.MethodPost, kpRenewURL, kpToken, kpNow)

	for i, want := range []error{nil, ErrProofReplayed} {
		r := httptest.NewRequest(http.MethodPost, kpRenew, nil)
		r.Header.Set(ProofHeader, proof)
		if err := c.Check(r, claims, kpToken); !errors.Is(err, want) || (want == nil && err != nil) {
			t.Fatalf("use %d: Check = %v, want %v", i+1, err, want)
		}
	}
	checkRefusalAudit(t, al, kpRenew, "replayed", claims.Cnf.Jkt, []string{proof})
}

// The checker and the real proof-id store must read the same clock: with a
// fixed clock far from today, a used proof id must still count as used
// (review N2). With two clocks, the store saw the entry as already expired.
func TestKeyProofCheck_ReplayRefusedRealStoreFixedClock(t *testing.T) {
	past := time.Unix(1_000_000_000, 0)
	_, priv, _ := ed25519.GenerateKey(rand.Reader)
	pub := priv.Public().(ed25519.PublicKey)
	claims := &token.TknClaims{Sub: kpSub, Jti: "token-jti-0002", Cnf: &token.Cnf{Jkt: token.Thumbprint(pub)}}
	c := NewKeyProofChecker(store.NewSqlStore(), nil, func() time.Time { return past }, mustURL(t, "http://broker.example:8080"))
	proof := keyprooftest.New(priv, http.MethodPost, kpRenewURL, kpToken, past)

	for i, want := range []error{nil, ErrProofReplayed} {
		r := httptest.NewRequest(http.MethodPost, kpRenew, nil)
		r.Header.Set(ProofHeader, proof)
		if err := c.Check(r, claims, kpToken); !errors.Is(err, want) || (want == nil && err != nil) {
			t.Fatalf("use %d: Check = %v, want %v", i+1, err, want)
		}
	}
}

// Security review M1: a proof whose jwk is a small-order key, with a fixed
// signature that verifies without any private key, is refused even when the
// token names exactly that key.
func TestKeyProofCheck_RefusesUnusableKey(t *testing.T) {
	identityKey := ed25519.PublicKey(append([]byte{1}, make([]byte, 31)...))
	zeroKey := ed25519.PublicKey(make([]byte, 32))
	fixedSig := append(append([]byte{}, identityKey...), make([]byte, 32)...)
	enc := func(m map[string]any) string {
		b, _ := json.Marshal(m)
		return base64.RawURLEncoding.EncodeToString(b)
	}
	for _, tc := range []struct {
		name string
		key  ed25519.PublicKey
	}{{"identity key", identityKey}, {"all-zero key", zeroKey}} {
		t.Run(tc.name, func(t *testing.T) {
			var proof string
			for i := 0; i < 256 && proof == ""; i++ {
				input := enc(keyprooftest.Header(tc.key)) + "." + enc(keyprooftest.Payload(http.MethodPost, kpRenewURL, kpToken, kpNow))
				if ed25519.Verify(tc.key, []byte(input), fixedSig) {
					proof = input + "." + base64.RawURLEncoding.EncodeToString(fixedSig)
				}
			}
			if proof == "" {
				t.Fatal("no payload verified the fixed signature; test setup broken")
			}
			claims := &token.TknClaims{Sub: kpSub, Cnf: &token.Cnf{Jkt: token.Thumbprint(tc.key)}}
			c := NewKeyProofChecker(&fakeProofIDs{used: map[string]bool{}}, nil, func() time.Time { return kpNow }, mustURL(t, "http://broker.example:8080"))
			r := httptest.NewRequest(http.MethodPost, kpRenew, nil)
			r.Header.Set(ProofHeader, proof)
			if err := c.Check(r, claims, kpToken); !errors.Is(err, ErrProofMalformed) {
				t.Fatalf("Check = %v, want ErrProofMalformed", err)
			}
		})
	}
}

func TestKeyProofCheck_NilAuditLog(t *testing.T) {
	c := NewKeyProofChecker(&fakeProofIDs{used: map[string]bool{}}, nil, func() time.Time { return kpNow }, mustURL(t, "http://broker.example:8080"))
	r := httptest.NewRequest(http.MethodPost, kpRenew, nil)
	err := c.Check(r, &token.TknClaims{Sub: kpSub, Cnf: &token.Cnf{Jkt: "x"}}, kpToken)
	if !errors.Is(err, ErrProofMissing) {
		t.Errorf("Check = %v, want ErrProofMissing", err)
	}
}
