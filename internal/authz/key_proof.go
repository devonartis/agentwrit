// SPDX-License-Identifier: LicenseRef-PolyForm-Internal-Use-1.0.0

package authz

import (
	"bytes"
	"crypto/ed25519"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/devonartis/agentwrit/internal/audit"
	"github.com/devonartis/agentwrit/internal/obs"
	"github.com/devonartis/agentwrit/internal/token"
)

// Key proof (P0-2). An agent token names the agent's key in cnf.jkt. Before
// P0-2 the token alone was enough to renew, release or hand it on, so a copy
// of the token was as good as the agent. Now those three routes also need a
// fresh proof signed with that key, sent in the DPoP header beside the
// "Authorization: DPoP" token (RFC 9449 format, Ed25519 only). Outside
// services get the same check through POST /v1/token/validate (P2-1).
//
// Boundaries:
//   - RenewHdl, ReleaseHdl and DelegHdl call Check; ValHdl calls CheckRemote.
//     Both run after the token itself has been verified.
//   - The whole address in htu is compared (scheme, host, port, path; not the
//     query or fragment). An agent now sends proofs to outside services, and a
//     dishonest one must not be able to use such a proof on the broker.
//   - With no AA_PUBLIC_URL the broker's own routes accept a proof naming a
//     loopback host on the broker's scheme and listen port. Another service
//     on the same machine has another port, so its proofs are refused.
//     Remote agents, and a remapped or proxied port, need AA_PUBLIC_URL.
//   - Tokens without cnf (operator, app, and agent tokens issued before
//     P0-2) get ErrNoKeyBinding; the route decides what that means (D4).
const (
	// ProofHeader is the request header that carries the proof.
	ProofHeader = "DPoP"
	// ProofMaxAge is how old a proof's iat may be; also how long its id is
	// kept to refuse a second use.
	ProofMaxAge = 30 * time.Second
	// ProofMaxFuture allows for a client clock slightly ahead of the broker.
	ProofMaxFuture = 5 * time.Second

	// maxProofLen caps the header before any decoding (O2). A real proof
	// is about 450 bytes.
	maxProofLen = 8192
	minJTILen   = 16
	maxJTILen   = 128
)

// Errors returned by [KeyProofChecker.Check]. Every one except
// ErrNoKeyBinding is a refusal: the handler answers 401 invalid_key_proof
// with the same text for all of them, so a caller cannot tell which check
// failed; only the audit trail records the reason word.
var (
	ErrNoKeyBinding      = errors.New("token is not bound to a key")
	ErrProofMissing      = errors.New("key proof missing")
	ErrProofMalformed    = errors.New("key proof malformed")
	ErrProofWrongKey     = errors.New("key proof made with another key")
	ErrProofBadSignature = errors.New("key proof signature invalid")
	ErrProofWrongRoute   = errors.New("key proof made for another route")
	ErrProofStale        = errors.New("key proof too old or too far ahead")
	ErrProofWrongToken   = errors.New("key proof made for another token")
	ErrProofReplayed     = errors.New("key proof already used")
)

// proofReason is the word written to the audit trail and log for each
// refusal (1e). Never the token, proof, key, jkt or jti.
var proofReason = map[error]string{
	ErrProofMissing:      "missing",
	ErrProofMalformed:    "malformed",
	ErrProofWrongKey:     "wrong_key",
	ErrProofBadSignature: "bad_signature",
	ErrProofWrongRoute:   "wrong_route",
	ErrProofStale:        "stale",
	ErrProofWrongToken:   "wrong_token",
	ErrProofReplayed:     "replayed",
}

// ProofIDStore records proof ids so each proof works once. Satisfied by
// store.SqlStore (UseProofID). Any error is taken as "already used". now is
// the checker's clock, so the store and the checker agree on what is current.
type ProofIDStore interface {
	UseProofID(id string, now, until time.Time) error
}

// KeyProofChecker checks the DPoP proof on renew, release and delegate.
// It records its own refusals in the audit trail because DelegHdl has no
// audit log of its own.
type KeyProofChecker struct {
	seen     ProofIDStore
	auditLog AuditRecorder
	now      func() time.Time
	public   *url.URL // AA_PUBLIC_URL, or LocalAddress when unset; nil refuses all
}

// NewKeyProofChecker is called once at broker start (cmd/broker/main.go)
// with the store, the audit log and time.Now; tests pass a fixed clock.
// auditLog may be nil (tests only). public is AA_PUBLIC_URL, or LocalAddress
// when that is unset.
func NewKeyProofChecker(seen ProofIDStore, auditLog AuditRecorder, now func() time.Time, public *url.URL) *KeyProofChecker {
	return &KeyProofChecker{seen: seen, auditLog: auditLog, now: now, public: public}
}

