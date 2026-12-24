// SPDX-License-Identifier: LicenseRef-PolyForm-Internal-Use-1.0.0

// Package identity implements the agent registration flow including
// challenge-response verification, SPIFFE ID generation, Ed25519 key
// management, and scope enforcement.
//
// The core workflow is:
//  1. Agent obtains a nonce via GET /v1/challenge.
//  2. Agent signs the nonce with its Ed25519 private key.
//  3. Agent calls POST /v1/register with the signed nonce, its public key,
//     a pre-authorized launch token, and the requested scope.
//  4. [IdSvc.Register] validates everything, generates a SPIFFE ID, issues
//     a JWT token, and saves the agent record.
//
// Scope enforcement is strict: requested scopes must be a subset of the
// launch token's allowed scopes, checked before the launch token is consumed.
package identity

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"time"

	"github.com/devonartis/agentwrit/internal/audit"
	"github.com/devonartis/agentwrit/internal/authz"
	"github.com/devonartis/agentwrit/internal/obs"
	"github.com/devonartis/agentwrit/internal/store"
	"github.com/devonartis/agentwrit/internal/token"
)

// Sentinel errors returned by [IdSvc.Register].
var (
	ErrScopeViolation = errors.New("requested scope exceeds allowed scope")
	// ErrReservedScope: an agent asked for an operator (admin:) or app (app:)
	// permission (P0-6). RegHdl answers 403 scope_violation with this text.
	ErrReservedScope    = errors.New("admin and app permissions cannot be given to agents")
	ErrInvalidSignature = errors.New("nonce signature verification failed")
	ErrInvalidPublicKey = errors.New("invalid Ed25519 public key")
	ErrMissingField     = errors.New("missing required field")
	ErrNameMismatch     = errors.New("orch_id or task_id differs from the launch token")
	ErrAppRemoved       = errors.New("launch token: the app that created it was removed")
	// ErrLaunchRevoked: the token about to be issued would be refused as revoked
	// at once, because the operator canceled the task or the app (ADR 035). The
	// text has to be true for both. RegHdl answers 403 forbidden with it.
	ErrLaunchRevoked = errors.New("the launch token's task or the app that created it has been revoked")
)

// RegisterReq contains the fields submitted by an agent in the
// POST /v1/register request body. All fields are required except orch_id and
// task_id, which come from the launch token.
type RegisterReq struct {
	LaunchToken string `json:"launch_token"`
	Nonce       string `json:"nonce"`
	PublicKey   string `json:"public_key"` // base64-encoded Ed25519 public key
	Signature   string `json:"signature"`  // base64-encoded Ed25519 signature of nonce
	// OrchID and TaskID are optional; if sent they must equal the launch token's.
	OrchID string `json:"orch_id"`
	TaskID string `json:"task_id"`
	// RequestedScope is the permissions the agent requests, which must be
	// a subset of the launch token's AllowedScope.
	RequestedScope []string `json:"requested_scope"`
}

// RegisterResp is returned on successful registration. It contains the
// agent's SPIFFE ID, the issued Bearer token, and its TTL in seconds.
type RegisterResp struct {
	// AgentID is the SPIFFE URI assigned to the registered agent
	// (format: spiffe://{trustDomain}/agent/{orchID}/{taskID}/{instanceID}).
	AgentID     string `json:"agent_id"`
	AccessToken string `json:"access_token"`
	ExpiresIn   int    `json:"expires_in"`
}

// AuditRecorder is the interface for recording audit events during
// registration. It is satisfied by [audit.AuditLog]. A nil value
// disables audit recording.
type AuditRecorder interface {
	Record(eventType, agentID, taskID, orchID, detail string, opts ...audit.RecordOption)
}

// IdSvc is the identity service responsible for the full agent registration
// flow: launch token validation, scope enforcement, nonce verification,
// Ed25519 key validation, SPIFFE ID generation, token issuance, and agent
// record persistence.
type IdSvc struct {
	store       *store.SqlStore
	tknSvc      *token.TknSvc
	trustDomain string
	auditLog    AuditRecorder
	audience    string
}

