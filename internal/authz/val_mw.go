// SPDX-License-Identifier: LicenseRef-PolyForm-Internal-Use-1.0.0

package authz

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/devonartis/agentwrit/internal/audit"
	"github.com/devonartis/agentwrit/internal/problemdetails"
	"github.com/devonartis/agentwrit/internal/token"
)

// contextKey is an unexported type for context keys in this package.
type contextKey int

const (
	claimsKey contextKey = iota
)

// TokenVerifier is the interface required by [ValMw] to verify bearer
// tokens. It is satisfied by [token.TknSvc].
type TokenVerifier interface {
	Verify(tokenStr string) (*token.TknClaims, error)
}

// AuditRecorder records structured audit events. It is satisfied by
// [audit.AuditLog].
type AuditRecorder interface {
	Record(eventType, agentID, taskID, orchID, detail string, opts ...audit.RecordOption)
}

// ValMw is the validation middleware. It extracts the Bearer token from the
// Authorization header, verifies it via [TokenVerifier], and stores the
// resulting [token.TknClaims] in the request context for downstream handlers.
//
// Revocation is checked in one place, inside Verify (main.go wires the
// revoker), so it also covers POST /v1/token/validate. ValMw only records who
// a refused, revoked token belonged to (ADR 023).
type ValMw struct {
	tknSvc   TokenVerifier
	auditLog AuditRecorder
	audience string
}

// NewValMw creates a new validation middleware. auditLog may be nil to disable
// audit recording. When audience is non-empty, every token's aud claim is
// checked for a matching value; empty skips the check.
func NewValMw(tknSvc TokenVerifier, auditLog AuditRecorder, audience string) *ValMw {
	return &ValMw{
		tknSvc:   tknSvc,
		auditLog: auditLog,
		audience: audience,
	}
}

