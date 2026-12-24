// SPDX-License-Identifier: LicenseRef-PolyForm-Internal-Use-1.0.0

package handler

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/devonartis/agentwrit/internal/app"
	"github.com/devonartis/agentwrit/internal/authz"
	"github.com/devonartis/agentwrit/internal/deleg"
	"github.com/devonartis/agentwrit/internal/obs"
	"github.com/devonartis/agentwrit/internal/problemdetails"
)

// DelegHdl handles POST /v1/delegate — how an agent creates a sub-token for
// another agent with narrower scope. The delegating agent can only pass along
// permissions it already has (scope attenuation is enforced). The delegation
// chain is recorded in the token claims so the full provenance is visible:
// who delegated what to whom.
//
// P0-2: handing on a token bound to a key needs proof of that key, checked
// before the body is read, so a copied token cannot be used to mint new
// tokens. Tokens without cnf skip the proof (D4); operator and app tokens
// are then refused by DelegSvc as before (P0-6). The new token is bound to
// the receiving agent's key (DelegSvc). DelegHdl has no audit log; the
// checker records its own refusals.
type DelegHdl struct {
	delegSvc *deleg.DelegSvc
	keyProof KeyProof
}

// NewDelegHdl creates a new delegation handler. keyProof checks the proof
// of the agent's key (P0-2); nil refuses every bound token.
func NewDelegHdl(delegSvc *deleg.DelegSvc, keyProof KeyProof) *DelegHdl {
	return &DelegHdl{delegSvc: delegSvc, keyProof: keyProof}
}

func (h *DelegHdl) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	claims := authz.ClaimsFromContext(r.Context())
	if claims == nil {
		problemdetails.WriteProblem(r.Context(), w, http.StatusUnauthorized, "unauthorized", "missing authentication", r.URL.Path)
		return
	}

	if err := requireKeyProof(w, r, h.keyProof, claims); err != nil && !errors.Is(err, authz.ErrNoKeyBinding) {
		return
	}

	var req deleg.DelegReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		problemdetails.WriteProblem(r.Context(), w, http.StatusBadRequest, "invalid_request", "malformed JSON body", r.URL.Path)
		return
	}

	resp, err := h.delegSvc.Delegate(claims, req)
	if err != nil {
		switch {
		case errors.Is(err, deleg.ErrDelegatorNotAgent):
			// Operator and app tokens cannot delegate (P0-6, D1).
			problemdetails.WriteProblem(r.Context(), w, http.StatusForbidden, "forbidden", "only agents can delegate", r.URL.Path)
		case errors.Is(err, deleg.ErrDelegateInChain):
			// Not to itself, not back along the chain (P0-7, D2).
			problemdetails.WriteProblem(r.Context(), w, http.StatusForbidden, "forbidden", deleg.ErrDelegateInChain.Error(), r.URL.Path)
		case errors.Is(err, deleg.ErrDelegateRevoked):
			// The receiver, its task or the giver's own access is canceled
			// (ADR 033). Only reached for an agent of the caller's own app.
			problemdetails.WriteProblem(r.Context(), w, http.StatusForbidden, "forbidden", deleg.ErrDelegateRevoked.Error(), r.URL.Path)
		case errors.Is(err, deleg.ErrDelegatorExpired):
			// The giver has no time left to hand on (P0-7).
			problemdetails.WriteProblem(r.Context(), w, http.StatusForbidden, "forbidden", deleg.ErrDelegatorExpired.Error(), r.URL.Path)
		case errors.Is(err, deleg.ErrScopeViolation), errors.Is(err, deleg.ErrReservedScope), errors.Is(err, deleg.ErrAppLimit):
			problemdetails.WriteProblem(r.Context(), w, http.StatusForbidden, "scope_violation", err.Error(), r.URL.Path)
		case errors.Is(err, deleg.ErrDepthExceeded):
			problemdetails.WriteProblem(r.Context(), w, http.StatusForbidden, "scope_violation", "delegation depth limit exceeded", r.URL.Path)
		case errors.Is(err, deleg.ErrDelegateNotFound):
			problemdetails.WriteProblem(r.Context(), w, http.StatusNotFound, "not_found", "delegate agent not found", r.URL.Path)
		case errors.Is(err, app.ErrLimitNotChecked):
			writeLimitNotChecked(w, r)
		default:
			problemdetails.WriteProblem(r.Context(), w, http.StatusInternalServerError, "internal_error", "delegation failed", r.URL.Path)
		}
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(resp); err != nil {
		obs.Warn("DELEG", "hdl", "failed to encode response", "err="+err.Error())
	}
}