// LocalAddress stands for "no AA_PUBLIC_URL": any loopback host, on the
// broker's own scheme and listen port. The missing host is what marks it.
func LocalAddress(scheme, port string) *url.URL {
	return &url.URL{Scheme: scheme, Host: ":" + port}
}

// Check verifies the proof in r against the token's cnf.jkt, the request's
// method and the broker's own address, and tokenStr (the token ValMw verified,
// whose claims are claims). nil means the proof is good and has now been used.
// ErrNoKeyBinding means the token names no key and nothing was checked or
// recorded. Any other error is a refusal and has been audited and logged.
func (c *KeyProofChecker) Check(r *http.Request, claims *token.TknClaims, tokenStr string) error {
	if claims == nil || claims.Cnf == nil {
		return ErrNoKeyBinding
	}
	err := c.check(r.Header.Values(ProofHeader), claims.Cnf.Jkt, tokenStr, r.Method, func(u *url.URL) bool {
		return c.isBrokerAddress(u, r.URL.Path)
	})
	return c.refused(err, claims, r.URL.Path)
}

// CheckRemote is Check for a request an outside service received (P2-1):
// proof is what the agent sent it, method and target are the request the
// service served. target must come from the service's own configuration, not
// from a header its caller controls.
func (c *KeyProofChecker) CheckRemote(claims *token.TknClaims, tokenStr, proof, method, target string) error {
	if claims == nil || claims.Cnf == nil {
		return ErrNoKeyBinding
	}
	want, err := url.Parse(target)
	if err != nil {
		want = &url.URL{}
	}
	var values []string
	if proof != "" {
		values = []string{proof}
	}
	err = c.check(values, claims.Cnf.Jkt, tokenStr, method, func(u *url.URL) bool {
		return want.Host != "" && sameAddress(u, want, want.Path)
	})
	return c.refused(err, claims, "/v1/token/validate")
}

// refused audits and logs a failed check and returns err unchanged. The jti it
// records is the token's, which the broker signed, never the proof's, which the
// caller chose.
func (c *KeyProofChecker) refused(err error, claims *token.TknClaims, route string) error {
	if err == nil {
		return nil
	}
	reason := proofReason[err]
	if c.auditLog != nil {
		c.auditLog.Record(audit.EventKeyProofFailed, claims.Sub, claims.TaskId, claims.OrchId,
			"key proof refused | route="+audit.Value(route)+" | reason="+reason+" | jti="+claims.Jti,
			audit.WithOutcome("denied"), audit.WithResource(route))
	}
	obs.Warn("KEYPROOF", "check", "key proof refused", "agent="+claims.Sub, "route="+route, "reason="+reason)
	return err
}

// isBrokerAddress reports whether htu names route on this broker.
func (c *KeyProofChecker) isBrokerAddress(u *url.URL, route string) bool {
	if c.public == nil {
		return false
	}
	if c.public.Hostname() != "" {
		return sameAddress(u, c.public, strings.TrimSuffix(c.public.Path, "/")+route)
	}
	host := u.Hostname()
	ip := net.ParseIP(host)
	return (strings.EqualFold(host, "localhost") || (ip != nil && ip.IsLoopback())) &&
		strings.EqualFold(u.Scheme, c.public.Scheme) && portOf(u) == c.public.Port() && u.Path == route
}

// portOf is the port a URL names; an omitted port is the scheme's default.
func portOf(u *url.URL) string {
	if p := u.Port(); p != "" {
		return p
	}
	if strings.EqualFold(u.Scheme, "https") {
		return "443"
	}
	return "80"
}

// sameAddress compares scheme, host, port and path as RFC 9449 does for htu:
// query and fragment are ignored.
func sameAddress(got, want *url.URL, wantPath string) bool {
	path := func(p string) string {
		if p == "" {
			return "/"
		}
		return p
	}
	return strings.EqualFold(got.Scheme, want.Scheme) && strings.EqualFold(got.Hostname(), want.Hostname()) &&
		portOf(got) == portOf(want) && path(got.Path) == path(wantPath)
}

