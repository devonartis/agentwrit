// SPDX-License-Identifier: LicenseRef-PolyForm-Internal-Use-1.0.0

// Package admin handles operator sign-in with the admin secret and the
// launch-token store. The operator is the human or automation that
// bootstraps the system: they register apps (package app) and have oversight
// over revocation and audit. The operator does not create launch tokens; that
// route was removed because it skipped every app's ceiling (RM-ADMIN-LT,
// TD-013).
//
// Launch tokens are how agents get their first credential. A registered app
// creates one, inside the scope ceiling the operator set for it, with a max
// TTL. The agent presents this token during registration to receive
// its short-lived JWT. The launch token is the trust anchor — it defines
// the upper bound of what the agent can do.
package admin

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"time"

	"github.com/devonartis/agentwrit/internal/audit"
	"github.com/devonartis/agentwrit/internal/obs"
	"github.com/devonartis/agentwrit/internal/store"
	"github.com/devonartis/agentwrit/internal/token"
	"github.com/spiffe/go-spiffe/v2/spiffeid"
	"golang.org/x/crypto/bcrypt"
)

const (
	mod = "ADMIN"
	cmp = "AdminSvc"

	adminSub        = "admin"
	defaultMaxTTL   = 300
	defaultTokenTTL = 30
	// maxLaunchTokenTTL is the longest a launch token may live, in seconds.
	// The blueprint (v1.4, conformance row A3) asks for 30 seconds; before
	// P3-2 an app could ask for any lifetime (a year was proven on 16 Dec).
	maxLaunchTokenTTL = 30

	launchTokenBytes = 32
)

// adminScope is the fixed set of scopes granted to an admin JWT.
var adminScope = []string{
	"admin:launch-tokens:*",
	"admin:revoke:*",
	"admin:audit:*",
}

// maxNameLen bounds orch_id and task_id: both go into the agent ID, every token
// and every audit line, and SPIFFE IDs are limited to 2048 bytes.
const maxNameLen = 128

// Sentinel errors returned by admin operations.
var (
	ErrInvalidSecret  = errors.New("invalid client secret")
	ErrAgentNameEmpty = errors.New("agent_name is required")
	// ErrLaunchTokenNames refuses a launch token without usable task names; they
	// become segments of the agent ID, so a bad one must fail here, not after the
	// agent has used the token up.
	ErrLaunchTokenNames = errors.New("orch_id and task_id are required: 1 to 128 letters, digits, dot, dash or underscore")
	ErrScopeEmpty       = errors.New("allowed_scope must not be empty")

	// ErrLaunchTokenTTL and ErrLaunchTokenReusable refuse a launch token that
	// would outlive 30 seconds or work more than once (P3-2). The owner chose
	// to refuse (400) rather than cap silently, so an app learns its request
	// was wrong. AdminHdl sends the message text to the app as the 400 detail.
	ErrLaunchTokenTTL      = errors.New("ttl must be between 1 and 30 seconds")
	ErrLaunchTokenReusable = errors.New("launch tokens are single use; single_use:false is not allowed")

	// ErrLaunchTokenMaxTTL and ErrAppTokenTTLNotSet refuse a launch token whose
	// agent token could outlast the app's token_ttl (NEW-APP-N1; owner decision
	// 16 Dec: refuse, never cap). AdminHdl sends the message as the 400 detail;
	// the first is wrapped with the app's number, which the app already knows
	// from its sign-in expires_in.
	ErrLaunchTokenMaxTTL = errors.New("max_ttl must be between 1 and")
	ErrAppTokenTTLNotSet = errors.New("this app has no token lifetime set; the operator must set token_ttl")
)

// CreateLaunchTokenReq is the JSON request body for
// POST /v1/app/launch-tokens. AgentName, OrchID, TaskID and AllowedScope are
// required;
// all other fields have sensible defaults.
//
// TTL and SingleUse are pointers so an omitted field (nil, meaning the
// default: 30 seconds, single use) can be told apart from an explicit value.
// Since P3-2 an explicit ttl of 0 or less is refused like one above 30, and
// single_use can only be true; the field stays so existing clients that send
// "single_use": true keep working. MaxTTL is a pointer for the same reason
// (NEW-APP-N1): omitted is cut to the app's limit, an explicit 0 is refused.
type CreateLaunchTokenReq struct {
	AgentName    string   `json:"agent_name"`
	OrchID       string   `json:"orch_id"`
	TaskID       string   `json:"task_id"`
	AllowedScope []string `json:"allowed_scope"`
	MaxTTL       *int     `json:"max_ttl"`
	SingleUse    *bool    `json:"single_use"`
	TTL          *int     `json:"ttl"`
}

// CreateLaunchTokenResp is the JSON response returned on successful
// launch token creation.
type CreateLaunchTokenResp struct {
	LaunchToken string            `json:"launch_token"`
	ExpiresAt   string            `json:"expires_at"`
	Policy      LaunchTokenPolicy `json:"policy"`
}

