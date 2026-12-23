// SPDX-License-Identifier: LicenseRef-PolyForm-Internal-Use-1.0.0

package handler

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/devonartis/agentwrit/internal/audit"
	"github.com/devonartis/agentwrit/internal/authz"
	"github.com/devonartis/agentwrit/internal/obs"
	"github.com/devonartis/agentwrit/internal/problemdetails"
	"github.com/devonartis/agentwrit/internal/revoke"
	"github.com/devonartis/agentwrit/internal/store"
)

// appLookup finds an app by its ID; [store.SqlStore] satisfies it. Removed apps
// are found too: their record is kept.
type appLookup interface {
	GetAppByID(appID string) (*store.AppRecord, error)
}

// RevokeHdl handles POST /v1/revoke — the admin's kill switch. Supports four
// revocation levels: "token" (one JTI), "agent" (all tokens for a subject),
// "task" (all tokens of one app's agents on a task and all access that passed
// through them; app_id names the app), "chain" (a root agent's own token and
// every token handed down from it). This is how operators contain a compromised agent or cancel a
// runaway task. Requires admin:revoke:* scope.
type RevokeHdl struct {
	revSvc   *revoke.RevSvc
	auditLog *audit.AuditLog
	apps     appLookup
}

// NewRevokeHdl creates a new revocation handler. The auditLog parameter
// may be nil to disable audit recording.
func NewRevokeHdl(revSvc *revoke.RevSvc, auditLog *audit.AuditLog, apps appLookup) *RevokeHdl {
	return &RevokeHdl{revSvc: revSvc, auditLog: auditLog, apps: apps}
}

// AppID is for level task only, where it is required (ADR 031): apps pick their
// own task names, so the name alone does not say whose task it is.
type revokeReq struct {
	Level  string `json:"level"`
	Target string `json:"target"`
	AppID  string `json:"app_id"`
}

type revokeResp struct {
	Revoked bool   `json:"revoked"`
	Level   string `json:"level"`
	Target  string `json:"target"`
	AppID   string `json:"app_id,omitempty"`
	Count   int    `json:"count"`
}

func (h *RevokeHdl) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	claims := authz.ClaimsFromContext(r.Context())
	if claims == nil {
		problemdetails.WriteProblem(r.Context(), w, http.StatusUnauthorized, "unauthorized", "missing authentication", r.URL.Path)
		return
	}

	var req revokeReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		problemdetails.WriteProblem(r.Context(), w, http.StatusBadRequest, "invalid_request", "malformed JSON body", r.URL.Path)
		return
	}

	if req.Level == "" || req.Target == "" {
		problemdetails.WriteProblem(r.Context(), w, http.StatusBadRequest, "invalid_request", "level and target are required", r.URL.Path)
		return
	}

	// Loud on purpose: a script from before app_id existed must not believe that
	// its cancel worked, and app_id on another level must not look as if it had
	// narrowed anything.
	isTask := req.Level == "task"
	if isTask && req.AppID == "" {
		problemdetails.WriteProblem(r.Context(), w, http.StatusBadRequest, "invalid_request",
			"app_id is required for level task: name the app whose task to revoke", r.URL.Path)
		return
	}
	if !isTask && req.AppID != "" {
		problemdetails.WriteProblem(r.Context(), w, http.StatusBadRequest, "invalid_request",
			"app_id is only for level task; remove it to revoke at this level", r.URL.Path)
		return
	}

	var count int
	var err error
	if isTask {
		// The app's agents are stopped before the lookup, which waits its turn at
		// the database. A mistyped app would otherwise answer "revoked" and stop
		// nobody. Only a clear "no such app" refuses: when the lookup itself
		// fails, the emergency cancel goes ahead.
		h.revSvc.HoldTask(req.AppID, req.Target)
		if _, lookupErr := h.apps.GetAppByID(req.AppID); errors.Is(lookupErr, store.ErrAppNotFound) {
			problemdetails.WriteProblem(r.Context(), w, http.StatusNotFound, "not_found", "app not found; nothing was revoked", r.URL.Path)
			return
		} else if lookupErr != nil {
			obs.Warn("REVOKE", "hdl", "app not checked, task revoked anyway", "app_id="+audit.Value(req.AppID), "err="+lookupErr.Error())
		}
		count, err = h.revSvc.RevokeTask(req.AppID, req.Target)
	} else {
		count, err = h.revSvc.Revoke(req.Level, req.Target)
	}
	if err != nil {
		switch {
		case errors.Is(err, revoke.ErrInvalidLevel):
			problemdetails.WriteProblem(r.Context(), w, http.StatusBadRequest, "invalid_request", "invalid revocation level: "+req.Level, r.URL.Path)
		case errors.Is(err, revoke.ErrMissingTarget):
			problemdetails.WriteProblem(r.Context(), w, http.StatusBadRequest, "invalid_request", "missing target", r.URL.Path)
		case errors.Is(err, revoke.ErrNotSaved):
			// Blocked in memory but not saved: say so, record no success entry.
			writeNotSaved(w, r)
		default:
			problemdetails.WriteProblem(r.Context(), w, http.StatusInternalServerError, "internal_error", "revocation failed", r.URL.Path)
		}
		return
	}

	// Audit
	if h.auditLog != nil {
		detail := "revoked at level=" + audit.Value(req.Level) + " target=" + audit.Value(req.Target)
		if isTask {
			detail += " app_id=" + audit.Value(req.AppID)
		}
		h.auditLog.Record(audit.EventTokenRevoked, req.Target, "", "", detail, audit.WithOutcome("success"))
	}
	obs.TokensRevokedTotal.WithLabelValues(req.Level).Inc()

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(revokeResp{
		Revoked: true,
		Level:   req.Level,
		Target:  req.Target,
		AppID:   req.AppID,
		Count:   count,
	}); err != nil {
		obs.Warn("REVOKE", "hdl", "failed to encode response", "err="+err.Error())
	}
}

// writeNotSaved is the one answer for a cancellation that could not be saved,
// shared by the cancel, release and renew routes so all three say the same
// thing. 503 tells software to retry; the wording is deliberately free of
// anything from the store's own error (file paths, database names), which
// stays in the broker log (P0-1).
func writeNotSaved(w http.ResponseWriter, r *http.Request) {
	problemdetails.WriteProblem(r.Context(), w, http.StatusServiceUnavailable,
		"service_unavailable", "cancellation was not saved; retry", r.URL.Path)
}
