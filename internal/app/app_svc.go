// SPDX-License-Identifier: LicenseRef-PolyForm-Internal-Use-1.0.0

// Package app manages the app credential lifecycle. Apps are software that
// manage agents — an orchestrator, a CI pipeline, a SaaS backend. Admin
// registers the app, giving it a scope ceiling (the maximum permissions it
// can delegate). The app then authenticates independently with its own
// client_id/secret and creates launch tokens for its agents, constrained
// by that ceiling. This is the production path for getting agents credentialed.
package app

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"

	"github.com/devonartis/agentwrit/internal/audit"
	"github.com/devonartis/agentwrit/internal/authz"
	"github.com/devonartis/agentwrit/internal/store"
	"github.com/devonartis/agentwrit/internal/token"
)

const (
	minAppTokenTTL = 60    // 1 minute
	maxAppTokenTTL = 86400 // 24 hours
)

// Sentinel errors returned by AppSvc. Callers use errors.Is to match.
var (
	// ErrInvalidCredentials is returned by AuthenticateApp for any auth
	// failure — unknown client_id, wrong secret, or inactive app.
	// A single sentinel prevents credential enumeration.
	ErrInvalidCredentials = errors.New("invalid client credentials")

	// ErrInvalidAppName is returned when the app name fails format validation.
	ErrInvalidAppName = errors.New("invalid app name")

	// ErrInvalidScopeFormat is returned when a scope string is malformed.
	ErrInvalidScopeFormat = errors.New("invalid scope format")

	// ErrInvalidTTL is returned when a TTL value is outside safe bounds.
	ErrInvalidTTL = errors.New("invalid token TTL")

	// ErrReservedScope is returned when an app's limit would hold an operator
	// (admin:) or app (app:) permission (P0-6). The limit is what an app may
	// hand to its agents, so such a permission there would let an agent act as
	// the operator or as an app. The operator's handlers answer 400.
	ErrReservedScope = errors.New("admin and app permissions cannot be in an app's limit")
)

// appNameRe matches valid app names: lowercase letters/digits/hyphens,
// must start with a letter, no consecutive hyphens, max 64 chars.
var appNameRe = regexp.MustCompile(`^[a-z][a-z0-9](?:-?[a-z0-9]+)*$`)

// AppSvc is the business logic for app lifecycle — register, authenticate,
// update, deregister. Admin creates apps; apps authenticate themselves.
// The scope ceiling set at registration is the hard limit on what agents
// under this app can ever do (enforced in AdminHdl.handleCreateLaunchToken).
type AppSvc struct {
	rev        revoker
	store      *store.SqlStore
	tknSvc     *token.TknSvc
	auditLog   *audit.AuditLog
	audience   string
	defaultTTL int // default app token TTL from cfg.AppTokenTTL
}

// RegisterAppResp is returned by RegisterApp. The ClientSecret is the
// plaintext secret — it is only returned here and never stored unencrypted.
type RegisterAppResp struct {
	AppID    string `json:"app_id"`
	ClientID string `json:"client_id"`
	// ClientSecret is the plaintext secret returned exactly once at registration.
	// It is never stored; only the bcrypt hash is persisted.
	ClientSecret string `json:"client_secret"`
	// ScopeCeiling is the maximum set of permissions this app can delegate
	// to agents. JSON-serialized as "scopes" for API compatibility.
	ScopeCeiling []string `json:"scopes"`
	TokenTTL     int      `json:"token_ttl"`
}

// revoker cancels tokens by their owner; [revoke.RevSvc] satisfies it.
type revoker interface {
	Revoke(level, target string) (int, error)
}

// NewAppSvc returns an AppSvc wired with the given dependencies.
// auditLog may be nil to disable audit recording.
// appTokenTTL is the global default TTL for app JWTs (from cfg.AppTokenTTL).
func NewAppSvc(st *store.SqlStore, tknSvc *token.TknSvc, rev revoker, al *audit.AuditLog, audience string, appTokenTTL int) *AppSvc {
	return &AppSvc{
		rev:        rev,
		store:      st,
		tknSvc:     tknSvc,
		auditLog:   al,
		audience:   audience,
		defaultTTL: appTokenTTL,
	}
}