// NewIdSvc creates a new identity service. The auditLog parameter may
// be nil to disable audit recording. The audience parameter is populated
// into issued tokens; empty means no audience claim.
func NewIdSvc(sqlStore *store.SqlStore, tknSvc *token.TknSvc, trustDomain string, auditLog AuditRecorder, audience string) *IdSvc {
	return &IdSvc{
		store:       sqlStore,
		tknSvc:      tknSvc,
		trustDomain: trustDomain,
		auditLog:    auditLog,
		audience:    audience,
	}
}

// audienceSlice returns the audience as a single-element slice, or nil
// when no audience is configured.
func (s *IdSvc) audienceSlice() []string {
	if s.audience == "" {
		return nil
	}
	return []string{s.audience}
}

// Register performs the complete agent registration flow:
//
//  1. Validate that all required fields are present.
//  2. Look up and validate the launch token.
//  3. Enforce scope attenuation (requested must be subset of allowed).
//  4. Consume the nonce (one-time use).
//  5. Decode and validate the Ed25519 public key.
//  6. Verify the nonce signature against the public key.
//  7. Consume the launch token (always, P3-2).
//  8. Generate a SPIFFE ID for the agent.
//  9. Check once more that the app still exists and allows the scope, and that
//     neither it nor the task is canceled.
//  10. Issue a JWT token with the granted scope.
//  11. Persist the agent record.
//
// SECURITY: Scope enforcement (step 3) occurs before launch token
// consumption so that a scope violation does not waste a single-use token.
func (s *IdSvc) Register(req RegisterReq) (*RegisterResp, error) {
	// Validate required fields
	var missing error
	if req.LaunchToken == "" || req.Nonce == "" || req.PublicKey == "" ||
		req.Signature == "" {
		missing = ErrMissingField
	} else if len(req.RequestedScope) == 0 {
		missing = fmt.Errorf("%w: requested_scope", ErrMissingField)
	}

	// Validate launch token. Looked up before a missing field is answered, only
	// so that the refusal can name the app; the caller's answer does not change.
	ltRec, err := s.store.GetLaunchToken(req.LaunchToken)
	if err != nil {
		// A used token answers ErrTokenConsumed, or ErrTokenExpired once its
		// lifetime is over; both are a reuse (NEW-BP-A8). Unknown strings are
		// not logged: sending one needs no secret, so logging it would let
		// anyone add entries.
		if errors.Is(err, store.ErrTokenConsumed) || errors.Is(err, store.ErrTokenExpired) {
			s.auditLaunchTokenReuse(req.LaunchToken)
		}
		obs.RegistrationsTotal.WithLabelValues("failure").Inc()
		if missing != nil {
			return nil, missing
		}
		return nil, fmt.Errorf("launch token: %w", err)
	}
	if missing != nil {
		s.auditRefusal(ltRec, "required field missing")
		obs.RegistrationsTotal.WithLabelValues("failure").Inc()
		return nil, missing
	}

	// The app named the task when it created the launch token; the agent may
	// repeat those names but not choose others. Checked before the nonce and
	// launch token are used, so a refusal does not burn the app's invitation.
	// The agent's claimed names are not logged: they are caller text.
	if (req.OrchID != "" && req.OrchID != ltRec.OrchID) || (req.TaskID != "" && req.TaskID != ltRec.TaskID) {
		s.auditRefusal(ltRec, "agent sent an orch_id or task_id that differs from the launch token")
		obs.RegistrationsTotal.WithLabelValues("failure").Inc()
		return nil, ErrNameMismatch
	}
	// Everything below (audit lines, agent ID, token, agent record) uses these.
	req.OrchID, req.TaskID = ltRec.OrchID, ltRec.TaskID

	// CRITICAL: Check scope BEFORE consuming the launch token
	if !authz.ScopeIsSubset(req.RequestedScope, ltRec.AllowedScope) {
		s.auditRefusal(ltRec, fmt.Sprintf("scope violation: requested %s exceeds allowed %s",
			audit.Values(req.RequestedScope, " "), audit.Values(ltRec.AllowedScope, " ")))
		obs.RegistrationsTotal.WithLabelValues("failure").Inc()
		obs.Warn("IDENTITY", "Register", "scope violation",
			fmt.Sprintf("requested=%v", req.RequestedScope),
			fmt.Sprintf("allowed=%v", ltRec.AllowedScope))
		return nil, ErrScopeViolation
	}

	// An agent never holds an operator (admin:) or app (app:) permission
	// (P0-6), even when a launch token made before P0-6 allows one. Checked
	// before the launch token is consumed, so a refused attempt cannot burn an
	// app's invitation.
	if reserved, found := authz.FirstReservedScope(req.RequestedScope); found {
		s.auditRefusal(ltRec, fmt.Sprintf("scope violation: requested reserved permission %q", reserved))
		obs.RegistrationsTotal.WithLabelValues("failure").Inc()
		obs.Warn("IDENTITY", "Register", "reserved permission requested", "scope="+reserved)
		return nil, ErrReservedScope
	}

	// After the launch token's own limits, so the audit reason is the true one.
	// The creating app as it is now: removal voids its unused launch tokens,
	// a narrowed limit binds them, and a cancel of the task or the app stops
	// them. Checked here so a refusal uses up neither the nonce nor the launch
	// token.
	if _, err := s.checkApp(ltRec, req.RequestedScope); err != nil {
		return nil, err
	}

	// Consume nonce
	if err := s.store.ConsumeNonce(req.Nonce); err != nil {
		s.auditRefusal(ltRec, "nonce not accepted")
		obs.RegistrationsTotal.WithLabelValues("failure").Inc()
		return nil, fmt.Errorf("nonce: %w", err)
	}

	// Decode and verify Ed25519 public key
	pubKeyBytes, err := base64.StdEncoding.DecodeString(req.PublicKey)
	if err != nil {
		s.auditRefusal(ltRec, reasonPublicKey)
		obs.RegistrationsTotal.WithLabelValues("failure").Inc()
		return nil, fmt.Errorf("%w: base64 decode failed", ErrInvalidPublicKey)
	}
	if len(pubKeyBytes) != ed25519.PublicKeySize {
		s.auditRefusal(ltRec, reasonPublicKey)
		obs.RegistrationsTotal.WithLabelValues("failure").Inc()
		return nil, fmt.Errorf("%w: wrong key size", ErrInvalidPublicKey)
	}
	// P0-2 security review M1: the token will name this key (cnf.jkt), so it
	// must be a key with a real private key behind it. Same 401 bad-key error.
	if !token.UsableAgentKey(pubKeyBytes) {
		s.auditRefusal(ltRec, reasonPublicKey)
		obs.RegistrationsTotal.WithLabelValues("failure").Inc()
		return nil, fmt.Errorf("%w: key not accepted", ErrInvalidPublicKey)
	}
	pubKey := ed25519.PublicKey(pubKeyBytes)

	// Verify nonce signature
	sigBytes, err := base64.StdEncoding.DecodeString(req.Signature)
	if err != nil {
		s.auditRefusal(ltRec, reasonSignature)
		obs.RegistrationsTotal.WithLabelValues("failure").Inc()
		return nil, fmt.Errorf("%w: base64 decode failed", ErrInvalidSignature)
	}
	nonceBytes, err := hex.DecodeString(req.Nonce)
	if err != nil {
		// If nonce is not hex, verify against raw string
		nonceBytes = []byte(req.Nonce)
	}
	if !ed25519.Verify(pubKey, nonceBytes, sigBytes) {
		s.auditRefusal(ltRec, reasonSignature)
		obs.RegistrationsTotal.WithLabelValues("failure").Inc()
		return nil, ErrInvalidSignature
	}

	// Consume the launch token only after every check has passed, so a refused
	// attempt does not use up the app's invitation. Every launch token is
	// consumed, whatever its stored SingleUse flag says (P3-2, blueprint v1.4
	// A3): the app route no longer creates reusable ones, and no record that
	// claims to be reusable is honored either. If two registrations race with
	// one launch token, the store lets only one consume it; the other fails here.
	if err := s.store.ConsumeLaunchToken(req.LaunchToken); err != nil {
		// The loser of a race with one launch token: also a reuse (NEW-BP-A8).
		if errors.Is(err, store.ErrTokenConsumed) {
			s.auditLaunchTokenReuse(req.LaunchToken)
		}
		obs.RegistrationsTotal.WithLabelValues("failure").Inc()
		return nil, fmt.Errorf("consume launch token: %w", err)
	}

	// Generate SPIFFE ID
	instanceID := randomInstanceID()
	agentID, err := NewSpiffeId(s.trustDomain, req.OrchID, req.TaskID, instanceID)
	if err != nil {
		obs.RegistrationsTotal.WithLabelValues("failure").Inc()
		return nil, fmt.Errorf("generate SPIFFE ID: %w", err)
	}

	// Checked again: the operator may have removed or narrowed the app, or
	// canceled it or the task, while this registration ran. This is the last
	// refusal, and it comes before anything is made, saved, counted or logged as
	// a success, because a log entry cannot be taken back.
	//
	// A change that comes later than this counts as made after the registration.
	// A removal still stops the token: it names the app, and
	// app.AppSvc.DeregisterApp revokes app:<id> after marking the app inactive.
	// So does a cancel, because the token names the task and the app.
	// A narrowed app's agent keeps its token until that ends, like the app's
	// other running agents; app.CurrentLimit holds it to the new limit when it
	// renews or delegates. No lock closes that gap: a removal would then have to
	// wait for every registration in progress and its log writes.
	app, err := s.checkApp(ltRec, req.RequestedScope)
	if err != nil {
		return nil, err
	}

	// The launch token's MaxTTL is already within the app's token_ttl
	// (NEW-APP-N1, checked when the launch token was created).
	ttl := ltRec.MaxTTL
	if ttl <= 0 {
		ttl = 300
	}

	// A token_ttl lowered since the launch token was made shortens the token.
	if app != nil && app.TokenTTL > 0 {
		ttl = min(ttl, app.TokenTTL)
	}

	// Issue token. Registration is the only place a session starts (P0-3):
	// the token gets a new sid and a signed session_exp, and is shortened if
	// the launch token's max_ttl runs past the session end. Every renewal
	// stays inside this session; more time needs a new launch token.
	// The token is bound to the key whose signature was just verified (P0-2):
	// renew, release and delegate will need a proof signed with it.
	issResp, err := s.tknSvc.Issue(token.IssueReq{
		Sub:          agentID,
		Aud:          s.audienceSlice(),
		Scope:        req.RequestedScope,
		TaskId:       req.TaskID,
		OrchId:       req.OrchID,
		AppId:        ltRec.AppID, // removing the app stops this token (ADR 030)
		TTL:          ttl,
		StartSession: true,
		Cnf:          &token.Cnf{Jkt: token.Thumbprint(pubKey)},
	})
	if err != nil {
		obs.RegistrationsTotal.WithLabelValues("failure").Inc()
		return nil, fmt.Errorf("issue token: %w", err)
	}

	// Save agent record
	now := time.Now()
	if err := s.store.SaveAgent(store.AgentRecord{
		AgentID:      agentID,
		PublicKey:    pubKeyBytes,
		OrchID:       req.OrchID,
		TaskID:       req.TaskID,
		Scope:        req.RequestedScope,
		RegisteredAt: now,
		LastSeen:     now,
		AppID:        ltRec.AppID, // inherit from launch token
	}); err != nil {
		obs.RegistrationsTotal.WithLabelValues("failure").Inc()
		return nil, fmt.Errorf("save agent: %w", err)
	}

	// Audit events
	if s.auditLog != nil {
		regDetail := "Agent registered with scope " + audit.Values(req.RequestedScope, " ")
		// ttl is the token's real lifetime, which the session end may have
		// shortened below the launch token's max_ttl; sid lets the operator
		// follow one session through its renewals (P0-3).
		tknDetail := fmt.Sprintf("Token issued, jti=%s, ttl=%d, sid=%s", issResp.Claims.Jti, issResp.ExpiresIn, issResp.Claims.Sid)
		if ltRec.AppID != "" {
			regDetail += fmt.Sprintf(" app_id=%s", ltRec.AppID)
			tknDetail += fmt.Sprintf(" app_id=%s", ltRec.AppID)
		}
		s.auditLog.Record("agent_registered", agentID, req.TaskID, req.OrchID,
			regDetail,
			audit.WithOutcome("success"))
		s.auditLog.Record("token_issued", agentID, req.TaskID, req.OrchID,
			tknDetail,
			audit.WithOutcome("success"))
	}

	// Metrics
	obs.ActiveAgents.Inc()
	obs.RegistrationsTotal.WithLabelValues("success").Inc()

	obs.Ok("IDENTITY", "Register", "agent registered",
		"agent_id="+agentID, fmt.Sprintf("scope=%v", req.RequestedScope))

	return &RegisterResp{
		AgentID:     agentID,
		AccessToken: issResp.AccessToken,
		ExpiresIn:   issResp.ExpiresIn,
	}, nil
}

