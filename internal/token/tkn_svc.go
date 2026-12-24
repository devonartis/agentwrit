// SPDX-License-Identifier: LicenseRef-PolyForm-Internal-Use-1.0.0

package token

import (
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/devonartis/agentwrit/internal/cfg"
	"github.com/devonartis/agentwrit/internal/obs"
)

// Sentinel errors for token verification. A single generic message is returned
// to callers — the specific error is only visible internally to prevent
// information leakage about token structure or revocation state.
var (
	ErrInvalidToken     = errors.New("invalid token format")
	ErrSignatureInvalid = errors.New("signature verification failed")
	ErrTokenRevoked     = errors.New("token has been revoked")
)

// RevokedError is what Verify and Renew return for a revoked token. ValMw reads it so
// the audit log can name whose token was presented (ADR 023) and which one
// (P2-6); the caller of the API is told nothing more than for any bad token. It
// carries only these fields, never the claims, so a failed check grants nothing.
// Verify returns it only after the signature and lifetime checks pass, so a forged
// token cannot put another agent's name in the log.
type RevokedError struct {
	Sub    string
	TaskId string
	OrchId string
	Jti    string
	// CanceledTasks can name other tasks than TaskId, which is the one that
	// started the chain: a token handed on stops with any holder's task.
	CanceledTasks []string
}

// revokedError is for a token whose signature was checked and that s.revoker
// has just refused.
func (s *TknSvc) revokedError(c *TknClaims) *RevokedError {
	return &RevokedError{Sub: c.Sub, TaskId: c.TaskId, OrchId: c.OrchId, Jti: c.Jti, CanceledTasks: s.revoker.CanceledTasks(c)}
}

func (e *RevokedError) Error() string { return ErrTokenRevoked.Error() }

// Unwrap keeps errors.Is(err, ErrTokenRevoked) true.
func (e *RevokedError) Unwrap() error { return ErrTokenRevoked }

// IssueReq contains the parameters for issuing a new token.
//
// Sub identifies the principal: "admin" for operators, "app:<appID>" for
// registered applications, or a SPIFFE ID for agents. Scope defines what
// the token holder can do — admin scopes (admin:revoke:*, admin:audit:*),
// app scopes (app:launch-tokens:*, app:agents:*), or task-specific agent
// scopes (read:data:*, write:logs:*). TTL is seconds; 0 falls back to
// DefaultTTL; always clamped by MaxTTL in Issue().
type IssueReq struct {
	Sub        string
	Aud        []string
	Scope      []string
	TaskId     string
	OrchId     string
	AppId      string // agent tokens only, see TknClaims.AppId
	Sid        string
	TTL        int // seconds; 0 means use DefaultTTL
	DelegChain []DelegRecord
	ChainHash  string
	// NotAfter, when > 0, is the latest end time (unix seconds) the new
	// token may have; Issue caps exp at it after the TTL and MaxTTL steps.
	// DelegSvc passes the delegating token's exp so a handed-on token never
	// outlives its source (P0-7). 0 leaves Issue unchanged for every other
	// caller.
	NotAfter int64
	// StartSession starts a new agent session (P0-3): Issue draws a random
	// sid and sets session_exp = now + cfg.MaxSessionTTL, and the token ends
	// no later than that. Set only by IdSvc.Register, so only an agent
	// registration starts a session; operator, app and delegated tokens have
	// none. Any Sid or SessionExp in the request is replaced.
	StartSession bool
	// SessionExp, when > 0, carries an existing session forward: it is
	// copied into the token and caps exp like NotAfter (the tighter of the
	// two applies). Renew passes the presented token's own value, so the end
	// comes from the signed token, never from the current config: a restart
	// or a changed AA_MAX_SESSION_TTL cannot move it.
	SessionExp int64
	// Cnf, when set, binds the token to an agent key (P0-2): copied into
	// the cnf claim as given. Set by IdSvc.Register (the key just verified),
	// DelegSvc.Delegate (the receiving agent's stored key) and Renew (the
	// presented token's value). Nil for operator and app tokens.
	Cnf *Cnf
}