// LaunchTokenPolicy describes the scope ceiling and TTL cap bound to a
// launch token. Agents registering with this token cannot exceed these
// constraints.
type LaunchTokenPolicy struct {
	AllowedScope []string `json:"allowed_scope"`
	MaxTTL       int      `json:"max_ttl"`
}

// AdminSvc handles admin auth (shared secret → short-lived JWT) and launch
// token lifecycle (create, validate, consume). Launch tokens are stored in
// SqlStore so the identity service can look them up during agent registration
// without depending on this package.
type AdminSvc struct {
	adminSecretHash []byte
	tknSvc          *token.TknSvc
	store           *store.SqlStore
	auditLog        *audit.AuditLog
	audience        string
	tokenTTL        int // seconds — admin JWT lifetime, from cfg.AdminTokenTTL (TD-010)
}

// NewAdminSvc creates a new admin service. The adminSecretHash is the
// bcrypt hash of the admin secret, derived at config load time. The
// auditLog parameter may be nil to disable audit recording. The audience
// is populated into all issued tokens. tokenTTL is the admin JWT lifetime
// in seconds, sourced from cfg.AdminTokenTTL — operators tune this via
// AA_ADMIN_TOKEN_TTL (default 300s / 5 min). Previously hardcoded (TD-010).
func NewAdminSvc(adminSecretHash string, tknSvc *token.TknSvc, st *store.SqlStore, al *audit.AuditLog, audience string, tokenTTL int) *AdminSvc {
	return &AdminSvc{
		adminSecretHash: []byte(adminSecretHash),
		tknSvc:          tknSvc,
		store:           st,
		auditLog:        al,
		audience:        audience,
		tokenTTL:        tokenTTL,
	}
}

// audienceSlice returns the audience as a single-element slice, or nil
// when no audience is configured.
func (s *AdminSvc) audienceSlice() []string {
	if s.audience == "" {
		return nil
	}
	return []string{s.audience}
}

// Authenticate validates the admin secret against the stored bcrypt hash
// and issues a short-lived admin JWT with the full admin scope set.
// It returns [ErrInvalidSecret] on mismatch.
func (s *AdminSvc) Authenticate(secret string) (*token.IssueResp, error) {
	if err := bcrypt.CompareHashAndPassword(s.adminSecretHash, []byte(secret)); err != nil {
		obs.AdminAuthTotal.WithLabelValues("failure").Inc()
		obs.Warn(mod, cmp, "authentication failed")
		if s.auditLog != nil {
			s.auditLog.Record(audit.EventAdminAuthFailed, "", "", "",
				"failed admin authentication attempt",
				audit.WithOutcome("denied"))
		}
		return nil, ErrInvalidSecret
	}

	resp, err := s.tknSvc.Issue(token.IssueReq{
		Sub:   adminSub,
		Aud:   s.audienceSlice(),
		Scope: adminScope,
		TTL:   s.tokenTTL,
	})
	if err != nil {
		obs.Fail(mod, cmp, "failed to issue admin token", "err="+err.Error())
		return nil, fmt.Errorf("issue admin token: %w", err)
	}

	obs.AdminAuthTotal.WithLabelValues("success").Inc()
	obs.Ok(mod, cmp, "admin authenticated")
	if s.auditLog != nil {
		s.auditLog.Record(audit.EventAdminAuth, "", "", "",
			fmt.Sprintf("admin authenticated as %s", adminSub),
			audit.WithOutcome("success"))
	}

	return resp, nil
}