// Wrap returns an [http.Handler] that validates the Bearer token before
// passing the request to next. On authentication failure it responds with
// a 401 RFC 7807 problem response and does not call next. A revoked token gets
// the same answer as any other bad token, so its holder learns nothing.
func (m *ValMw) Wrap(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		authHeader := r.Header.Get("Authorization")
		if authHeader == "" {
			if m.auditLog != nil {
				m.auditLog.Record(audit.EventTokenAuthFailed, "", "", "", "missing authorization header | path="+audit.Value(r.URL.Path),
					audit.WithOutcome("denied"), audit.WithResource(r.URL.Path))
			}
			problemdetails.WriteProblem(r.Context(), w, 401, "unauthorized", "missing authorization header", r.URL.Path)
			return
		}

		scheme, tokenStr := splitAuthorization(authHeader)
		if scheme == "" {
			if m.auditLog != nil {
				m.auditLog.Record(audit.EventTokenAuthFailed, "", "", "", "invalid authorization scheme | path="+audit.Value(r.URL.Path),
					audit.WithOutcome("denied"), audit.WithResource(r.URL.Path))
			}
			problemdetails.WriteProblem(r.Context(), w, 401, "unauthorized", "invalid authorization scheme", r.URL.Path)
			return
		}

		claims, err := m.tknSvc.Verify(tokenStr)
		if err != nil {
			var revoked *token.RevokedError
			if errors.As(err, &revoked) {
				RefuseRevoked(w, r, m.auditLog, revoked)
				return
			}
			if m.auditLog != nil {
				m.auditLog.Record(audit.EventTokenAuthFailed, "", "", "", "token verification failed: "+err.Error()+" | path="+audit.Value(r.URL.Path),
					audit.WithOutcome("denied"), audit.WithResource(r.URL.Path))
			}
			problemdetails.WriteProblem(r.Context(), w, 401, "unauthorized", "token verification failed", r.URL.Path)
			return
		}

		// A key-bound token travels as DPoP, any other as Bearer (P2-1,
		// RFC 9449 section 7.1). Checked after Verify, which says which it is.
		if want := schemeFor(claims); scheme != want {
			if m.auditLog != nil {
				m.auditLog.Record(audit.EventTokenAuthFailed, claims.Sub, claims.TaskId, claims.OrchId,
					"invalid authorization scheme | expected="+want+" | path="+audit.Value(r.URL.Path)+" | jti="+claims.Jti,
					audit.WithOutcome("denied"), audit.WithResource(r.URL.Path))
			}
			if want == schemeDPoP {
				w.Header().Set("WWW-Authenticate", `DPoP algs="EdDSA"`)
			}
			problemdetails.WriteProblem(r.Context(), w, 401, "unauthorized", "invalid authorization scheme", r.URL.Path)
			return
		}

		// Audience validation (skip when not configured)
		if m.audience != "" && !containsAudience(claims.Aud, m.audience) {
			if m.auditLog != nil {
				m.auditLog.Record(audit.EventTokenAuthFailed, claims.Sub, claims.TaskId, claims.OrchId,
					"audience mismatch | expected="+m.audience+" | path="+audit.Value(r.URL.Path)+" | jti="+claims.Jti,
					audit.WithOutcome("denied"), audit.WithResource(r.URL.Path))
			}
			problemdetails.WriteProblem(r.Context(), w, 401, "unauthorized", "token audience mismatch", r.URL.Path)
			return
		}

		ctx := context.WithValue(r.Context(), claimsKey, claims)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// RefuseRevoked answers a request made with a revoked token and records whose
// token it was and which one. Called by [ValMw.Wrap], and by handler.RenewHdl
// when the token is canceled between that check and the renewal itself, so both
// give the same answer. auditLog may be nil.
//
// The entry is filed under the task the token names. When a canceled task covers
// the token the detail names it too, so a search for either finds the entry.
func RefuseRevoked(w http.ResponseWriter, r *http.Request, auditLog AuditRecorder, revoked *token.RevokedError) {
	if auditLog != nil {
		auditLog.Record(audit.EventTokenRevokedAccess, revoked.Sub, revoked.TaskId, revoked.OrchId,
			"revoked token used | path="+audit.Value(r.URL.Path)+" | jti="+revoked.Jti+audit.CanceledTasks(revoked.CanceledTasks),
			audit.WithOutcome("denied"), audit.WithResource(r.URL.Path))
	}
	problemdetails.WriteProblem(r.Context(), w, 401, "unauthorized", "token verification failed", r.URL.Path)
}

// callerKindMatches is the second lock on operator and app routes (P0-6, D2):
// a route guarded by an operator permission (action "admin") opens only for
// the operator (owner "admin"), and a route guarded by an app permission
// (action "app") only for an app (owner "app:<id>"). Holding the permission is
// not enough. After P0-6 no agent can be given such a permission, but a token
// issued before the upgrade can still carry one until it expires (renewal of
// such a token is refused, see handler.RenewHdl); this makes
// it useless, and one missed check elsewhere is not enough to escape. Routes
// guarded by any other permission are unaffected.
func callerKindMatches(scope, sub string) bool {
	action, _, _, err := ParseScope(scope)
	if err != nil {
		return true // a malformed required scope fails ScopeIsSubset on its own
	}
	switch action {
	case "admin":
		return sub == "admin"
	case "app":
		return strings.HasPrefix(sub, "app:")
	default:
		return true
	}
}

// RequireScope returns a handler that checks that the authenticated
// token's scopes cover the given scope string. It must be used after
// [ValMw.Wrap] so that claims are present in the context. If the scope
// check fails it responds with a 403 RFC 7807 problem response and
// records a scope_violation audit event.
func (m *ValMw) RequireScope(scope string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		claims := ClaimsFromContext(r.Context())
		if claims == nil {
			problemdetails.WriteProblem(r.Context(), w, 401, "unauthorized", "no claims in context", r.URL.Path)
			return
		}

		held := ScopeIsSubset([]string{scope}, claims.Scope)
		if !held || !callerKindMatches(scope, claims.Sub) {
			reason := ""
			if held {
				// The permission was held; the caller kind was the reason (P0-6
				// D2), so the operator can tell this apart from a missing one.
				reason = " | reason=caller_kind"
			}
			if m.auditLog != nil {
				m.auditLog.Record(audit.EventScopeViolation, claims.Sub, claims.TaskId, claims.OrchId,
					"scope_violation | required="+scope+" | actual="+audit.Values(claims.Scope, ",")+" | path="+audit.Value(r.URL.Path)+reason,
					audit.WithOutcome("denied"), audit.WithResource(r.URL.Path))
			}
			problemdetails.WriteProblem(r.Context(), w, 403, "insufficient_scope", "token lacks required scope: "+scope, r.URL.Path)
			return
		}

		next.ServeHTTP(w, r)
	})
}

