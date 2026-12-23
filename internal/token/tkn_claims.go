// SPDX-License-Identifier: LicenseRef-PolyForm-Internal-Use-1.0.0

// Package token implements EdDSA (Ed25519) JWT token issuance, verification,
// and renewal for the AgentWrit broker.
//
// Tokens follow the compact JWT serialization (header.payload.signature) with
// algorithm "EdDSA". Claims include standard fields (iss, sub, exp, nbf, iat,
// jti) plus AgentWrit extensions (scope, task_id, orch_id, delegation_chain).
//
// The issuer (iss claim) is operator-configured via cfg.Issuer (env: AA_ISSUER).
// Empty cfg.Issuer skips issuer enforcement on verify, mirroring the Audience
// contract. Subjects are SPIFFE-format agent IDs (see package identity).
// Scopes use the "action:resource:identifier" format (see package authz).
package token

import (
	"errors"
	"time"
)

// Sentinel errors returned by [TknClaims.Validate].
var (
	ErrTokenExpired     = errors.New("token expired")
	ErrTokenNotYetValid = errors.New("token not yet valid")
	ErrInvalidIssuer    = errors.New("invalid issuer")
	ErrMissingJTI       = errors.New("missing jti")
	ErrMissingSubject   = errors.New("missing subject")
	ErrNoExpiry         = errors.New("token has no expiry")
)

// TknClaims represents the JWT payload for an AgentWrit token. Standard
// registered claims (iss, sub, aud, exp, nbf, iat, jti) are complemented
// by private claims for scope enforcement, task tracking, and delegation.
type TknClaims struct {
	Iss        string        `json:"iss"`
	Sub        string        `json:"sub"`
	Aud        []string      `json:"aud,omitempty"`
	Exp        int64         `json:"exp"`
	Nbf        int64         `json:"nbf"`
	Iat        int64         `json:"iat"`
	Jti        string        `json:"jti"`
	Sid        string        `json:"sid,omitempty"`
	SessionExp int64         `json:"session_exp,omitempty"`
	Scope      []string      `json:"scope"`
	TaskId     string        `json:"task_id,omitempty"`
	OrchId     string        `json:"orch_id,omitempty"`
	DelegChain []DelegRecord `json:"delegation_chain,omitempty"`
	ChainHash  string        `json:"chain_hash,omitempty"`
	// AppId is the app the agent belongs to (ADR 031), so a cancel can reach an
	// app's agents after a restart, when the broker has forgotten its agent
	// records (ADR 030, revoke.RevSvc.IsRevoked). Set only on agent tokens:
	// IdSvc.Register takes it from the launch token, DelegSvc from the giver's
	// record, Renew copies it. Operator and app tokens have none, nor do agent
	// tokens issued before the claim existed. Services see it in validate.
	AppId string `json:"app_id,omitempty"`
	// Cnf names the key the token is bound to (P0-2). Set only on agent
	// tokens: IdSvc.Register puts the registered key here, DelegSvc the
	// receiving agent's stored key, Renew copies it unchanged. Operator and
	// app tokens have none (omitted from the JSON). Renew, release and
	// delegate then need a proof signed with that key (authz.KeyProofChecker).
	// Resource servers that only call validate see it but are not required
	// to check it (P2-1).
	Cnf *Cnf `json:"cnf,omitempty"`
}

// Cnf is the RFC 7800 confirmation claim. Jkt is the RFC 7638 thumbprint
// of the agent's Ed25519 public key, as computed by [Thumbprint].
type Cnf struct {
	Jkt string `json:"jkt"`
}

// DelegRecord represents a single link in a delegation chain. Each entry
// records the delegating agent, the scope it held at the time of
// delegation, and a timestamp. The chain is appended to the token claims
// of the delegated token so the full provenance is visible to verifiers.
type DelegRecord struct {
	Agent       string    `json:"agent"`
	Scope       []string  `json:"scope"`
	DelegatedAt time.Time `json:"delegated_at"`
	Signature   string    `json:"signature,omitempty"`
}

// Validate checks structural integrity and temporal validity of the claims.
// It returns an error if the subject or JTI is empty, the token has expired,
// or the token is not yet valid (nbf). Issuer enforcement happens at the
// service layer (TknSvc.Verify) where cfg.Issuer is available — Validate
// stays a pure structural check with no config dependency (TD-TOKEN-001).
func (c *TknClaims) Validate() error {
	if c.Sub == "" {
		return ErrMissingSubject
	}
	if c.Jti == "" {
		return ErrMissingJTI
	}
	now := time.Now().Unix()
	if c.Exp <= 0 {
		return ErrNoExpiry
	}
	if now > c.Exp {
		return ErrTokenExpired
	}
	if c.Nbf != 0 && now < c.Nbf {
		return ErrTokenNotYetValid
	}
	return nil
}
