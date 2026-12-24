// SPDX-License-Identifier: LicenseRef-PolyForm-Internal-Use-1.0.0

package handler

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"

	"github.com/devonartis/agentwrit/internal/app"
	"github.com/devonartis/agentwrit/internal/audit"
	"github.com/devonartis/agentwrit/internal/authz"
	"github.com/devonartis/agentwrit/internal/identity"
	"github.com/devonartis/agentwrit/internal/obs"
	"github.com/devonartis/agentwrit/internal/problemdetails"
	"github.com/devonartis/agentwrit/internal/revoke"
	"github.com/devonartis/agentwrit/internal/token"
)

// RenewHdl handles POST /v1/token/renew — lets an agent keep working past
// one token's lifetime, up to its session end (P0-3). The old token is
// revoked and a new one issued with the same scopes and original TTL (not
// DefaultTTL — that would be a privilege escalation, see SEC-A1), shortened
// so it ends no later than the session end. The agent's app may have been given
// a lower limit since the token was issued: scope above it refuses the renewal,
// and a longer lifetime is shortened to it (ADR 034). Must be wrapped with ValMw.
type RenewHdl struct {
	tknSvc   *token.TknSvc
	apps     app.Lookup
	auditLog *audit.AuditLog
	keyProof KeyProof
}

// NewRenewHdl creates a new token renewal handler. apps gives the current limit
// of the app a token names. The auditLog parameter
// may be nil to disable audit recording. keyProof checks the proof of the
// agent's key (P0-2); nil refuses every renewal, since every renewable
// token is bound to a key.
func NewRenewHdl(tknSvc *token.TknSvc, apps app.Lookup, auditLog *audit.AuditLog, keyProof KeyProof) *RenewHdl {
	return &RenewHdl{tknSvc: tknSvc, apps: apps, auditLog: auditLog, keyProof: keyProof}
}

type renewResp struct {
	// AccessToken is the newly issued JWT with refreshed timestamps.
	AccessToken string `json:"access_token"`
	// ExpiresIn is the token lifetime in seconds.
	ExpiresIn int `json:"expires_in"`
}