// ErrNotAfterPassed is returned by [TknSvc.Issue] when NotAfter is already
// in the past, so no lifetime is left to give.
var ErrNotAfterPassed = errors.New("requested end time has already passed")

// Session errors (P0-3). The messages are written to the audit trail by
// RenewHdl, so they are plain words for the operator.
var (
	// ErrSessionLimitReached: the presented token already ends at its
	// session end, so a renewal could add no time. RenewHdl answers 403.
	ErrSessionLimitReached = errors.New("session limit reached")
	// ErrNoSession: the presented token carries no session_exp, so it was
	// issued before sessions existed. RenewHdl answers 401; the agent
	// registers again to get a token with a session.
	ErrNoSession = errors.New("token has no session (issued before the session limit)")
	// ErrSessionLimitNotSet: StartSession with cfg.MaxSessionTTL <= 0. Only
	// reachable from a hand-built config (cfg.Load always sets it); refusing
	// keeps a missing limit from meaning "no limit".
	ErrSessionLimitNotSet = errors.New("session limit is not configured")
)

// IssueResp is returned by [TknSvc.Issue] and contains the compact JWT
// string, the effective TTL, the token type ("Bearer"), and a pointer to
// the embedded [TknClaims] for convenience.
type IssueResp struct {
	AccessToken string `json:"access_token"`
	ExpiresIn   int    `json:"expires_in"`
	TokenType   string `json:"token_type"`
	Claims      *TknClaims
}

// jwtHeader is the fixed EdDSA JWT header.
type jwtHeader struct {
	Alg string `json:"alg"`
	Typ string `json:"typ"`
	Kid string `json:"kid,omitempty"`
}

// Thumbprint returns the RFC 7638 JWK Thumbprint of an Ed25519 public key:
// base64url (no padding) SHA-256 of {"crv":"Ed25519","kty":"OKP","x":"..."}.
//
// Used for two different keys: the broker's own signing key (the JWT kid
// header, NewTknSvc) and an agent's registered key (cnf.jkt, P0-2), which
// IdSvc and DelegSvc put in agent tokens and authz.KeyProofChecker compares
// against the key in a proof. One computation, so a client that can work
// out one can work out the other.
func Thumbprint(pub ed25519.PublicKey) string {
	x := base64.RawURLEncoding.EncodeToString(pub)
	canonical := `{"crv":"Ed25519","kty":"OKP","x":"` + x + `"}`
	h := sha256.Sum256([]byte(canonical))
	return base64.RawURLEncoding.EncodeToString(h[:])
}

// TknSvc is the core token service — the single authority for all JWT
// operations in the broker. It signs, verifies, renews, and enforces TTL
// constraints on every token in the system.
//
// Callers:
//   - AdminSvc calls Issue to create admin JWTs (scope: admin:*)
//   - AppSvc calls Issue to create app JWTs (scope: app:*)
//   - IdentitySvc calls Issue to create agent JWTs (scope: task-specific, e.g. read:data:*)
//   - RenewHdl calls Renew for agents extending their session
//   - ValMw and ValHdl call Verify to authenticate any incoming Bearer token
//
// TknSvc does NOT enforce who can call it — that's the handler/middleware
// layer's job (scope checks via ValMw.RequireScope). TknSvc trusts its
// callers to have already passed authorization checks.
type TknSvc struct {
	signingKey ed25519.PrivateKey
	pubKey     ed25519.PublicKey
	kid        string // RFC 7638 JWK Thumbprint
	cfg        cfg.Cfg
	revoker    Revoker
}

// Kid returns the computed RFC 7638 JWK Thumbprint used as the JWT kid header.
func (s *TknSvc) Kid() string { return s.kid }

// SetRevoker injects a Revoker implementation (typically RevSvc) after
// construction. Called at broker bootstrap to break the circular dependency
// between TknSvc and RevSvc.
func (s *TknSvc) SetRevoker(r Revoker) {
	s.revoker = r
}