// checkApp holds a registration to what the operator decided since the launch
// token was made: the app may be removed or narrowed, and the app or the task
// canceled. It returns [ErrAppRemoved], [ErrLaunchRevoked] or
// [ErrScopeViolation] and records the refusal. A launch token with no app has
// only the cancels to pass and returns no app. An app that cannot be looked up
// fails closed.
func (s *IdSvc) checkApp(ltRec *store.LaunchTokenRecord, requested []string) (*store.AppRecord, error) {
	// The question is about the token to be issued, so sign-up and every later
	// use of the token follow the same rules (ADR 035). Its agent ID and token ID
	// do not exist yet, so only a cancel of the task or the app can match.
	//
	// Asked before the app is read, because a removal marks the app inactive
	// first and cancels it second: whoever sees that cancel then also sees the
	// removal, and a removed app always gets its own answer.
	revoked := s.tknSvc.WouldBeRevoked(&token.TknClaims{TaskId: ltRec.TaskID, AppId: ltRec.AppID})

	var app *store.AppRecord
	var err error
	if ltRec.AppID != "" {
		app, err = s.store.GetAppByID(ltRec.AppID)
	}
	if err != nil && !errors.Is(err, store.ErrAppNotFound) {
		obs.RegistrationsTotal.WithLabelValues("failure").Inc()
		return nil, fmt.Errorf("look up app: %w", err)
	}

	var refusal error
	var detail string
	switch {
	case err != nil || (app != nil && app.Status != "active"):
		refusal, detail = ErrAppRemoved, "launch token of a removed app"
	case revoked: // before the limit: asking again for less would not help
		refusal, detail = ErrLaunchRevoked, ErrLaunchRevoked.Error()
	case app != nil && !authz.ScopeIsSubset(requested, app.ScopeCeiling):
		refusal = ErrScopeViolation
		detail = fmt.Sprintf("scope violation: requested %s exceeds the app's current limit %s",
			audit.Values(requested, " "), audit.Values(app.ScopeCeiling, " "))
	default:
		return app, nil
	}
	s.auditRefusal(ltRec, detail)
	obs.RegistrationsTotal.WithLabelValues("failure").Inc()
	obs.Warn("IDENTITY", "Register", "refused by what the operator decided since", "app_id="+ltRec.AppID, "err="+refusal.Error())
	return nil, refusal
}

