// SPDX-License-Identifier: LicenseRef-PolyForm-Internal-Use-1.0.0

package admin

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/devonartis/agentwrit/internal/audit"
	"github.com/devonartis/agentwrit/internal/authz"
	"github.com/devonartis/agentwrit/internal/obs"
	"github.com/devonartis/agentwrit/internal/problemdetails"
	"github.com/devonartis/agentwrit/internal/revoke"
	"github.com/devonartis/agentwrit/internal/store"
)

const hdlCmp = "AdminHdl"

// AdminHdl serves operator sign-in (POST /v1/admin/auth) and app launch-token
// creation (POST /v1/app/launch-tokens). Only apps create launch tokens, each
// held to the scope ceiling the operator set when registering the app,
// enforced in the handler via authz.ScopeIsSubset. That ceiling is the key
// security boundary between an app and the agents it invites. The operator's
// own launch-token route had no ceiling and was removed (RM-ADMIN-LT, TD-013).
type AdminHdl struct {
	adminSvc    *AdminSvc
	valMw       *authz.ValMw
	revSvc      *revoke.RevSvc
	auditLog    *audit.AuditLog
	rateLimiter *authz.RateLimiter
	store       *store.SqlStore // for app ceiling lookups
}

// NewAdminHdl creates a new admin handler. The valMw is used to protect
// the launch-token creation endpoint with Bearer token authentication.
// A rate limiter is applied to the admin auth endpoint to prevent brute
// force attacks. The auditLog parameter may be nil to disable audit
// recording. The revSvc parameter may be nil if revocation is not needed.
// The st parameter provides app record access for scope ceiling
// enforcement when app-authenticated callers create launch tokens.
func NewAdminHdl(adminSvc *AdminSvc, valMw *authz.ValMw, auditLog *audit.AuditLog, revSvc *revoke.RevSvc, st *store.SqlStore) *AdminHdl {
	return &AdminHdl{
		adminSvc:    adminSvc,
		valMw:       valMw,
		revSvc:      revSvc,
		auditLog:    auditLog,
		rateLimiter: authz.NewRateLimiter(5, 10), // 5 req/s, burst 10
		store:       st,
	}
}

// RegisterRoutes registers the admin HTTP routes on the given [http.ServeMux].
// This method should be called once during broker startup.
func (h *AdminHdl) RegisterRoutes(mux *http.ServeMux) {
	mux.Handle("POST /v1/admin/auth",
		h.rateLimiter.Wrap(http.HandlerFunc(h.handleAuth)))
	// Only apps create launch tokens. There is deliberately no operator route
	// (POST /v1/admin/launch-tokens was removed, RM-ADMIN-LT): it skipped every
	// app's scope ceiling (TD-013). The operator token keeps
	// admin:launch-tokens:* (spec D3): despite its name it now guards only the
	// app-management routes (see app.AppHdl, TD-009).
	mux.Handle("POST /v1/app/launch-tokens",
		h.valMw.Wrap(h.valMw.RequireScope("app:launch-tokens:*",
			http.HandlerFunc(h.handleCreateLaunchToken))))
}

// authReq is the JSON body for POST /v1/admin/auth.
type authReq struct {
	Secret string `json:"secret"`
}

// legacyAuthReq detects the old {"client_id","client_secret"} shape so we
// can return a helpful migration error.
type legacyAuthReq struct {
	ClientID     string `json:"client_id"`
	ClientSecret string `json:"client_secret"`
}

// authResp is the JSON body for a successful POST /v1/admin/auth response.
type authResp struct {
	AccessToken string `json:"access_token"`
	ExpiresIn   int    `json:"expires_in"`
	TokenType   string `json:"token_type"`
}

// maxBodyBytes is the maximum allowed request body size (1 MB).
const maxBodyBytes int64 = 1 << 20