// RegisterApp creates a new app with generated credentials. The plaintext
// client_secret is returned exactly once in RegisterAppResp and never stored.
// tokenTTL of 0 means use the global default; otherwise it must be within
// [minAppTokenTTL, maxAppTokenTTL].
func (s *AppSvc) RegisterApp(name string, scopes []string, createdBy string, tokenTTL int) (*RegisterAppResp, error) {
	if err := validateAppName(name); err != nil {
		return nil, err
	}
	if err := validateScopes(scopes); err != nil {
		return nil, err
	}

	// Resolve TTL: 0 means use default, otherwise validate bounds.
	ttl := tokenTTL
	if ttl == 0 {
		ttl = s.defaultTTL
	} else if ttl < minAppTokenTTL || ttl > maxAppTokenTTL {
		return nil, fmt.Errorf("%w: must be between %d and %d seconds, got %d",
			ErrInvalidTTL, minAppTokenTTL, maxAppTokenTTL, ttl)
	}

	appID := "app-" + name + "-" + randomHex(3)
	abbrev := appAbbrev(name)
	clientID := abbrev + "-" + randomHex(6)
	secret := randomHex(32) // 64-char hex string

	hash, err := bcrypt.GenerateFromPassword([]byte(secret), 12)
	if err != nil {
		return nil, fmt.Errorf("hash client secret: %w", err)
	}

	now := time.Now().UTC()
	rec := store.AppRecord{
		AppID:            appID,
		Name:             name,
		ClientID:         clientID,
		ClientSecretHash: string(hash),
		ScopeCeiling:     scopes,
		TokenTTL:         ttl,
		Status:           "active",
		CreatedAt:        now,
		UpdatedAt:        now,
		CreatedBy:        createdBy,
	}

	if err := s.store.SaveApp(rec); err != nil {
		return nil, fmt.Errorf("save app: %w", err)
	}

	s.record(audit.EventAppRegistered, "",
		fmt.Sprintf("app=%s client_id=%s scopes=%s token_ttl=%d",
			audit.Value(name), audit.Value(clientID), audit.Values(scopes, " "), ttl),
		audit.WithOutcome("success"))

	return &RegisterAppResp{
		AppID:        appID,
		ClientID:     clientID,
		ClientSecret: secret,
		ScopeCeiling: scopes,
		TokenTTL:     ttl,
	}, nil
}

// AuthenticateApp validates client_id + client_secret and issues a scoped JWT.
// Returns ErrInvalidCredentials for any auth failure (unknown id, wrong
// secret, or inactive app) to prevent credential enumeration.
func (s *AppSvc) AuthenticateApp(clientID, clientSecret string) (*token.IssueResp, error) {
	rec, err := s.store.GetAppByClientID(clientID)
	if errors.Is(err, store.ErrAppNotFound) {
		s.record(audit.EventAppAuthFailed, "",
			fmt.Sprintf("client_id=%s reason=unknown_client_id", audit.Value(clientID)),
			audit.WithOutcome("denied"))
		return nil, ErrInvalidCredentials
	}
	if err != nil {
		return nil, fmt.Errorf("lookup app: %w", err)
	}

	if rec.Status != "active" {
		s.record(audit.EventAppAuthFailed, "",
			fmt.Sprintf("client_id=%s reason=app_inactive", audit.Value(clientID)),
			audit.WithOutcome("denied"))
		return nil, ErrInvalidCredentials
	}

	if err := bcrypt.CompareHashAndPassword([]byte(rec.ClientSecretHash), []byte(clientSecret)); err != nil {
		s.record(audit.EventAppAuthFailed, "",
			fmt.Sprintf("client_id=%s reason=wrong_secret", audit.Value(clientID)),
			audit.WithOutcome("denied"))
		return nil, ErrInvalidCredentials
	}

	aud := []string{}
	if s.audience != "" {
		aud = []string{s.audience}
	}

	resp, err := s.tknSvc.Issue(token.IssueReq{
		Sub:   "app:" + rec.AppID,
		Aud:   aud,
		Scope: []string{"app:launch-tokens:*", "app:agents:*", "app:audit:read"},
		TTL:   rec.TokenTTL,
	})
	if err != nil {
		return nil, fmt.Errorf("issue token: %w", err)
	}

	s.record(audit.EventAppAuthenticated, "",
		fmt.Sprintf("client_id=%s app_id=%s", audit.Value(clientID), rec.AppID),
		audit.WithOutcome("success"))

	return resp, nil
}

// ListApps returns all registered apps. Used by admin for inventory and oversight.
func (s *AppSvc) ListApps() ([]store.AppRecord, error) {
	return s.store.ListApps()
}

// GetApp returns a single app by ID. Returns store.ErrAppNotFound if not found.
func (s *AppSvc) GetApp(appID string) (*store.AppRecord, error) {
	return s.store.GetAppByID(appID)
}

// UpdateApp replaces the scope ceiling for an existing app. This is how
// admin narrows or widens what agents under this app are allowed to do.
func (s *AppSvc) UpdateApp(appID string, newScopes []string, updatedBy string) error {
	if err := validateScopes(newScopes); err != nil {
		return err
	}
	if err := s.store.UpdateAppCeiling(appID, newScopes); err != nil {
		return err
	}
	s.record(audit.EventAppUpdated, "",
		fmt.Sprintf("app_id=%s scopes=%s updated_by=%s", audit.Value(appID), audit.Values(newScopes, " "), audit.Value(updatedBy)),
		audit.WithOutcome("success"))
	return nil
}