// NewTknSvc creates a new token service with the given Ed25519 key pair
// and broker configuration. The key pair is used for signing (Issue) and
// verification (Verify) of all tokens. The kid (Key ID) is computed as
// the RFC 7638 JWK Thumbprint of the public key.
func NewTknSvc(signingKey ed25519.PrivateKey, pubKey ed25519.PublicKey, c cfg.Cfg) *TknSvc {
	kid := Thumbprint(pubKey)
	return &TknSvc{
		signingKey: signingKey,
		pubKey:     pubKey,
		kid:        kid,
		cfg:        c,
	}
}

// Issue creates a new EdDSA-signed JWT.
//
// Called by three roles, each with different scope semantics:
//   - Admin (via AdminSvc): sub="admin", scope=admin:*, TTL=300 (hardcoded, see TD-010)
//   - App (via AppSvc.Authenticate): sub="app:<appID>", scope=app:*, TTL=app.TokenTTL
//   - Agent (via IdentitySvc.Register): sub=SPIFFE ID, scope=task-specific, TTL=launch token's max_ttl,
//     StartSession=true, so the token also ends no later than the new session end (P0-3)
//
// Issue does NOT check authorization — callers must have already passed
// scope checks. MaxTTL is the global safety ceiling; no caller can bypass it.
func (s *TknSvc) Issue(req IssueReq) (*IssueResp, error) {
	ttl := req.TTL
	if ttl <= 0 {
		ttl = s.cfg.DefaultTTL
	}
	if s.cfg.MaxTTL > 0 && ttl > s.cfg.MaxTTL {
		ttl = s.cfg.MaxTTL
	}

	now := time.Now().Unix()

	sid, sessionExp := req.Sid, req.SessionExp
	if req.StartSession {
		if s.cfg.MaxSessionTTL <= 0 {
			return nil, ErrSessionLimitNotSet
		}
		sid = randomJTI() // same generator as jti: 16 random bytes, 32 hex characters
		sessionExp = now + int64(s.cfg.MaxSessionTTL)
	}

	// The cap is applied to the end time, using the same clock reading as
	// exp itself, so a second ticking over cannot carry exp past NotAfter
	// or the session end.
	notAfter := req.NotAfter
	if sessionExp > 0 && (notAfter <= 0 || sessionExp < notAfter) {
		notAfter = sessionExp
	}
	if notAfter > 0 {
		if notAfter <= now {
			return nil, ErrNotAfterPassed
		}
		if now+int64(ttl) > notAfter {
			ttl = int(notAfter - now)
		}
	}
	jti := randomJTI()

	claims := &TknClaims{
		Iss:        s.cfg.Issuer,
		Sub:        req.Sub,
		Aud:        req.Aud,
		Exp:        now + int64(ttl),
		Nbf:        now,
		Iat:        now,
		Jti:        jti,
		Sid:        sid,
		SessionExp: sessionExp,
		Scope:      req.Scope,
		TaskId:     req.TaskId,
		OrchId:     req.OrchId,
		AppId:      req.AppId,
		DelegChain: req.DelegChain,
		ChainHash:  req.ChainHash,
		Cnf:        req.Cnf,
	}

	tokenStr, err := s.sign(claims)
	if err != nil {
		return nil, fmt.Errorf("sign token: %w", err)
	}

	// Metric: count issued tokens by primary scope.
	scopeLabel := "none"
	if len(req.Scope) > 0 {
		scopeLabel = req.Scope[0]
	}
	obs.TokensIssuedTotal.WithLabelValues(scopeLabel).Inc()

	return &IssueResp{
		AccessToken: tokenStr,
		ExpiresIn:   ttl,
		TokenType:   "Bearer",
		Claims:      claims,
	}, nil
}