// handleAuth — POST /v1/admin/auth. The operator authenticates with the
// shared admin secret to get a short-lived JWT. Supports legacy detection
// for the old client_id/client_secret shape so callers get a helpful error
// instead of a cryptic auth failure.
func (h *AdminHdl) handleAuth(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxBodyBytes)

	// Read body once so we can try both shapes.
	raw, err := io.ReadAll(r.Body)
	if err != nil {
		problemdetails.WriteProblem(r.Context(), w, http.StatusBadRequest, "invalid_request", "malformed JSON body", r.URL.Path)
		return
	}

	// Detect legacy {"client_id","client_secret"} shape.
	var legacy legacyAuthReq
	if json.Unmarshal(raw, &legacy) == nil && (legacy.ClientID != "" || legacy.ClientSecret != "") {
		problemdetails.WriteProblem(r.Context(), w, http.StatusBadRequest, "invalid_request",
			`Admin auth format changed. Use {"secret": "..."} instead of client_id/client_secret`, r.URL.Path)
		return
	}

	var req authReq
	if err := json.Unmarshal(raw, &req); err != nil {
		problemdetails.WriteProblem(r.Context(), w, http.StatusBadRequest, "invalid_request", "malformed JSON body", r.URL.Path)
		return
	}

	if req.Secret == "" {
		problemdetails.WriteProblem(r.Context(), w, http.StatusBadRequest, "invalid_request", "secret is required", r.URL.Path)
		return
	}

	issueResp, err := h.adminSvc.Authenticate(req.Secret)
	if err != nil {
		obs.Warn(mod, hdlCmp, "auth failed")
		problemdetails.WriteProblem(r.Context(), w, http.StatusUnauthorized, "unauthorized", "invalid credentials", r.URL.Path)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(authResp{
		AccessToken: issueResp.AccessToken,
		ExpiresIn:   issueResp.ExpiresIn,
		TokenType:   "Bearer",
	}); err != nil {
		obs.Warn(mod, hdlCmp, "failed to encode auth response", "err="+err.Error())
	}
}