const (
	reasonPublicKey = "public key not accepted"
	reasonSignature = "signature not accepted"
)

// auditRefusal records registration_policy_violation for a refused registration
// whose launch token is good, so the operator can tell which app's agent it was.
// The refused agent has no ID yet, so agent_id holds the launch token's owner,
// "app:<id>", the form every other refusal of an app uses.
//
// Boundaries:
//   - Only for a launch token that [store.SqlStore.GetLaunchToken] accepted. An
//     unknown one names no app, and anybody can send one.
//   - Caller text in detail must already be formatted with [audit.Value] or
//     [audit.Values]. Never the launch token, nonce, key or signature.
func (s *IdSvc) auditRefusal(ltRec *store.LaunchTokenRecord, detail string) {
	if s.auditLog == nil {
		return
	}
	owner := ltRec.CreatedBy
	if ltRec.AppID != "" {
		owner = "app:" + ltRec.AppID
		detail += " app_id=" + ltRec.AppID
	}
	s.auditLog.Record(audit.EventRegistrationViolation, owner, ltRec.TaskID, ltRec.OrchID, detail,
		audit.WithOutcome("denied"))
}

// launchTokenReuseLogEvery is how often a reuse of one launch token may be
// written to the audit log after its first reuse (see auditLaunchTokenReuse).
const launchTokenReuseLogEvery = 60 * time.Second