// RequireAnyScope returns a handler that checks that the authenticated
// token's scopes cover at least one of the given scopes. This enables
// endpoints to accept multiple caller types (e.g., both admin and app
// JWTs). It must be used after [ValMw.Wrap] so that claims are present
// in the context. If none of the scopes match it responds with a 403
// RFC 7807 problem response and records a scope_violation audit event.
func (m *ValMw) RequireAnyScope(scopes []string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		claims := ClaimsFromContext(r.Context())
		if claims == nil {
			problemdetails.WriteProblem(r.Context(), w, 401, "unauthorized", "no claims in context", r.URL.Path)
			return
		}

		for _, scope := range scopes {
			if ScopeIsSubset([]string{scope}, claims.Scope) && callerKindMatches(scope, claims.Sub) {
				next.ServeHTTP(w, r)
				return
			}
		}

		if m.auditLog != nil {
			m.auditLog.Record(audit.EventScopeViolation, claims.Sub, claims.TaskId, claims.OrchId,
				fmt.Sprintf("scope_violation | required_any=%v | actual=%s | path=%s",
					scopes, audit.Values(claims.Scope, ","), audit.Value(r.URL.Path)),
				audit.WithOutcome("denied"), audit.WithResource(r.URL.Path))
		}
		problemdetails.WriteProblem(r.Context(), w, 403, "insufficient_scope",
			fmt.Sprintf("token lacks required scope: requires one of %v", scopes), r.URL.Path)
	})
}

// ContextWithClaims stores claims in context. Exported for testing.
func ContextWithClaims(ctx context.Context, claims *token.TknClaims) context.Context {
	return context.WithValue(ctx, claimsKey, claims)
}

// ClaimsFromContext extracts the [token.TknClaims] stored by [ValMw.Wrap]
// from the request context. It returns nil if no claims are present.
func ClaimsFromContext(ctx context.Context) *token.TknClaims {
	v := ctx.Value(claimsKey)
	if v == nil {
		return nil
	}
	claims, ok := v.(*token.TknClaims)
	if !ok {
		return nil
	}
	return claims
}

// containsAudience checks whether aud contains the expected audience string.
func containsAudience(aud []string, expected string) bool {
	for _, a := range aud {
		if a == expected {
			return true
		}
	}
	return false
}

// The two Authorization schemes the broker reads.
const (
	schemeBearer = "Bearer"
	schemeDPoP   = "DPoP"
)

func schemeFor(claims *token.TknClaims) string {
	if claims.Cnf != nil {
		return schemeDPoP
	}
	return schemeBearer
}

// splitAuthorization returns the scheme and token of an Authorization header,
// or two empty strings for any other scheme.
func splitAuthorization(header string) (scheme, tok string) {
	for _, s := range []string{schemeBearer, schemeDPoP} {
		if rest, ok := strings.CutPrefix(header, s+" "); ok {
			return s, rest
		}
	}
	return "", ""
}

// TokenFromRequest extracts the raw token string from the Authorization
// header, under either scheme. It returns an empty string if the header is
// missing or uses neither.
func TokenFromRequest(r *http.Request) string {
	_, tok := splitAuthorization(r.Header.Get("Authorization"))
	return tok
}