// UpdateAppTTL changes the per-app JWT TTL. Validates bounds and records
// an audit event with old and new TTL values.
func (s *AppSvc) UpdateAppTTL(appID string, newTTL int, updatedBy string) error {
	if newTTL < minAppTokenTTL || newTTL > maxAppTokenTTL {
		return fmt.Errorf("%w: must be between %d and %d seconds, got %d",
			ErrInvalidTTL, minAppTokenTTL, maxAppTokenTTL, newTTL)
	}

	// Get old TTL for audit trail.
	rec, err := s.store.GetAppByID(appID)
	if err != nil {
		return err
	}
	oldTTL := rec.TokenTTL

	if err := s.store.UpdateAppTTL(appID, newTTL); err != nil {
		return err
	}

	s.record(audit.EventAppUpdated, "",
		fmt.Sprintf("app_id=%s token_ttl=%d->%d updated_by=%s", audit.Value(appID), oldTTL, newTTL, audit.Value(updatedBy)),
		audit.WithOutcome("success"))
	return nil
}

// DeregisterApp removes an app: it is marked inactive (no new sign-in, launch
// token or registration from its launch tokens) and every token it holds is
// revoked by owner, because the usual reason to remove an app is a leaked
// secret. The same saved entry stops every agent the app registered and what
// those agents handed on (ADR 030): their tokens name the app, and
// [revoke.RevSvc.IsRevoked] checks it. Agent tokens issued before they named
// the app are not reached. The record is retained (soft delete) for the audit
// trail. A [revoke.ErrNotSaved] means the revocation will not survive
// a restart; calling again is safe.
func (s *AppSvc) DeregisterApp(appID string, deregisteredBy string) error {
	rec, err := s.store.GetAppByID(appID)
	if err != nil {
		return err
	}
	if err := s.store.UpdateAppStatus(appID, "inactive"); err != nil {
		return err
	}
	s.record(audit.EventAppDeregistered, "",
		fmt.Sprintf("app_id=%s name=%s deregistered_by=%s",
			audit.Value(appID), audit.Value(rec.Name), audit.Value(deregisteredBy)),
		audit.WithOutcome("success"))
	_, err = s.rev.Revoke("agent", "app:"+appID)
	outcome, detail := "success", "level=agent target="+audit.Value("app:"+appID)+" reason=app removed"
	if err != nil {
		outcome, detail = "denied", detail+" not saved"
	}
	s.record(audit.EventTokenRevoked, "", detail, audit.WithOutcome(outcome))
	if err != nil {
		return fmt.Errorf("revoke app tokens: %w", err)
	}
	return nil
}

// ---------------------------------------------------------------------------
// helpers
// ---------------------------------------------------------------------------

func (s *AppSvc) record(eventType, agentID, detail string, opts ...audit.RecordOption) {
	if s.auditLog == nil {
		return
	}
	s.auditLog.Record(eventType, agentID, "", "", detail, opts...)
}

func validateAppName(name string) error {
	if name == "" || len(name) > 64 || !appNameRe.MatchString(name) {
		return fmt.Errorf("%w: %q", ErrInvalidAppName, name)
	}
	return nil
}

// validateScopes checks an app's limit for RegisterApp and UpdateApp. A
// reserved permission is refused here, never rewritten (P0-6, D3); apps
// stored before P0-6 with one are refused when they try to use it, at the
// launch-token route.
func validateScopes(scopes []string) error {
	for _, sc := range scopes {
		if _, _, _, err := authz.ParseScope(sc); err != nil {
			return fmt.Errorf("%w: %s", ErrInvalidScopeFormat, sc)
		}
	}
	if sc, found := authz.FirstReservedScope(scopes); found {
		return fmt.Errorf("%w: %s", ErrReservedScope, sc)
	}
	return nil
}

// randomHex returns n random bytes encoded as a hex string (2n chars).
func randomHex(n int) string {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		panic("crypto/rand failed: " + err.Error())
	}
	return hex.EncodeToString(b)
}

// appAbbrev returns a 2-3 character abbreviation for use in client_id.
func appAbbrev(name string) string {
	parts := strings.Split(name, "-")
	if len(parts) == 1 {
		if len(name) >= 2 {
			return name[:2]
		}
		return name
	}
	abbrev := ""
	for _, p := range parts {
		if len(p) > 0 {
			abbrev += string(p[0])
		}
		if len(abbrev) >= 3 {
			break
		}
	}
	return abbrev
}
