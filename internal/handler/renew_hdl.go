// SPDX-License-Identifier: LicenseRef-PolyForm-Internal-Use-1.0.0

package handler

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"

	"github.com/devonartis/agentwrit/internal/audit"
	"github.com/devonartis/agentwrit/internal/authz"
	"github.com/devonartis/agentwrit/internal/obs"
	"github.com/devonartis/agentwrit/internal/problemdetails"
	"github.com/devonartis/agentwrit/internal/revoke"
	"github.com/devonartis/agentwrit/internal/token"
)

// RenewHdl handles POST /v1/token/renew — lets an agent extend its session
// when a task takes longer than expected. The old token is revoked and a new
// one issued with the same scopes and original TTL (not DefaultTTL — that
// would be a privilege escalation, see SEC-A1). Must be wrapped with ValMw.
type RenewHdl struct {
	tknSvc   *token.TknSvc
	auditLog *audit.AuditLog
}

// NewRenewHdl creates a new token renewal handler. The auditLog parameter
// may be nil to disable audit recording.
func NewRenewHdl(tknSvc *token.TknSvc, auditLog *audit.AuditLog) *RenewHdl {
	return &RenewHdl{tknSvc: tknSvc, auditLog: auditLog}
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
		problemdetails.WriteProblem(r.Context(), w, http.StatusUnauthorized, "unauthorized", "missing Bearer token", r.URL.Path)
		return
	}

	// Extract claims from context (set by ValMw) for audit trail
	claims := authz.ClaimsFromContext(r.Context())

	resp, err := h.tknSvc.Renew(tokenStr)
	if err != nil {
		notSaved := errors.Is(err, revoke.ErrNotSaved)
		if h.auditLog != nil && claims != nil {
			// A save failure wraps the store's own message (database name,
			// file path); operators read this entry through the audit route,
			// so it gets a fixed wording. The full error stays in the log.
			reason := err.Error()
			if notSaved {
				reason = "cancellation of the old token was not saved"
			}
			h.auditLog.Record(audit.EventTokenRenewalFailed, claims.Sub, claims.TaskId, claims.OrchId,
				fmt.Sprintf("token renewal failed for agent=%s: %s", claims.Sub, reason),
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
		problemdetails.WriteProblem(r.Context(), w, http.StatusUnauthorized, "unauthorized", "token renewal failed", r.URL.Path)
		return
	}

	if h.auditLog != nil && claims != nil {
		h.auditLog.Record(audit.EventTokenRenewed, claims.Sub, claims.TaskId, claims.OrchId,
			fmt.Sprintf("token renewed for agent=%s new_jti=%s", claims.Sub, resp.Claims.Jti),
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