func (h *RenewHdl) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	tokenStr := authz.TokenFromRequest(r)
	if tokenStr == "" {
		problemdetails.WriteProblem(r.Context(), w, http.StatusUnauthorized, "unauthorized", "missing token", r.URL.Path)
		return
	}

	// Extract claims from context (set by ValMw) for audit trail. Every refusal
	// below names the token that was tried (jti=), so an operator can tell which
	// of a session's tokens was used (P2-6). ValMw has checked the signature, so
	// the jti is the broker's own and not the caller's word. The owner is
	// followed by " | " and not ": ": the audit log reads "name: value" as a
	// possible secret, and would hide the reason and the jti when an app, task
	// or orchestrator name holds a word such as "secret".
	claims := authz.ClaimsFromContext(r.Context())

	// Renewal is for agents only (P0-4). Operators and apps sign in again
	// with their secret when a token runs out; letting them renew meant a
	// stolen operator or app token could be kept alive forever (D1). The
	// rule names who MAY renew, so any new kind of token is refused until
	// someone allows it. A delegated token's owner is the receiving agent's
	// id, so it passes this check and is refused further down (P0-7, D3).
	// The refusal comes before Renew, so the presented token is not revoked
	// and a thief cannot lock the real owner out (D2).
	if claims == nil || !isAgentSub(claims.Sub) {
		if h.auditLog != nil && claims != nil {
			h.auditLog.Record(audit.EventTokenRenewalFailed, claims.Sub, claims.TaskId, claims.OrchId,
				fmt.Sprintf("token renewal refused for owner=%s | only agent tokens can be renewed jti=%s", claims.Sub, claims.Jti),
				audit.WithOutcome("denied"))
		}
		obs.Warn("RENEW", "hdl", "token renewal refused: not an agent token")
		problemdetails.WriteProblem(r.Context(), w, http.StatusForbidden, "forbidden", "only agent tokens can be renewed", r.URL.Path)
		return
	}

	// An agent token that holds an operator (admin:) or app (app:) permission
	// can only have been issued before P0-6. It is not renewed, so such a
	// permission dies with the token instead of being carried forward; inside
	// the broker it opens nothing (authz callerKindMatches), but an outside
	// service reading /v1/token/validate would keep seeing it. Refused before
	// Renew, so the token is not revoked (same reason as above).
	if reserved, found := authz.FirstReservedScope(claims.Scope); found {
		if h.auditLog != nil {
			h.auditLog.Record(audit.EventTokenRenewalFailed, claims.Sub, claims.TaskId, claims.OrchId,
				fmt.Sprintf("token renewal refused for owner=%s | holds reserved permission %q jti=%s", claims.Sub, reserved, claims.Jti),
				audit.WithOutcome("denied"))
		}
		obs.Warn("RENEW", "hdl", "token renewal refused: reserved permission")
		problemdetails.WriteProblem(r.Context(), w, http.StatusForbidden, "forbidden", "admin and app permissions cannot be renewed", r.URL.Path)
		return
	}

	// A delegated token is not renewed (P0-7, D3). Renewal restarts the
	// clock, so a handed-on token that could renew would outlive the token
	// that made it. For longer work the giver delegates again. Refused before
	// Renew, so the token keeps working until its own end.
	if len(claims.DelegChain) > 0 {
		if h.auditLog != nil {
			h.auditLog.Record(audit.EventTokenRenewalFailed, claims.Sub, claims.TaskId, claims.OrchId,
				fmt.Sprintf("token renewal refused for owner=%s | delegated tokens cannot be renewed jti=%s", claims.Sub, claims.Jti),
				audit.WithOutcome("denied"))
		}
		obs.Warn("RENEW", "hdl", "token renewal refused: delegated token")
		problemdetails.WriteProblem(r.Context(), w, http.StatusForbidden, "forbidden", "delegated tokens cannot be renewed", r.URL.Path)
		return
	}

	// P0-2: renewal needs proof of the agent's key, else a copied token could
	// be kept alive by whoever copied it. An agent token without cnf was
	// issued before P0-2 and cannot prove anything, so it is not renewed
	// (D4); it works until its own end, then the agent registers again. Both
	// refusals come before Renew, so the token is not revoked. The session
	// checks (P0-3) run inside Renew, after this.
	if claims.Cnf == nil {
		if h.auditLog != nil {
			h.auditLog.Record(audit.EventTokenRenewalFailed, claims.Sub, claims.TaskId, claims.OrchId,
				fmt.Sprintf("token renewal failed for agent=%s | token issued before key binding jti=%s", claims.Sub, claims.Jti),
				audit.WithOutcome("denied"))
		}
		obs.Warn("RENEW", "hdl", "token renewal refused: token issued before key binding")
		problemdetails.WriteProblem(r.Context(), w, http.StatusUnauthorized, "unauthorized", "token renewal failed", r.URL.Path)
		return
	}
	if err := requireKeyProof(w, r, h.keyProof, claims); err != nil {
		return
	}

	// ADR 034: the app's limit as it is now. Before Renew, so a refusal cancels
	// nothing: the token keeps working until its own end, and renews if the
	// operator raises the limit again before that. A limit lowered while Renew
	// waits to save (seconds at most) counts from the next renewal; checking again
	// after the save could leave the agent with no token at all.
	maxTTL, err := app.CurrentLimit(h.apps, claims.AppId, claims.Scope)
	if err != nil {
		h.refuseByAppLimit(w, r, claims, err)
		return
	}

	resp, err := h.tknSvc.Renew(tokenStr, maxTTL)
	// The token was canceled after ValMw checked it: another copy of this
	// renewal won, or a release or the operator was faster.
	var revoked *token.RevokedError
	if errors.As(err, &revoked) {
		var log authz.AuditRecorder
		if h.auditLog != nil {
			log = h.auditLog
		}
		authz.RefuseRevoked(w, r, log, revoked)
		return
	}
	if err != nil {
		notSaved := errors.Is(err, revoke.ErrNotSaved)
		if h.auditLog != nil {
			// A save failure wraps the store's own message (database name,
			// file path); operators read this entry through the audit route,
			// so it gets a fixed wording. The full error stays in the log.
			reason := err.Error()
			if notSaved {
				reason = "cancellation of the old token was not saved"
			}
			// sid marks where a session ended, for an operator following it.
			if errors.Is(err, token.ErrSessionLimitReached) {
				reason += " sid=" + claims.Sid
			}
			h.auditLog.Record(audit.EventTokenRenewalFailed, claims.Sub, claims.TaskId, claims.OrchId,
				fmt.Sprintf("token renewal failed for agent=%s | %s jti=%s", claims.Sub, reason, claims.Jti),
				audit.WithOutcome("denied"))
		}
		obs.Warn("RENEW", "hdl", "token renewal failed", "err="+err.Error())
		// The cancel of the old token could not be saved, so nothing was
		// changed and the caller's token is still valid: tell it to retry
		// rather than "failed", which reads as a dead token (P0-1).
		if notSaved {
			writeNotSaved(w, r)
			return
		}
		// The session has reached its end (P0-3): 403, not 401, because the
		// presented token is normally still valid. It was not revoked and works
		// until session_exp. One exception: if the session's last second passes
		// between Verify and Issue inside Renew, the token was revoked, but it
		// had already expired. The wording tells the agent what to do next (its
		// app issues a new launch token). A token with no session (issued before
		// P0-3) falls through to the generic 401 below, also not revoked.
		if errors.Is(err, token.ErrSessionLimitReached) {
			problemdetails.WriteProblem(r.Context(), w, http.StatusForbidden, "forbidden", "session limit reached; register again", r.URL.Path)
			return
		}
		problemdetails.WriteProblem(r.Context(), w, http.StatusUnauthorized, "unauthorized", "token renewal failed", r.URL.Path)
		return
	}

	if h.auditLog != nil {
		// sid lets the operator follow one agent session through its
		// renewals in the audit trail (P0-3). old_jti says which token was
		// replaced, so the renewals link up one by one back to token_issued
		// (P2-6). It comes last on purpose: scripts take the first "jti=" in a
		// detail, and that must stay the new token.
		h.auditLog.Record(audit.EventTokenRenewed, claims.Sub, claims.TaskId, claims.OrchId,
			fmt.Sprintf("token renewed for agent=%s new_jti=%s sid=%s old_jti=%s", claims.Sub, resp.Claims.Jti, resp.Claims.Sid, claims.Jti),
			audit.WithOutcome("success"))
	}

	rr := renewResp{
		AccessToken: resp.AccessToken,
		ExpiresIn:   resp.ExpiresIn,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(rr); err != nil {
		obs.Warn("RENEW", "hdl", "failed to encode response", "err="+err.Error())
	}
}