// check runs the checks of plan 1b in order and returns the first failure.
func (c *KeyProofChecker) check(values []string, jkt, tokenStr, method string, addressOK func(*url.URL) bool) error {
	// 1. Exactly one header, not empty.
	if len(values) == 0 || (len(values) == 1 && values[0] == "") {
		return ErrProofMissing
	}
	if len(values) > 1 {
		return ErrProofMalformed
	}
	proof := values[0]

	// 2. Size, shape and encoding.
	if len(proof) > maxProofLen {
		return ErrProofMalformed
	}
	parts := strings.Split(proof, ".")
	if len(parts) != 3 {
		return ErrProofMalformed
	}
	header, ok := decodeObject(parts[0])
	if !ok {
		return ErrProofMalformed
	}
	payload, ok := decodeObject(parts[1])
	if !ok {
		return ErrProofMalformed
	}
	sig, err := base64.RawURLEncoding.DecodeString(parts[2])
	if err != nil || len(sig) != ed25519.SignatureSize {
		return ErrProofMalformed
	}

	// 3. typ and alg, exactly.
	if stringField(header, "typ") != "dpop+jwt" || stringField(header, "alg") != "EdDSA" {
		return ErrProofMalformed
	}

	// 4. The key: a public Ed25519 key, never a private one.
	pub, ok := ed25519JWK(header["jwk"])
	if !ok {
		return ErrProofMalformed
	}

	// 5. The key named in the token. Compared before the signature, so a
	// proof from another key is refused as wrong_key whether or not its own
	// signature holds.
	if subtle.ConstantTimeCompare([]byte(token.Thumbprint(pub)), []byte(jkt)) != 1 {
		return ErrProofWrongKey
	}

	// 6. Signature over "header.payload".
	if !ed25519.Verify(pub, []byte(parts[0]+"."+parts[1]), sig) {
		return ErrProofBadSignature
	}

	// 7. Payload fields.
	htm, okM := payload["htm"].(string)
	htu, okU := payload["htu"].(string)
	jti, okJ := payload["jti"].(string)
	ath, okA := payload["ath"].(string)
	if !okM || !okU || !okJ || !okA || len(jti) < minJTILen || len(jti) > maxJTILen {
		return ErrProofMalformed
	}
	iatNum, okI := payload["iat"].(json.Number)
	if !okI {
		return ErrProofMalformed
	}
	iatSec, err := iatNum.Int64()
	if err != nil {
		return ErrProofMalformed
	}
	u, err := url.Parse(htu)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return ErrProofMalformed
	}

	// 8. This request: method and whole address.
	if htm != method || !addressOK(u) {
		return ErrProofWrongRoute
	}

	// 9. Fresh.
	iat := time.Unix(iatSec, 0)
	now := c.now()
	if iat.Before(now.Add(-ProofMaxAge)) || iat.After(now.Add(ProofMaxFuture)) {
		return ErrProofStale
	}

	// 10. This token.
	sum := sha256.Sum256([]byte(tokenStr))
	if subtle.ConstantTimeCompare([]byte(ath), []byte(base64.RawURLEncoding.EncodeToString(sum[:]))) != 1 {
		return ErrProofWrongToken
	}

	// 11. Once. Recorded last, so only a holder of the key can add entries.
	// The store reads the same clock (now) the age check above used (review N2).
	if c.seen == nil || c.seen.UseProofID(jkt+"."+jti, now, iat.Add(ProofMaxAge)) != nil {
		return ErrProofReplayed
	}
	return nil
}

// decodeObject decodes one base64url (no padding) part holding a JSON
// object. Numbers stay json.Number so iat can be required to be whole.
func decodeObject(part string) (map[string]any, bool) {
	raw, err := base64.RawURLEncoding.DecodeString(part)
	if err != nil {
		return nil, false
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	var obj map[string]any
	if err := dec.Decode(&obj); err != nil || obj == nil || dec.More() {
		return nil, false
	}
	return obj, true
}

func stringField(m map[string]any, key string) string {
	s, ok := m[key].(string)
	if !ok {
		return ""
	}
	return s
}

// ed25519JWK accepts only {"kty":"OKP","crv":"Ed25519","x":<32 bytes>}
// with no private part "d", and x a usable agent key (not small-order:
// security review M1, defense in depth behind the same check at Register).
func ed25519JWK(v any) (ed25519.PublicKey, bool) {
	jwk, ok := v.(map[string]any)
	if !ok {
		return nil, false
	}
	if _, hasD := jwk["d"]; hasD {
		return nil, false
	}
	if stringField(jwk, "kty") != "OKP" || stringField(jwk, "crv") != "Ed25519" {
		return nil, false
	}
	x, err := base64.RawURLEncoding.DecodeString(stringField(jwk, "x"))
	if err != nil || !token.UsableAgentKey(x) {
		return nil, false
	}
	return ed25519.PublicKey(x), true
}
