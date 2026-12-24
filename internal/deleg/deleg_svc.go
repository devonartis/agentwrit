// SPDX-License-Identifier: LicenseRef-PolyForm-Internal-Use-1.0.0

// Package deleg provides scope-attenuated token delegation with chain
// verification and depth limiting.
//
// Delegation allows an authenticated agent to issue a scope-attenuated
// token to another registered agent (equal or narrower scope; widening
// is rejected). The delegated token carries a delegation
// chain that records the full provenance (who delegated what scope, and
// when). Delegation depth is capped at [maxDelegDepth] (5) to prevent
// unbounded chains.
//
// The delegated scope cannot widen the delegator's scope; equal or
// narrower is accepted. Same-scope delegation is a deliberate pattern
// (e.g., fan-out to workers carrying the parent's full authority) and
// is allowed by [authz.ScopeIsSubset]. See issue #41 for why this is
// not a strict-subset check.
package deleg

import (
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/devonartis/agentwrit/internal/app"
	"github.com/devonartis/agentwrit/internal/audit"
	"github.com/devonartis/agentwrit/internal/authz"
	"github.com/devonartis/agentwrit/internal/identity"
	"github.com/devonartis/agentwrit/internal/obs"
	"github.com/devonartis/agentwrit/internal/store"
	"github.com/devonartis/agentwrit/internal/token"
)

// maxDelegDepth is the maximum allowed delegation chain length. Attempts
// to delegate beyond this depth return [ErrDepthExceeded].
const maxDelegDepth = 5

// Sentinel errors returned by [DelegSvc.Delegate].
var (
	ErrScopeViolation   = errors.New("delegated scope exceeds delegator scope")
	ErrDepthExceeded    = errors.New("delegation depth limit exceeded")
	ErrDelegateNotFound = errors.New("delegate agent not found")
	ErrMissingField     = errors.New("missing required field")

	// ErrDelegatorNotAgent is returned when the caller's token is not an
	// agent's (P0-6, D1). DelegHdl answers 403 "only agents can delegate".
	ErrDelegatorNotAgent = errors.New("only agents can delegate")

	// ErrReservedScope is returned when an operator (admin:) or app (app:)
	// permission would be delegated (P0-6). DelegHdl answers 403
	// scope_violation with this text.
	ErrReservedScope = errors.New("admin and app permissions cannot be given to agents")

	// ErrDelegatorExpired is returned when the delegating token has no time
	// left to hand on (P0-7). DelegHdl answers 403 with this text.
	ErrDelegatorExpired = errors.New("the delegating token has expired")

	// ErrDelegateInChain is returned when the target is the caller or an
	// agent already in the caller's delegation chain (P0-7, D2). DelegHdl
	// answers 403 with this text.
	ErrDelegateInChain = errors.New("an agent cannot delegate to itself or back along its chain")

	// ErrDelegateRevoked is returned when the token about to be issued would
	// be refused as revoked at once (ADR 033): the receiver or its task was
	// canceled, or the giver's own access was, after its token was checked for
	// this request. The text has to be true for both. DelegHdl answers 403
	// with it.
	ErrDelegateRevoked = errors.New("the receiving agent, its task or the access being handed on has been revoked")

	// ErrAppLimit is returned when the scope to hand on is above the app's limit
	// as it is now, though the giver's token still holds it (ADR 034). DelegHdl
	// answers 403 scope_violation with this text, which does not name the limit.
	ErrAppLimit = errors.New("delegated scope exceeds the app's current limit")

	// ErrDelegateNoKey is returned when the receiving agent's stored key is
	// not a 32-byte Ed25519 key, so the handed-on token could not be bound
	// to it (P0-2, O5: fail closed rather than issue an unbound token).
	// Registration only stores 32-byte keys, so this means a damaged record.
	// DelegHdl answers 500 "delegation failed".
	ErrDelegateNoKey = errors.New("receiving agent has no usable key")
)

