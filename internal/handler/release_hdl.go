// SPDX-License-Identifier: LicenseRef-PolyForm-Internal-Use-1.0.0

package handler

import (
	"net/http"

	"github.com/devonartis/agentwrit/internal/audit"
	"github.com/devonartis/agentwrit/internal/authz"
	"github.com/devonartis/agentwrit/internal/obs"
	"github.com/devonartis/agentwrit/internal/problemdetails"
	"github.com/devonartis/agentwrit/internal/revoke"
)

// ReleaseHdl handles POST /v1/token/release. An authenticated agent
// presents its Bearer token and the handler revokes the token's JTI,
// effectively surrendering the credential. This is a self-revocation —
// no admin scope required.
type ReleaseHdl struct {
	revSvc   *revoke.RevSvc
	auditLog *audit.AuditLog
}

// NewReleaseHdl creates a new token release handler.
func NewReleaseHdl(revSvc *revoke.RevSvc, auditLog *audit.AuditLog) *ReleaseHdl {
	return &ReleaseHdl{revSvc: revSvc, auditLog: auditLog}
}

func (h *ReleaseHdl) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	claims := authz.ClaimsFromContext(r.Context())
	if claims == nil {
		problemdetails.WriteProblem(r.Context(), w, http.StatusUnauthorized, "unauthorized", "missing authentication", r.URL.Path)
		return
	}

	// Revoke own token by JTI. Idempotent — re-revoking is a no-op. The save
	// happens first: if it fails the token stays valid and the agent is told
	// to retry (503), instead of being told "done" for a release that a
	// restart would undo (P0-1). No success entry or metric on that path.
	if err := h.revSvc.RevokeByJTI(claims.Jti); err != nil {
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