// refuseByAppLimit answers and records a refusal of [app.CurrentLimit]. The caller
// is not told what the limit is; the operator reads it in the entry.
func (h *RenewHdl) refuseByAppLimit(w http.ResponseWriter, r *http.Request, claims *token.TknClaims, reason error) {
	if h.auditLog != nil {
		h.auditLog.Record(audit.EventTokenRenewalFailed, claims.Sub, claims.TaskId, claims.OrchId,
			fmt.Sprintf("token renewal refused for agent=%s | %s%s", audit.Value(claims.Sub), reason, audit.OfApp(claims.AppId, claims.Jti)),
			audit.WithOutcome("denied"))
	}
	obs.Warn("RENEW", "hdl", "token renewal refused by the app's current record", "err="+reason.Error())
	switch {
	case errors.Is(reason, app.ErrAboveLimit):
		problemdetails.WriteProblem(r.Context(), w, http.StatusForbidden, "scope_violation", "the token's scope exceeds the app's current limit; register again", r.URL.Path)
	case errors.Is(reason, app.ErrRemoved):
		problemdetails.WriteProblem(r.Context(), w, http.StatusUnauthorized, "unauthorized", "token renewal failed", r.URL.Path)
	default:
		writeLimitNotChecked(w, r)
	}
}

// writeLimitNotChecked is the answer of renewal and delegation when the app could
// not be looked up. Nothing was issued or canceled, so 503 tells software to ask
// again. It needs a fresh key proof for that: the one it sent is used up.
func writeLimitNotChecked(w http.ResponseWriter, r *http.Request) {
	problemdetails.WriteProblem(r.Context(), w, http.StatusServiceUnavailable,
		"service_unavailable", app.ErrLimitNotChecked.Error()+"; retry", r.URL.Path)
}

// isAgentSub reports whether a token owner is an agent: a full AgentWrit
// agent id, spiffe://<domain>/agent/<orch>/<task>/<instance>. Operator
// tokens ("admin") and app tokens ("app:<id>") fail, as does any partial
// agent-looking id, so the renewal check fails closed (P0-4).
func isAgentSub(sub string) bool {
	_, _, _, err := identity.ParseSpiffeId(sub)
	return err == nil
}