// CreateLaunchToken generates a launch token bound to a policy (scope
// ceiling, max TTL). Called only by AdminHdl.handleCreateLaunchToken
// for a registered app (the operator route and the dev seed launch token were
// removed, RM-ADMIN-LT). appID ties the token to the creating app so the full
// chain (App → Launch Token → Agent) is traceable in audit.
// Scope ceiling enforcement for app callers happens in the handler layer
// (AdminHdl.handleCreateLaunchToken), not here — this function trusts
// its callers to have already validated scopes.
//
// Every launch token lives 1 to 30 seconds (default 30) and is single use
// (P3-2, blueprint v1.4 A3). A request outside that is refused with
// ErrLaunchTokenTTL or ErrLaunchTokenReusable, ttl checked first, and nothing
// is stored.
//
// max_ttl, the agent token's own lifetime, may not exceed appTokenTTL, the
// app's stored token_ttl, which the handler reads on each request so that a
// lowered limit applies at once (NEW-APP-N1). Omitted means 300 cut to it.
// Registration does not check again: a launch token lives at most 30 s.
// TknSvc.Issue may still shorten the agent token (AA_MAX_TTL, session end).
// The app's limit is per token, not on how long an agent may keep renewing.
func (s *AdminSvc) CreateLaunchToken(req CreateLaunchTokenReq, createdBy, appID string, appTokenTTL int) (*CreateLaunchTokenResp, error) {
	if req.AgentName == "" {
		return nil, ErrAgentNameEmpty
	}
	if len(req.AllowedScope) == 0 {
		return nil, ErrScopeEmpty
	}
	for _, name := range []string{req.OrchID, req.TaskID} {
		if len(name) > maxNameLen || spiffeid.ValidatePathSegment(name) != nil {
			return nil, ErrLaunchTokenNames
		}
	}

	ttl := defaultTokenTTL
	if req.TTL != nil {
		if *req.TTL < 1 || *req.TTL > maxLaunchTokenTTL {
			return nil, ErrLaunchTokenTTL
		}
		ttl = *req.TTL
	}
	if req.SingleUse != nil && !*req.SingleUse {
		return nil, ErrLaunchTokenReusable
	}
	// Only a bad AA_APP_TOKEN_TTL can store 0 or less. Refuse, rather than read
	// it as "no limit".
	if appTokenTTL <= 0 {
		return nil, ErrAppTokenTTLNotSet
	}
	maxTTL := min(defaultMaxTTL, appTokenTTL)
	if req.MaxTTL != nil {
		if *req.MaxTTL < 1 || *req.MaxTTL > appTokenTTL {
			return nil, fmt.Errorf("%w %d seconds (the app's token_ttl)", ErrLaunchTokenMaxTTL, appTokenTTL)
		}
		maxTTL = *req.MaxTTL
	}

	tokenBytes := make([]byte, launchTokenBytes)
	if _, err := rand.Read(tokenBytes); err != nil {
		obs.Fail(mod, cmp, "failed to generate launch token", "err="+err.Error())
		return nil, fmt.Errorf("generate launch token: %w", err)
	}
	tokenStr := hex.EncodeToString(tokenBytes)

	now := time.Now().UTC()
	expiresAt := now.Add(time.Duration(ttl) * time.Second)

	rec := &store.LaunchTokenRecord{
		Token:        tokenStr,
		AgentName:    req.AgentName,
		OrchID:       req.OrchID,
		TaskID:       req.TaskID,
		AllowedScope: req.AllowedScope,
		MaxTTL:       maxTTL,
		SingleUse:    true,
		CreatedAt:    now,
		ExpiresAt:    expiresAt,
		CreatedBy:    createdBy,
		AppID:        appID,
	}

	if err := s.store.SaveLaunchToken(*rec); err != nil {
		obs.Fail(mod, cmp, "failed to save launch token", "err="+err.Error())
		return nil, fmt.Errorf("save launch token: %w", err)
	}

	obs.LaunchTokensCreatedTotal.Inc()
	obs.Ok(mod, cmp, "launch token created",
		"agent_name="+req.AgentName,
		"scope="+fmt.Sprintf("%v", req.AllowedScope),
	)
	if s.auditLog != nil {
		detail := fmt.Sprintf("launch token issued for agent=%s scope=%s max_ttl=%d created_by=%s",
			audit.Value(req.AgentName), audit.Values(req.AllowedScope, " "), maxTTL, audit.Value(createdBy))
		if appID != "" {
			detail += fmt.Sprintf(" app_id=%s", appID)
		}
		s.auditLog.Record(audit.EventLaunchTokenIssued, "", req.TaskID, req.OrchID,
			detail,
			audit.WithOutcome("success"))
	}

	return &CreateLaunchTokenResp{
		LaunchToken: tokenStr,
		ExpiresAt:   expiresAt.Format(time.RFC3339),
		Policy: LaunchTokenPolicy{
			AllowedScope: req.AllowedScope,
			MaxTTL:       maxTTL,
		},
	}, nil
}

// ValidateLaunchToken looks up a launch token and checks that it has not
// expired or been consumed. It does NOT consume the token; call
// [AdminSvc.ConsumeLaunchToken] after successful registration.
func (s *AdminSvc) ValidateLaunchToken(tokenStr string) (*store.LaunchTokenRecord, error) {
	return s.store.GetLaunchToken(tokenStr)
}

// ConsumeLaunchToken marks a launch token as consumed by setting its
// ConsumedAt timestamp. Returns [store.ErrTokenNotFound] if the token does
// not exist.
//
// Every launch token is consumed, whatever its stored SingleUse flag says
// (P3-2): before P3-2 this skipped tokens stored as multi-use, which left them
// valid after use. Agent registration does not call this method; it consumes
// through the store directly (identity.IdSvc.Register), with the same rule.
func (s *AdminSvc) ConsumeLaunchToken(tokenStr string) error {
	if _, err := s.store.GetLaunchToken(tokenStr); err != nil {
		return err
	}
	return s.store.ConsumeLaunchToken(tokenStr)
}