// Verify validates a compact JWT string — signature, claims, and revocation.
//
// Role-agnostic: validates admin, app, and agent tokens identically.
// The caller (ValMw, ValHdl, Renew) decides what to do with the claims —
// Verify does not check scope or role. Apps use ValHdl (POST /v1/token/validate)
// to check agent tokens before granting access to resources.
func (s *TknSvc) Verify(tokenStr string) (*TknClaims, error) {
	parts := strings.SplitN(tokenStr, ".", 3)
	if len(parts) != 3 {
		return nil, ErrInvalidToken
	}

	// Validate JWT header: alg must be EdDSA, kid (if present) must match.
	hdrJSON, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil {
		return nil, ErrInvalidToken
	}
	var hdr jwtHeader
	if err := json.Unmarshal(hdrJSON, &hdr); err != nil {
		return nil, ErrInvalidToken
	}
	if hdr.Alg != "EdDSA" {
		return nil, ErrInvalidToken
	}
	if hdr.Kid != "" && hdr.Kid != s.kid {
		obs.Warn("TOKEN", "verify", "kid mismatch — possible key rotation or wrong key", "got="+hdr.Kid, "want="+s.kid)
		return nil, ErrInvalidToken
	}

	// Decode and verify signature
	signingInput := parts[0] + "." + parts[1]
	sigBytes, err := base64.RawURLEncoding.DecodeString(parts[2])
	if err != nil {
		return nil, ErrSignatureInvalid
	}

	if !ed25519.Verify(s.pubKey, []byte(signingInput), sigBytes) {
		return nil, ErrSignatureInvalid
	}

	// Decode claims
	claimsJSON, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return nil, ErrInvalidToken
	}

	var claims TknClaims
	if err := json.Unmarshal(claimsJSON, &claims); err != nil {
		return nil, ErrInvalidToken
	}

	if err := claims.Validate(); err != nil {
		return nil, err
	}

	// Issuer check (TD-TOKEN-001): driven by cfg.Issuer, not a hardcoded literal.
	// Empty cfg.Issuer = skip the check (mirrors the Audience contract — operators
	// who don't set AA_ISSUER opt out of issuer enforcement).
	if s.cfg.Issuer != "" && claims.Iss != s.cfg.Issuer {
		return nil, ErrInvalidIssuer
	}

	if s.revoker != nil && s.revoker.IsRevoked(&claims) {
		return nil, s.revokedError(&claims)
	}

	return &claims, nil
}

// WouldBeRevoked reports whether a token with these claims would be refused as
// revoked. Called by DelegSvc before it issues a handed-on token (ADR 033) and
// by IdSvc before it registers an agent (ADR 035), so that nobody is given one
// that is dead on arrival. It is not a token check:
// the claims are the caller's own, not yet signed. Verify checks tokens.
func (s *TknSvc) WouldBeRevoked(claims *TknClaims) bool {
	return s.revoker != nil && s.revoker.IsRevoked(claims)
}

