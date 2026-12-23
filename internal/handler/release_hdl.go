// SPDX-License-Identifier: LicenseRef-PolyForm-Internal-Use-1.0.0

package handler

import (
	"errors"
	"net/http"

	"github.com/devonartis/agentwrit/internal/audit"
	"github.com/devonartis/agentwrit/internal/authz"
	"github.com/devonartis/agentwrit/internal/obs"
	"github.com/devonartis/agentwrit/internal/problemdetails"
	"github.com/devonartis/agentwrit/internal/revoke"
	"github.com/devonartis/agentwrit/internal/token"
)

// ReleaseHdl handles POST /v1/token/release. An authenticated agent
// presents its Bearer token and the handler revokes the token's JTI,
// effectively surrendering the credential. This is a self-revocation —
// no admin scope required.
//
// P0-2: releasing an agent token bound to a key needs proof of that key, so
// a copied token cannot be used to cancel the real agent's work. Tokens
// without cnf (operator, app, and agent tokens issued before P0-2) are
// released as before (D4).
type ReleaseHdl struct {
	revSvc   *revoke.RevSvc
	auditLog *audit.AuditLog
	keyProof KeyProof
}

// NewReleaseHdl creates a new token release handler. keyProof checks the
// proof of the agent's key (P0-2); nil refuses every bound token.
func NewReleaseHdl(revSvc *revoke.RevSvc, auditLog *audit.AuditLog, keyProof KeyProof) *ReleaseHdl {
	return &ReleaseHdl{revSvc: revSvc, auditLog: auditLog, keyProof: keyProof}
}

func (h *ReleaseHdl) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	claims := authz.ClaimsFromContext(r.Context())
	if claims == nil {
		problemdetails.WriteProblem(r.Context(), w, http.StatusUnauthorized, "unauthorized", "missing authentication", r.URL.Path)
		return
	}

	if err := requireKeyProof(w, r, h.keyProof, claims); err != nil && !errors.Is(err, authz.ErrNoKeyBinding) {
		return
	}

	// Revoke own token by JTI. Idempotent — re-revoking is a no-op. The save
	// happens first: if it fails the token stays valid and the agent is told
	// to retry (503), instead of being told "done" for a release that a
	// restart would undo (P0-1). No success entry or metric on that path.
	// A token that was already canceled is only done once this save worked too:
	// see RevokeByJTI for why the error can be both.
	err := h.revSvc.RevokeByJTI(claims.Jti)
	if err != nil && (errors.Is(err, revoke.ErrNotSaved) || !errors.Is(err, token.ErrTokenRevoked)) {
		obs.Warn("RELEASE", "hdl", "release not saved", "jti="+claims.Jti, "err="+err.Error())
		writeNotSaved(w, r)
		return
	}

	if h.auditLog != nil {
		h.auditLog.Record(audit.EventTokenReleased, claims.Sub, claims.TaskId, claims.OrchId,
			"token released | jti="+claims.Jti,
			audit.WithOutcome("success"))
	}
	obs.TokensRevokedTotal.WithLabelValues("release").Inc()

	w.WriteHeader(http.StatusNoContent)
}