// delegatesBack reports whether target is the delegating agent itself or
// any agent that earlier handed this access on (P0-7, D2).
func delegatesBack(c *token.TknClaims, target string) bool {
	if target == c.Sub {
		return true
	}
	for _, rec := range c.DelegChain {
		if rec.Agent == target {
			return true
		}
	}
	return false
}

// recordExpiredDelegator audits a delegation refused because the giver had
// no time left (P0-7), against the giver, with its depth like the other
// refusal entries. The type is the one authz.ValMw gives an expired token, not
// scope_violation: the giver did not ask for more than it may, and an operator
// filtering for that must not find it.
func (s *DelegSvc) recordExpiredDelegator(c *token.TknClaims, target string) {
	if s.auditLog == nil {
		return
	}
	s.auditLog.Record(audit.EventTokenAuthFailed, c.Sub, c.TaskId, c.OrchId,
		fmt.Sprintf("delegation refused | caller=%s | target=%s | the delegating token has expired",
			audit.Value(c.Sub), audit.Value(target)),
		audit.WithOutcome("denied"), audit.WithDelegDepth(len(c.DelegChain)))
}

// refuseByAppLimit audits a refusal of [app.CurrentLimit] against the giver and
// returns the error for DelegHdl. Asking for more than the app may give has the
// type of asking for more than the giver holds; the other two are not about what
// was asked for and have the type of every other refused delegation.
func (s *DelegSvc) refuseByAppLimit(c *token.TknClaims, target, appID string, reason error) error {
	kind, answer := audit.EventScopeViolation, reason
	switch {
	case errors.Is(reason, app.ErrAboveLimit):
		kind, answer = audit.EventDelegationAttenuationViolation, ErrAppLimit
	case errors.Is(reason, app.ErrRemoved):
		answer = ErrDelegateRevoked // true of the access being handed on
	}
	if s.auditLog != nil {
		s.auditLog.Record(kind, c.Sub, c.TaskId, c.OrchId,
			fmt.Sprintf("delegation refused | caller=%s | target=%s | %s%s",
				audit.Value(c.Sub), audit.Value(target), reason, audit.OfApp(appID, c.Jti)),
			audit.WithOutcome("denied"), audit.WithDelegDepth(len(c.DelegChain)))
	}
	return answer
}

// DelegReq is the JSON request body for POST /v1/delegate. DelegateTo
// must be the SPIFFE ID of an already-registered agent.
type DelegReq struct {
	DelegateTo string   `json:"delegate_to"`
	Scope      []string `json:"scope"`
	TTL        int      `json:"ttl"`
}

// DelegResp is the response returned on successful delegation. It contains
// the newly issued token, its TTL, and the complete delegation chain
// including the new entry.
type DelegResp struct {
	AccessToken     string              `json:"access_token"`
	ExpiresIn       int                 `json:"expires_in"`
	DelegationChain []token.DelegRecord `json:"delegation_chain"`
}

// DelegSvc is the delegation service. It verifies scope attenuation,
// enforces depth limits, appends to the delegation chain, and issues
// a new token for the delegate agent. Each delegation record is signed
// with the broker's Ed25519 key, and the complete chain is hashed
// (SHA-256) into the delegated token's chain_hash claim.
type DelegSvc struct {
	tknSvc     *token.TknSvc
	store      *store.SqlStore
	auditLog   *audit.AuditLog
	signingKey ed25519.PrivateKey
}

// NewDelegSvc creates a new delegation service. The signingKey is the
// broker's Ed25519 private key used to sign delegation records. The
// auditLog parameter may be nil to disable audit recording.
func NewDelegSvc(tknSvc *token.TknSvc, st *store.SqlStore, auditLog *audit.AuditLog, signingKey ed25519.PrivateKey) *DelegSvc {
	return &DelegSvc{
		tknSvc:     tknSvc,
		store:      st,
		auditLog:   auditLog,
		signingKey: signingKey,
	}
}