// Renew replaces an agent's token with fresh timestamps and a new JTI.
//
// Called by: RenewHdl (POST /v1/token/renew) behind ValMw. Only agents
// with valid, non-revoked tokens can renew: RenewHdl refuses operator and
// app tokens with 403 before calling this (P0-4). This method itself does
// not check the owner.
//
// SEC-A1 — TTL carry-forward: The renewed token preserves the original
// TTL (Exp - Iat), NOT DefaultTTL. Without this, an agent issued with
// TTL=120 could renew and get TTL=300 — a privilege escalation. MaxTTL
// clamp still applies via Issue().
//
// maxTTL, when > 0, is the app's current token_ttl, which RenewHdl has just read
// (ADR 034): a longer lifetime is shortened to it. It never lengthens one, so a
// token that was once shortened stays short when the app's limit is raised again.
//
// Predecessor revocation is mandatory and happens BEFORE issuance. It is
// saved first (see revoke.RevSvc.RevokeByJTI): if the save fails, nothing has
// changed, the presented token is still valid and the caller may retry.
//
// P0-3 — session end: the renewed token keeps the presented token's sid and
// session_exp and ends no later than session_exp, so near the end it is
// shorter than the original lifetime. Two refusals come BEFORE the revoke, so
// a refused renewal leaves the presented token working until its own exp:
// ErrNoSession for a token without session_exp (issued before sessions
// existed) and ErrSessionLimitReached once the token already ends at
// session_exp, as no time could be added. More time needs a new registration
// with a fresh launch token from the agent's app. Nothing is stored: the end
// is read from the signed token only.
func (s *TknSvc) Renew(tokenStr string, maxTTL int) (*IssueResp, error) {
	claims, err := s.Verify(tokenStr)
	if err != nil {
		return nil, err
	}

	if claims.SessionExp <= 0 {
		return nil, ErrNoSession
	}
	if claims.Exp >= claims.SessionExp {
		return nil, ErrSessionLimitReached
	}

	// Mandatory predecessor revocation — renewal fails if revocation fails (M5).
	// Predecessor is revoked BEFORE issuing the new token so the old JTI is
	// invalidated even if issuance subsequently fails. This ensures revoked
	// tokens cannot be reused. If the cancel cannot be saved, the error wraps
	// revoke.ErrNotSaved, the handler answers 503 and the old token stays valid.
	// Known gap, not fixed here: if the cancel IS saved and issuing the new
	// token then fails, the old token is dead and the caller has no token, so
	// "safely retry" is not true for that case; the agent must register again.
	if s.revoker != nil {
		err := s.revoker.RevokeByJTI(claims.Jti)
		// Another copy of this renewal, a release or the operator got there
		// after Verify above. Same error as if Verify had seen it.
		if errors.Is(err, ErrTokenRevoked) {
			return nil, s.revokedError(claims)
		}
		if err != nil {
			return nil, fmt.Errorf("revoke predecessor: %w", err)
		}
	}

	// Carry forward the original TTL from the token being renewed.
	// This prevents renewal from escalating to s.cfg.DefaultTTL.
	originalTTL := int(claims.Exp - claims.Iat)
	if originalTTL <= 0 {
		originalTTL = s.cfg.DefaultTTL
	}
	ttl := originalTTL
	if maxTTL > 0 {
		ttl = min(ttl, maxTTL)
	}

	resp, err := s.Issue(IssueReq{
		Sub:        claims.Sub,
		Aud:        claims.Aud,
		Scope:      claims.Scope,
		TaskId:     claims.TaskId,
		OrchId:     claims.OrchId,
		AppId:      claims.AppId,
		Sid:        claims.Sid,
		SessionExp: claims.SessionExp,
		TTL:        ttl,
		DelegChain: claims.DelegChain,
		ChainHash:  claims.ChainHash,
		// P0-2: the renewed token stays bound to the same key. RenewHdl has
		// already checked a proof made with it before calling Renew.
		Cnf: claims.Cnf,
	})
	// Only reachable if the session's last second ticked over between Verify
	// and Issue; the predecessor is already revoked by then (same known gap
	// as an Issue failure above). Reported as the session end it is.
	if errors.Is(err, ErrNotAfterPassed) {
		return nil, ErrSessionLimitReached
	}
	return resp, err
}

// PublicKey returns the Ed25519 public key so external services (resource
// servers) can verify tokens without calling back to the broker.
func (s *TknSvc) PublicKey() ed25519.PublicKey {
	return s.pubKey
}

func (s *TknSvc) sign(claims *TknClaims) (string, error) {
	hdr := jwtHeader{Alg: "EdDSA", Typ: "JWT", Kid: s.kid}
	hdrJSON, err := json.Marshal(hdr)
	if err != nil {
		return "", err
	}

	claimsJSON, err := json.Marshal(claims)
	if err != nil {
		return "", err
	}

	hdrB64 := base64.RawURLEncoding.EncodeToString(hdrJSON)
	claimsB64 := base64.RawURLEncoding.EncodeToString(claimsJSON)
	signingInput := hdrB64 + "." + claimsB64

	sig := ed25519.Sign(s.signingKey, []byte(signingInput))
	sigB64 := base64.RawURLEncoding.EncodeToString(sig)

	return signingInput + "." + sigB64, nil
}

func randomJTI() string {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		panic("crypto/rand failed: " + err.Error())
	}
	return hex.EncodeToString(b)
}