// handleCreateLaunchToken — POST /v1/app/launch-tokens. Called by: a
// registered app (token subject "app:<id>", scope app:launch-tokens:*) to
// invite one of its own agents. The route's RequireScope also checks the caller
// kind (P0-6), so the operator and agents never reach this handler. Every
// launch token is held to the calling app's scope ceiling; a request beyond it
// is refused and audited. The operator's own route (POST
// /v1/admin/launch-tokens) skipped that ceiling and was removed (RM-ADMIN-LT,
// settles TD-013): the operator registers an app and the app invites agents.
func (h *AdminHdl) handleCreateLaunchToken(w http.ResponseWriter, r *http.Request) {
	claims := authz.ClaimsFromContext(r.Context())
	if claims == nil {
		problemdetails.WriteProblem(r.Context(), w, http.StatusUnauthorized, "unauthorized", "missing authentication", r.URL.Path)
		return
	}

	// Only an app creates launch tokens (RM-ADMIN-LT). RequireScope's caller-kind
	// lock already turns away everyone else on the one route that mounts this
	// handler; this check states the rule here too, so the handler never issues
	// a launch token to a non-app caller even if it is mounted elsewhere.
	if !strings.HasPrefix(claims.Sub, "app:") {
		h.auditCallerDenied(claims.Sub, "not an app")
		problemdetails.WriteProblem(r.Context(), w, http.StatusForbidden, "forbidden",
			"launch tokens can only be created by an app", r.URL.Path)
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, maxBodyBytes)
	var req CreateLaunchTokenReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.auditCallerDenied(claims.Sub, "malformed JSON body")
		problemdetails.WriteProblem(r.Context(), w, http.StatusBadRequest, "invalid_request", "malformed JSON body", r.URL.Path)
		return
	}

	// No launch token may carry an operator (admin:) or app (app:) permission,
	// whoever asks (P0-6): an agent registered with one could act as the
	// operator or as an app. Checked for every caller, before the app ceiling,
	// so an app stored before P0-6 with such a permission in its limit is
	// refused at use rather than rewritten (D3).
	if reserved, found := authz.FirstReservedScope(req.AllowedScope); found {
		if h.auditLog != nil {
			h.auditLog.Record(audit.EventLaunchTokenDenied, claims.Sub, "", "",
				fmt.Sprintf("launch token denied for agent=%s by=%s reason=reserved permission %q",
					audit.Value(req.AgentName), audit.Value(claims.Sub), reserved),
				audit.WithOutcome("denied"))
		}
		problemdetails.WriteProblem(r.Context(), w, http.StatusForbidden, "forbidden",
			"admin and app permissions cannot be given to agents", r.URL.Path)
		return
	}

	// Every caller is an app (checked above), so the app's limit is always
	// checked: there is no unchecked path left. A subject that names no stored
	// app is refused here.
	appID := strings.TrimPrefix(claims.Sub, "app:")
	appRec, err := h.store.GetAppByID(appID)
	if err != nil {
		// The caller gets one answer for both; the operator needs to tell a missing
		// app from a database that did not answer.
		reason := "app not found"
		if !errors.Is(err, store.ErrAppNotFound) {
			reason = "app could not be looked up"
		}
		h.auditCallerDenied(claims.Sub, reason)
		problemdetails.WriteProblem(r.Context(), w, http.StatusForbidden, "forbidden", "app not found", r.URL.Path)
		return
	}
	// The lookup also returns removed apps. Removal revokes the app's token,
	// but a token from before the upgrade that added that may still be live.
	if appRec.Status != "active" {
		h.auditCallerDenied(claims.Sub, "app removed")
		problemdetails.WriteProblem(r.Context(), w, http.StatusForbidden, "forbidden", "app has been removed", r.URL.Path)
		return
	}
	if !authz.ScopeIsSubset(req.AllowedScope, appRec.ScopeCeiling) {
		if h.auditLog != nil {
			h.auditLog.Record(audit.EventScopeCeilingExceeded, claims.Sub, "", "",
				fmt.Sprintf("app=%s requested=%s ceiling=%s",
					audit.Value(appID), audit.Values(req.AllowedScope, " "), audit.Values(appRec.ScopeCeiling, " ")),
				audit.WithOutcome("denied"))
		}
		problemdetails.WriteProblem(r.Context(), w, http.StatusForbidden, "forbidden",
			fmt.Sprintf("requested scopes exceed app ceiling; allowed: %v", appRec.ScopeCeiling),
			r.URL.Path)
		return
	}

	// The app's token_ttl comes from the record just read, so a lowered limit
	// applies to the next launch token (NEW-APP-N1).
	resp, err := h.adminSvc.CreateLaunchToken(req, claims.Sub, appID, appRec.TokenTTL)
	if err != nil {
		if h.auditLog != nil {
			h.auditLog.Record(audit.EventLaunchTokenDenied, claims.Sub, "", "",
				fmt.Sprintf("launch token denied for agent=%s by=%s reason=%s",
					audit.Value(req.AgentName), audit.Value(claims.Sub), err.Error()),
				audit.WithOutcome("denied"))
		}
		switch {
		case errors.Is(err, ErrAgentNameEmpty):
			problemdetails.WriteProblem(r.Context(), w, http.StatusBadRequest, "invalid_request", "agent_name is required", r.URL.Path)
		case errors.Is(err, ErrLaunchTokenNames):
			problemdetails.WriteProblem(r.Context(), w, http.StatusBadRequest, "invalid_request", err.Error(), r.URL.Path)
		case errors.Is(err, ErrScopeEmpty):
			problemdetails.WriteProblem(r.Context(), w, http.StatusBadRequest, "invalid_request", "allowed_scope must not be empty", r.URL.Path)
		// P3-2: a launch token that would live longer than 30 seconds, or be
		// reusable, is refused, not capped (owner decision, 16 Dec). The
		// launch_token_denied entry above records the reason for the operator.
		case errors.Is(err, ErrLaunchTokenTTL), errors.Is(err, ErrLaunchTokenReusable),
			errors.Is(err, ErrLaunchTokenMaxTTL), errors.Is(err, ErrAppTokenTTLNotSet):
			problemdetails.WriteProblem(r.Context(), w, http.StatusBadRequest, "invalid_request", err.Error(), r.URL.Path)
		default:
			obs.Fail(mod, hdlCmp, "launch token creation failed", "err="+err.Error())
			problemdetails.WriteProblem(r.Context(), w, http.StatusInternalServerError, "internal_error", "failed to create launch token", r.URL.Path)
		}
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	if err := json.NewEncoder(w).Encode(resp); err != nil {
		obs.Warn(mod, hdlCmp, "failed to encode launch token response", "err="+err.Error())
	}
}

// auditCallerDenied records launch_token_denied for a refusal that is about the
// caller or its request as a whole. Refusals about one agent name that agent and
// are written where they happen. reason is the broker's own text.
func (h *AdminHdl) auditCallerDenied(caller, reason string) {
	if h.auditLog == nil {
		return
	}
	h.auditLog.Record(audit.EventLaunchTokenDenied, caller, "", "",
		fmt.Sprintf("launch token denied for caller=%s reason=%s", audit.Value(caller), reason),
		audit.WithOutcome("denied"))
}
