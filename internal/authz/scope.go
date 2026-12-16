// SPDX-License-Identifier: LicenseRef-PolyForm-Internal-Use-1.0.0

// Package authz provides scope-based authorization and Bearer token
// validation middleware for the AgentWrit broker.
//
// # Scope Model
//
// Scopes follow the format "action:resource:identifier" (e.g.
// "read:data:project-42"). The identifier segment may be the wildcard "*"
// which matches any identifier for that action/resource pair.
//
// Scope attenuation is enforced at registration, delegation, and every
// authenticated request: a set of requested scopes is valid only when every
// element is covered by the allowed scopes. See [ScopeIsSubset].
//
// # Middleware
//
// [ValMw] is an HTTP middleware that extracts a Bearer token from the
// Authorization header, verifies it with [TokenVerifier], checks revocation
// via [RevocationChecker], and stores the decoded [token.TknClaims] in the
// request context. Downstream handlers retrieve claims with
// [ClaimsFromContext].
//
// For endpoints that require a specific scope, wrap the handler with
// [WithRequiredScope].
package authz

import (
	"errors"
	"fmt"
	"strings"
)

// ErrInvalidScope is returned by [ParseScope] when the input does not
// contain exactly three non-empty colon-separated segments.
var ErrInvalidScope = errors.New("invalid scope format: expected action:resource:identifier")

// ParseScope splits a scope string into its three components. The input
// must have the form "action:resource:identifier" where none of the parts
// are empty. On failure it returns [ErrInvalidScope].
func ParseScope(s string) (action, resource, identifier string, err error) {
	parts := strings.SplitN(s, ":", 3)
	if len(parts) != 3 {
		return "", "", "", fmt.Errorf("%w: %q", ErrInvalidScope, s)
	}
	if parts[0] == "" || parts[1] == "" || parts[2] == "" {
		return "", "", "", fmt.Errorf("%w: %q", ErrInvalidScope, s)
	}
	return parts[0], parts[1], parts[2], nil
}

// IsReservedScope reports whether a permission belongs only to operator
// tokens (action "admin") or app tokens (action "app"). Such a permission must
// never sit in an app's limit, a launch token, an agent's registration or a
// delegation: an agent holding one could act as the operator or as an app
// (P0-6, the escape proven on 11 Nov). Called by the app service (limits),
// the launch-token handler, agent registration and delegation.
//
// The match is exact on the first part, so "application:data:x" is not
// reserved, and a malformed permission is not reserved (ParseScope rejects it
// on its own path). A wildcard action ("*:revoke:*") is not reserved either:
// actions are matched exactly everywhere, so it covers nothing reserved.
func IsReservedScope(scope string) bool {
	action, _, _, err := ParseScope(scope)
	if err != nil {
		return false
	}
	return action == "admin" || action == "app"
}

// FirstReservedScope returns the first reserved permission in scopes (see
// [IsReservedScope]) and true, or "" and false when there is none. Callers use
// the returned permission in their audit detail.
func FirstReservedScope(scopes []string) (string, bool) {
	for _, s := range scopes {
		if IsReservedScope(s) {
			return s, true
		}
	}
	return "", false
}

// scopeCovers checks if allowed scope B covers requested scope A.
// A is covered by B if: A.action == B.action AND A.resource == B.resource AND
// (A.identifier == B.identifier OR B.identifier == "*").
func scopeCovers(requested, allowed string) bool {
	rAct, rRes, rId, err := ParseScope(requested)
	if err != nil {
		return false
	}
	aAct, aRes, aId, err := ParseScope(allowed)
	if err != nil {
		return false
	}

	if rAct != aAct || rRes != aRes {
		return false
	}
	return rId == aId || aId == "*"
}

// ScopeIsSubset returns true if every scope in requested is covered by at
// least one scope in allowed. A scope is covered when its action and
// resource match and either the identifiers are equal or the allowed
// identifier is the wildcard "*". This enforces the attenuation rule:
// requested scopes cannot widen allowed scopes. Equal is accepted
// (same-scope delegation is a deliberate pattern); narrower is accepted;
// broader is rejected. See issue #41 for why this is not a strict-subset
// check.
func ScopeIsSubset(requested, allowed []string) bool {
	for _, req := range requested {
		covered := false
		for _, allow := range allowed {
			if scopeCovers(req, allow) {
				covered = true
				break
			}
		}
		if !covered {
			return false
		}
	}
	return true
}