// auditLaunchTokenReuse records launch_token_reused/denied when the refused
// launch token was one that had already been used (NEW-BP-A8, blueprint v1.4
// C1: "Any attempt to reuse the launch token is rejected and logged as a
// security event"). Called from Register's two refusal points for a used
// token: the first lookup, and the consume step a race loser fails at.
//
// Who reaches this: anyone holding a copy of a used launch token, on
// POST /v1/register, with no other credential. The reuse check runs before
// the nonce and signature checks, so the attempt is logged even when the rest
// of the request is junk. The caller is presumed not to be the intended agent.
//
// Boundaries:
//   - The caller's answer (status and text) is deliberately unchanged; this
//     only writes the log.
//   - The entry holds the app the token belonged to and when it was first
//     used, both read from the store, so the operator can find the
//     agent_registered entry of the agent that used it legitimately. Never
//     the token value (it is a secret) and no caller text (orch_id, task_id):
//     those values are chosen by the caller, and leaving them out keeps every
//     entry small and fixed in shape.
//   - Limit: the first reuse of a token is always logged; after that at most
//     one entry per token per launchTokenReuseLogEvery, carrying
//     suppressed=<n>, the reuses not logged since the previous entry
//     (SqlStore.RecordLaunchTokenReuse). A used token stays in memory until
//     the broker restarts, so without the limit one copy could add entries
//     without end. Reuses counted in the last window appear in the log only
//     if another reuse of that token follows, so every attempt, logged or
//     not, also raises obs.LaunchTokenReuseAttemptsTotal: that counter is the
//     complete count and the one to alert on. A restart also ends reuse
//     detection: the token is then unknown.
//   - A token that expired without being used writes nothing: that is not a
//     reuse, and it is most often an agent that started too late. An unknown
//     string writes nothing either.
//   - The consume step does not recheck expiry; this helper does not change
//     that.
func (s *IdSvc) auditLaunchTokenReuse(launchToken string) {
	r, ok := s.store.RecordLaunchTokenReuse(launchToken, time.Now(), launchTokenReuseLogEvery)
	if !ok {
		return
	}
	obs.LaunchTokenReuseAttemptsTotal.Inc()
	if s.auditLog == nil || !r.Log {
		return
	}
	appID := r.AppID
	if appID == "" {
		appID = "none"
	}
	s.auditLog.Record(audit.EventLaunchTokenReused, "", "", "",
		fmt.Sprintf("launch token reuse refused app_id=%s first_used_at=%s suppressed=%d",
			appID, r.FirstUsedAt.UTC().Format(time.RFC3339), r.Suppressed),
		audit.WithOutcome("denied"))
}

// GenerateSigningKeyPair generates a new Ed25519 key pair suitable for
// token signing and verification. It uses [crypto/rand.Reader] as the
// entropy source.
func GenerateSigningKeyPair() (ed25519.PublicKey, ed25519.PrivateKey, error) {
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return nil, nil, fmt.Errorf("generate Ed25519 key pair: %w", err)
	}
	return pub, priv, nil
}

func randomInstanceID() string {
	b := make([]byte, 8)
	if _, err := rand.Read(b); err != nil {
		panic("crypto/rand failed: " + err.Error())
	}
	return hex.EncodeToString(b)
}