// Delegate creates a scope-attenuated delegation token for the agent
// specified in req.DelegateTo. It performs the following checks:
//
//  1. The delegator is an agent (P0-6, D1).
//  2. Required fields (delegate_to, scope) are present.
//  3. Delegation depth has not exceeded [maxDelegDepth].
//  4. The target is not the delegator itself or anyone earlier in its
//     chain (P0-7, D2).
//  5. Requested scope is a subset of the delegator's scope.
//  6. Requested scope holds no reserved (admin: or app:) permission (P0-6).
//  7. Delegate agent exists in the store and its stored key is a 32-byte
//     Ed25519 key (P0-2, O5; else [ErrDelegateNoKey]).
//  8. The delegator and the delegate belong to the same app (P3-11; else
//     [ErrDelegateNotFound]).
//  9. The new token would not be refused as revoked: neither the delegate, its
//     task nor the access handed on is canceled (ADR 033; else
//     [ErrDelegateRevoked]).
//  10. Requested scope is within the app's limit as it is now (ADR 034; else
//     [ErrAppLimit], or [app.ErrLimitNotChecked] when it cannot be read).
//  11. The delegator's token has time left (P0-7, D1).
//
// On success it appends a new [token.DelegRecord] to the chain, issues
// a JWT for the delegate that lasts no longer than the app's current token_ttl
// (ADR 034), ends no later than the delegator's token (P0-7, D1) and is
// bound to the delegate's own key (cnf.jkt, P0-2, D5), and records an audit
// event.
//
// The proof that the caller holds the delegator token's key is checked by
// DelegHdl before this is called (P0-2); Delegate does not check it.
func (s *DelegSvc) Delegate(delegatorClaims *token.TknClaims, req DelegReq) (*DelegResp, error) {
	// Only agents delegate (P0-6, D1; docs/roles.md:242). An operator or app
	// token that could delegate would mint an agent-owned token carrying
	// operator or app power: the 11 Nov escape (an app handing its own
	// app:launch-tokens:* to its agent) and the 15 Dec path (an operator token
	// handing admin:* to an agent, whose token then renews). An app already
	// has a checked way to give access: a launch token inside its limit.
	// "Agent" means a full agent id, the same test as renewal (P0-4). Checked
	// first, so the caller's own permissions are never looked at.
	if _, _, _, err := identity.ParseSpiffeId(delegatorClaims.Sub); err != nil {
		if s.auditLog != nil {
			s.auditLog.Record(audit.EventScopeViolation,
				delegatorClaims.Sub, delegatorClaims.TaskId, delegatorClaims.OrchId,
				fmt.Sprintf("delegation refused | caller=%s | target=%s | only agents can delegate",
					audit.Value(delegatorClaims.Sub), audit.Value(req.DelegateTo)),
				audit.WithOutcome("denied"))
		}
		return nil, ErrDelegatorNotAgent
	}

	if req.DelegateTo == "" {
		return nil, fmt.Errorf("%w: delegate_to", ErrMissingField)
	}
	if len(req.Scope) == 0 {
		return nil, fmt.Errorf("%w: scope", ErrMissingField)
	}

	// Check delegation depth
	currentDepth := len(delegatorClaims.DelegChain)
	if currentDepth >= maxDelegDepth {
		return nil, ErrDepthExceeded
	}

	// Not to itself, not back along the chain (P0-7, D2). A copy of one's own
	// access is a spare key that outlives a cancel of the original, and
	// A -> B -> A makes the same copy. Checked before any lookup, against the
	// caller and every earlier holder recorded in the signed chain.
	if delegatesBack(delegatorClaims, req.DelegateTo) {
		if s.auditLog != nil {
			s.auditLog.Record(audit.EventScopeViolation,
				delegatorClaims.Sub, delegatorClaims.TaskId, delegatorClaims.OrchId,
				fmt.Sprintf("delegation refused | caller=%s | target=%s | an agent cannot delegate to itself or back along its chain",
					audit.Value(delegatorClaims.Sub), audit.Value(req.DelegateTo)),
				audit.WithOutcome("denied"), audit.WithDelegDepth(currentDepth))
		}
		return nil, ErrDelegateInChain
	}

	// Check scope attenuation — delegated scope MUST be subset of delegator's scope
	if !authz.ScopeIsSubset(req.Scope, delegatorClaims.Scope) {
		if s.auditLog != nil {
			s.auditLog.Record(audit.EventDelegationAttenuationViolation,
				delegatorClaims.Sub, delegatorClaims.TaskId, delegatorClaims.OrchId,
				fmt.Sprintf("delegation_attenuation_violation | delegator=%s | target=%s | requested=%s | allowed=%s",
					audit.Value(delegatorClaims.Sub), audit.Value(req.DelegateTo),
					audit.Values(req.Scope, " "), audit.Values(delegatorClaims.Scope, " ")),
				audit.WithOutcome("denied"), audit.WithDelegDepth(currentDepth))
		}
		return nil, ErrScopeViolation
	}

	// An agent must never hold an operator or app permission (P0-6). After
	// P0-6 no agent can get one, but a token issued before the upgrade can
	// still carry one; it is not passed on.
	if reserved, found := authz.FirstReservedScope(req.Scope); found {
		if s.auditLog != nil {
			s.auditLog.Record(audit.EventDelegationAttenuationViolation,
				delegatorClaims.Sub, delegatorClaims.TaskId, delegatorClaims.OrchId,
				fmt.Sprintf("delegation_attenuation_violation | delegator=%s | target=%s | reserved=%q",
					audit.Value(delegatorClaims.Sub), audit.Value(req.DelegateTo), reserved),
				audit.WithOutcome("denied"), audit.WithDelegDepth(currentDepth))
		}
		return nil, ErrReservedScope
	}

	// Verify delegate agent exists. Its stored key binds the new token
	// (P0-2, D5): only the receiver, never the giver, can release it or hand
	// it on. Nobody can renew it (handler.RenewHdl, P0-7 D3).
	receiver, err := s.store.GetAgent(req.DelegateTo)
	if err != nil {
		// Recorded like the other-app refusal below: /v1/metrics is public
		// and counts audit entries, so the two must not be told apart.
		if s.auditLog != nil {
			s.auditLog.Record(audit.EventScopeViolation,
				delegatorClaims.Sub, delegatorClaims.TaskId, delegatorClaims.OrchId,
				fmt.Sprintf("delegation refused | caller=%s | target=%s | no such agent",
					audit.Value(delegatorClaims.Sub), audit.Value(req.DelegateTo)),
				audit.WithOutcome("denied"), audit.WithDelegDepth(currentDepth))
		}
		return nil, ErrDelegateNotFound
	}
	// Access stays inside one app (P3-11): an app is one customer's boundary.
	// Answered like an unknown agent, so a caller learns nothing about other
	// apps' agents; the audit entry holds the real reason. A giver with no
	// record (registered before a broker restart) has no known app: refused.
	giver, err := s.store.GetAgent(delegatorClaims.Sub)
	if err != nil || giver.AppID != receiver.AppID {
		giverApp := "unknown"
		if err == nil {
			giverApp = giver.AppID
		}
		if s.auditLog != nil {
			s.auditLog.Record(audit.EventScopeViolation,
				delegatorClaims.Sub, delegatorClaims.TaskId, delegatorClaims.OrchId,
				fmt.Sprintf("delegation refused | caller=%s | target=%s | not in the same app | caller_app=%s target_app=%s",
					audit.Value(delegatorClaims.Sub), audit.Value(req.DelegateTo), audit.Value(giverApp), audit.Value(receiver.AppID)),
				audit.WithOutcome("denied"), audit.WithDelegDepth(currentDepth))
		}
		return nil, ErrDelegateNotFound
	}
	// Size and small-order check in one place (token.UsableAgentKey, security
	// review M1): a weak stored key would make the binding protect nothing.
	if !token.UsableAgentKey(receiver.PublicKey) {
		return nil, ErrDelegateNoKey
	}
	receiverCnf := &token.Cnf{Jkt: token.Thumbprint(ed25519.PublicKey(receiver.PublicKey))}

	// Build delegation chain
	chain := make([]token.DelegRecord, len(delegatorClaims.DelegChain))
	copy(chain, delegatorClaims.DelegChain)

	newRecord := token.DelegRecord{
		Agent:       delegatorClaims.Sub,
		Scope:       delegatorClaims.Scope,
		DelegatedAt: time.Now().UTC(),
	}

	// Sign the delegation record: Agent + Scope + DelegatedAt
	newRecord.Signature = s.signRecord(newRecord)

	chain = append(chain, newRecord)

	// Nobody hands access to an agent whose task, or which itself, is canceled
	// (ADR 033). The question is about the token to be issued, not the receiver
	// alone, so the levels keep their meaning: a chain cancel of the receiver
	// does not reach what others hand it, and is no reason to refuse. After the
	// lookup and the same-app check, so a caller learns nothing about another
	// app's agents. A cancel of the giver, its task or its app that lands while
	// this request runs is caught here too, so the sentence does not blame the
	// receiver alone. One that lands later still stops the token, because every
	// use of it is checked again.
	if s.tknSvc.WouldBeRevoked(&token.TknClaims{
		Sub: req.DelegateTo, TaskId: delegatorClaims.TaskId, AppId: giver.AppID, DelegChain: chain,
	}) {
		if s.auditLog != nil {
			s.auditLog.Record(audit.EventScopeViolation,
				delegatorClaims.Sub, delegatorClaims.TaskId, delegatorClaims.OrchId,
				fmt.Sprintf("delegation refused | caller=%s | target=%s | %s",
					audit.Value(delegatorClaims.Sub), audit.Value(req.DelegateTo), ErrDelegateRevoked),
				audit.WithOutcome("denied"), audit.WithDelegDepth(currentDepth))
		}
		return nil, ErrDelegateRevoked
	}

	// Compute chain_hash: SHA-256 of JSON-serialized chain
	chainHash, err := computeChainHash(chain)
	if err != nil {
		return nil, fmt.Errorf("compute chain hash: %w", err)
	}

	// ADR 034: the app's limit as it is now, not as it was when the giver signed
	// up. Only the scope being handed on is checked, so a giver that holds more
	// than the limit can still share what is inside it. The app is the giver's
	// record's, as for the token below. Last of the checks that can wait for the
	// database, so nothing slow runs between it and the new token.
	maxTTL, err := app.CurrentLimit(s.store, giver.AppID, req.Scope)
	if err != nil {
		return nil, s.refuseByAppLimit(delegatorClaims, req.DelegateTo, giver.AppID, err)
	}

	ttl := req.TTL
	if ttl <= 0 {
		ttl = 60
	}
	if maxTTL > 0 {
		ttl = min(ttl, maxTTL)
	}

	// A delegated token never ends later than the token that made it
	// (P0-7, D1): a longer request, or the default, is shortened and
	// expires_in says the real lifetime. The cap is the giver's exp itself,
	// passed to Issue, so it holds at every depth (each giver's exp is
	// already capped by its own source) and a clock second cannot slip it.
	// No time left is refused here; behind ValMw an expired token never
	// gets this far, so this is a second check, not the main one.
	if delegatorClaims.Exp <= time.Now().Unix() {
		s.recordExpiredDelegator(delegatorClaims, req.DelegateTo)
		return nil, ErrDelegatorExpired
	}

	// Issue delegated token
	issResp, err := s.tknSvc.Issue(token.IssueReq{
		Sub:        req.DelegateTo,
		Aud:        delegatorClaims.Aud,
		Scope:      req.Scope,
		TaskId:     delegatorClaims.TaskId,
		OrchId:     delegatorClaims.OrchId,
		TTL:        ttl,
		DelegChain: chain,
		ChainHash:  chainHash,
		NotAfter:   delegatorClaims.Exp,
		Cnf:        receiverCnf,
		// The record, not the giver's claim: the same-app check above compared
		// the records, so the token names exactly the app that check allowed,
		// and removing that app stops it (ADR 030). A giver with no record
		// (registered before a broker restart) was already refused there.
		AppId: giver.AppID,
	})
	if errors.Is(err, token.ErrNotAfterPassed) {
		// The giver's last second ran out between the check above and Issue.
		s.recordExpiredDelegator(delegatorClaims, req.DelegateTo)
		return nil, ErrDelegatorExpired
	}
	if err != nil {
		return nil, fmt.Errorf("issue delegated token: %w", err)
	}

	// One entry, filed under the receiver; a search by the giver finds it by the
	// name in the detail (audit.HandOff). The entry's own task is the one that
	// started the chain, which can be neither agent's, so both are named. A record's
	// task is always the one in the agent's ID: identity.IdSvc.Register makes both
	// from the launch token's task, and nothing changes the record's task later.
	// requested_ttl is what the caller sent, 0 when it sent none; ttl is what the
	// receiver got, so a request that was cut short can be seen. jti is the new
	// token, which the operator can cancel by that ID; giver_jti is the token it
	// was made from, which leads back up the chain one entry at a time.
	if s.auditLog != nil {
		s.auditLog.Record(audit.EventDelegationCreated, req.DelegateTo, delegatorClaims.TaskId, delegatorClaims.OrchId,
			fmt.Sprintf("%s scope=%s depth=%d requested_ttl=%d ttl=%d giver_task=%s receiver_task=%s jti=%s giver_jti=%s",
				audit.HandOff(delegatorClaims.Sub, req.DelegateTo), audit.Values(req.Scope, " "), currentDepth+1,
				req.TTL, issResp.ExpiresIn, audit.Value(giver.TaskID), audit.Value(receiver.TaskID),
				issResp.Claims.Jti, delegatorClaims.Jti),
			audit.WithOutcome("success"), audit.WithDelegDepth(currentDepth+1), audit.WithDelegChainHash(chainHash))
	}

	obs.Ok("DELEG", "DelegSvc", "delegation created",
		"from="+delegatorClaims.Sub, "to="+req.DelegateTo, fmt.Sprintf("scope=%v", req.Scope))

	return &DelegResp{
		AccessToken:     issResp.AccessToken,
		ExpiresIn:       issResp.ExpiresIn,
		DelegationChain: chain,
	}, nil
}

// signRecord signs the delegation record content (Agent + Scope +
// DelegatedAt) with the broker's Ed25519 private key and returns
// the hex-encoded signature.
func (s *DelegSvc) signRecord(rec token.DelegRecord) string {
	// Canonical content: agent|scope_csv|timestamp_rfc3339
	content := rec.Agent + "|" + scopeCSV(rec.Scope) + "|" + rec.DelegatedAt.Format(time.RFC3339Nano)
	sig := ed25519.Sign(s.signingKey, []byte(content))
	return hex.EncodeToString(sig)
}

// scopeCSV joins scope strings with commas for canonical signing input.
func scopeCSV(scopes []string) string {
	result := ""
	for i, s := range scopes {
		if i > 0 {
			result += ","
		}
		result += s
	}
	return result
}

// computeChainHash returns the hex-encoded SHA-256 hash of the
// JSON-serialized delegation chain.
func computeChainHash(chain []token.DelegRecord) (string, error) {
	data, err := json.Marshal(chain)
	if err != nil {
		return "", err
	}
	h := sha256.Sum256(data)
	return hex.EncodeToString(h[:]), nil
}
