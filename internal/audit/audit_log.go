// SPDX-License-Identifier: LicenseRef-PolyForm-Internal-Use-1.0.0

// Package audit provides a tamper-evident, hash-chain audit trail with
// automatic PII sanitization.
//
// Every event recorded via [AuditLog.Record] is assigned a monotonically
// increasing ID, timestamped in UTC, sanitized for sensitive keywords
// (secret, password, private_key, token_value), and linked to the
// previous event via a SHA-256 hash chain. The genesis event's PrevHash
// is 64 zero characters. Entries saved by earlier releases used another hash
// rule. The broker checks both at every start; see [AuditLog.Check].
//
// Events can be queried by agent, task, event type, and time range using
// [AuditLog.Query] with pagination support (offset + limit).
//
// An entry that cannot be saved is not skipped. It stays in memory and is saved
// later, before anything newer, so the saved log never has a hole. See
// [AuditLog.Unsaved] for what the operator is told.
//
// All methods are safe for concurrent use.
package audit

import (
	"cmp"
	"context"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/devonartis/agentwrit/internal/obs"
)

// Event type constants for the audit trail. These are the security-relevant
// events that an auditor or SIEM would query. Auth failures and scope
// violations are the ones that matter most for incident response.
const (
	EventAdminAuth                      = "admin_auth"
	EventAdminAuthFailed                = "admin_auth_failed"
	EventLaunchTokenIssued              = "launch_token_issued"
	EventLaunchTokenDenied              = "launch_token_denied"
	EventLaunchTokenReused              = "launch_token_reused" // a used launch token presented again, likely leaked (NEW-BP-A8); see identity.IdSvc.auditLaunchTokenReuse
	EventAgentRegistered                = "agent_registered"
	EventRegistrationViolation          = "registration_policy_violation"
	EventTokenIssued                    = "token_issued"
	EventTokenRevoked                   = "token_revoked"
	EventTokenRenewed                   = "token_renewed"
	EventTokenReleased                  = "token_released"
	EventTokenRenewalFailed             = "token_renewal_failed"
	EventKeyProofFailed                 = "key_proof_failed" // renew, release or delegate refused: no valid proof of the agent's key (P0-2); see authz.KeyProofChecker
	EventDelegationCreated              = "delegation_created"
	EventResourceAccessed               = "resource_accessed"
	EventTokenAuthFailed                = "token_auth_failed"
	EventTokenRevokedAccess             = "token_revoked_access"
	EventScopeViolation                 = "scope_violation"
	EventScopeCeilingExceeded           = "scope_ceiling_exceeded"
	EventDelegationAttenuationViolation = "delegation_attenuation_violation"
	EventScopesCeilingUpdated           = "scopes_ceiling_updated"

	EventAppRegistered         = "app_registered"
	EventAppRegistrationDenied = "app_registration_denied" // the operator's new app was refused; own type so that app_registered always means an app exists
	EventAppAuthenticated      = "app_authenticated"
	EventAppAuthFailed         = "app_auth_failed"
	EventAppUpdated            = "app_updated"
	EventAppUpdateDenied       = "app_update_denied" // the operator's change to an app was refused
	EventAppDeregistered       = "app_deregistered"
	EventAppRateLimited        = "app_rate_limited"

	// Written by the broker itself at startup, see AuditLog.Check.
	EventLogSealed      = "audit_log_sealed"
	EventLogCheckFailed = "audit_log_check_failed"
)

// AuditEvent is a single entry in the audit trail. The broker never changes a
// recorded entry. The Hash field chains to PrevHash of the subsequent event,
// creating a tamper-evident sequence.
type AuditEvent struct {
	ID               string    `json:"id"`
	Timestamp        time.Time `json:"timestamp"`
	EventType        string    `json:"event_type"`
	AgentID          string    `json:"agent_id,omitempty"`
	TaskID           string    `json:"task_id,omitempty"`
	OrchID           string    `json:"orch_id,omitempty"`
	Detail           string    `json:"detail"`
	Resource         string    `json:"resource,omitempty"`
	Outcome          string    `json:"outcome,omitempty"`
	DelegDepth       int       `json:"deleg_depth,omitempty"`
	DelegChainHash   string    `json:"deleg_chain_hash,omitempty"`
	BytesTransferred int64     `json:"bytes_transferred,omitempty"`
	Hash             string    `json:"hash"`
	PrevHash         string    `json:"prev_hash"`
}

// RecordOption is a functional option for adding structured fields to an
// audit event. Pass zero or more options to [AuditLog.Record].
type RecordOption func(*AuditEvent)

// WithResource sets the resource field on an audit event.
func WithResource(r string) RecordOption { return func(e *AuditEvent) { e.Resource = r } }

// WithOutcome sets the outcome field (e.g. "success", "denied") on an audit event.
func WithOutcome(o string) RecordOption { return func(e *AuditEvent) { e.Outcome = o } }

// WithDelegDepth sets the delegation depth on an audit event.
func WithDelegDepth(d int) RecordOption { return func(e *AuditEvent) { e.DelegDepth = d } }

// WithDelegChainHash sets the delegation chain hash on an audit event.
func WithDelegChainHash(h string) RecordOption { return func(e *AuditEvent) { e.DelegChainHash = h } }

// WithBytesTransferred sets the bytes transferred on an audit event.
func WithBytesTransferred(b int64) RecordOption {
	return func(e *AuditEvent) { e.BytesTransferred = b }
}

// QueryFilters defines optional filters for [AuditLog.Query]. Zero-value
// fields are ignored. Limit defaults to 100 and is capped at 1000. AgentID also
// finds the hand-offs that agent gave, and TaskID also finds uses of a revoked
// token that a cancel of that task covers (named_in_detail.go).
type QueryFilters struct {
	AgentID   string
	TaskID    string
	EventType string
	Outcome   string
	Since     *time.Time
	Until     *time.Time
	Limit     int
	Offset    int
}

// AuditStore is the persistence interface for audit events. Implementations
// must be safe for concurrent use.
type AuditStore interface {
	SaveAuditEvent(AuditEvent) error
}

// AuditLog maintains an append-only, hash-chained sequence of
// [AuditEvent] entries in memory. Create one with [NewAuditLog].
type AuditLog struct {
	mu       sync.RWMutex
	events   []AuditEvent
	prevHash string
	counter  int
	store    AuditStore
	// saved counts the entries at the start of events that are in the store;
	// the ones after it are waiting to be saved.
	saved int
	// failing is set from a failed save until everything is saved, so the log
	// line is written once per outage.
	failing bool
	// unsaved mirrors len(events)-saved so Unsaved never waits for mu, which is
	// held during a write: shutdown must be able to report it on a hung disk.
	unsaved atomic.Int64
	// problems is set once, by Check.
	problems atomic.Int64
}

// saveBatch bounds how many waiting entries are saved while the lock is held
// once. Requests still wait for that batch, so on a slow disk the wait is long.
const saveBatch = 100

// NewAuditLog returns an empty audit log with an optional persistence store.
// Pass nil for store to use memory-only mode. The genesis PrevHash is
// initialized to 64 zero characters.
func NewAuditLog(store AuditStore) *AuditLog {
	return &AuditLog{
		events:   make([]AuditEvent, 0),
		prevHash: genesisHash,
		store:    store,
	}
}

// NewAuditLogWithEvents rebuilds an audit log from a set of existing events,
// typically loaded from SQLite on broker startup. It puts them in number order
// itself and does not rely on the caller's: in SQLite the order also depends on
// whether an id is stored as text or as bytes, and an id out of place would send
// the numbering back to ids that are taken. New events continue after the highest
// number: by number and not by count, because a database with a missing entry
// would otherwise be given ids it already has. Pass nil for store to use
// memory-only mode.
//
// An event whose id is not one a broker writes, or whose number is more than
// maxGap above the one before it, goes in front of all others. Its
// place must be the same at every start, also after new events are added. If it
// were last, new events would be loaded in front of it, and each start would
// find more problems than the one before. One exception: an id just over maxGap
// ahead moves behind the others once new events have brought it within reach.
func NewAuditLogWithEvents(store AuditStore, events []AuditEvent) *AuditLog {
	al := &AuditLog{
		events:   make([]AuditEvent, 0, len(events)),
		prevHash: genesisHash,
		store:    store,
		saved:    len(events),
	}
	if !slices.IsSortedFunc(events, byNumber) {
		events = slices.Clone(events)
		slices.SortStableFunc(events, byNumber)
	}
	var misnamed []AuditEvent
	for _, e := range events {
		if n := entryNumber(e.ID); n > 0 && n-al.counter <= maxGap {
			al.events = append(al.events, e)
			al.counter = n
		} else {
			misnamed = append(misnamed, e)
		}
	}
	if len(misnamed) > 0 {
		al.events = append(misnamed, al.events...)
	}
	if n := len(al.events); n > 0 {
		al.prevHash = al.events[n-1].Hash
	}
	return al
}

// entryID is the id Record gives entry number n.
func entryID(n int) string { return fmt.Sprintf("evt-%06d", n) }

// maxGap is the most ids that can be missing between two entries. Without a limit
// one row with a number near the highest an int holds would use up all numbers.
// Early releases lost an id for each failed save, so real gaps are far smaller.
const maxGap = 1_000_000_000

// byNumber orders ids entryID made by their number, without parsing them. Other
// ids get a fixed place too.
func byNumber(a, b AuditEvent) int {
	return cmp.Or(cmp.Compare(len(a.ID), len(b.ID)), strings.Compare(a.ID, b.ID))
}

// entryIDForm is the form of entryID.
var entryIDForm = regexp.MustCompile(`^evt-(?:[0-9]{6}|[1-9][0-9]{6,})$`)

// entryNumber is the number in an id entryID made, or 0 for any other text.
func entryNumber(id string) int {
	if !entryIDForm.MatchString(id) {
		return 0
	}
	n, err := strconv.Atoi(strings.TrimPrefix(id, "evt-"))
	if err != nil { // more than an int holds
		return 0
	}
	return n
}

// Record appends a new event to the audit log. The detail string is
// automatically sanitized to redact known sensitive keywords. Caller-chosen
// values in detail must already be formatted with [Value] or [Values];
// unprintable characters in any text field are escaped here. The event's
// Hash covers every other field, including the hash of the entry before it.
func (a *AuditLog) Record(eventType, agentID, taskID, orchID, detail string, opts ...RecordOption) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.record(eventType, agentID, taskID, orchID, detail, opts...)
}

// record is Record for a caller that holds mu.
func (a *AuditLog) record(eventType, agentID, taskID, orchID, detail string, opts ...RecordOption) {
	a.counter++
	sanitized := sanitizePII(detail)

	evt := AuditEvent{
		ID:        entryID(a.counter),
		Timestamp: time.Now().UTC(),
		EventType: eventType,
		AgentID:   agentID,
		TaskID:    taskID,
		OrchID:    orchID,
		Detail:    sanitized,
		PrevHash:  a.prevHash,
	}

	// Apply functional options for structured fields
	for _, opt := range opts {
		opt(&evt)
	}

	// Before hashing, so what is saved is what the hash covers. Saved entries
	// from earlier versions are loaded as they are and never rewritten.
	for _, f := range []*string{&evt.EventType, &evt.AgentID, &evt.TaskID, &evt.OrchID, &evt.Detail,
		&evt.Resource, &evt.Outcome, &evt.DelegChainHash} {
		*f = printable(*f)
	}

	evt.Hash = computeHash(evt)
	a.prevHash = evt.Hash
	a.events = append(a.events, evt)
	a.countUnsaved()

	// Count event by type in Prometheus
	obs.AuditEventsTotal.WithLabelValues(eventType).Inc()

	// A failed save does not fail the caller's action: the entry is kept and
	// retried (see Unsaved).
	a.saveWaiting(context.Background())
}

// Flush saves the entries that are waiting, stopping at the first failure or
// when ctx ends. It cannot interrupt a write already under way. The broker
// calls it on a timer, so a recovered database catches up without new traffic,
// and once at shutdown.
func (a *AuditLog) Flush(ctx context.Context) {
	for {
		a.mu.Lock()
		progressed := a.saveWaiting(ctx)
		waiting := a.store != nil && a.saved < len(a.events)
		a.mu.Unlock()
		if !progressed || !waiting {
			return
		}
	}
}

// Unsaved is the number of entries held in memory only. Above zero, those
// entries are lost if the broker stops before a save succeeds. Read by
// GET /v1/health and at shutdown. It does not wait for a write in progress.
func (a *AuditLog) Unsaved() int {
	return int(a.unsaved.Load())
}

// countUnsaved publishes the number of waiting entries. The caller holds mu.
func (a *AuditLog) countUnsaved() {
	if a.store == nil {
		return
	}
	n := len(a.events) - a.saved
	a.unsaved.Store(int64(n))
	obs.AuditUnsavedEvents.Set(float64(n))
}

// saveWaiting saves waiting entries oldest first, at most saveBatch of them,
// and reports whether any were saved. Order matters: an entry is never saved
// before the one it chains to. Logs only when saving starts to fail and when
// it has caught up; the store logs each failed attempt. The caller holds mu.
func (a *AuditLog) saveWaiting(ctx context.Context) bool {
	if a.store == nil {
		return false
	}
	done := 0
	for done < saveBatch && a.saved < len(a.events) && ctx.Err() == nil {
		evt := a.events[a.saved]
		if err := a.store.SaveAuditEvent(evt); err != nil {
			if !a.failing {
				a.failing = true
				obs.Fail("audit", "persist", "audit entries are not being saved; held in memory and retried",
					"first_unsaved="+evt.ID, "error="+err.Error())
			}
			break
		}
		a.saved++
		done++
		a.countUnsaved()
	}
	if a.failing && a.saved == len(a.events) {
		a.failing = false
		// Fail, not Ok: the quiet level shows only Fail, and whoever saw the
		// outage start must see it end.
		obs.Fail("audit", "persist", "audit entries are saved again")
	}
	return done > 0
}

// Query returns audit events matching the given [QueryFilters] and the
// total count of matching events before pagination. Events are returned
// in insertion order. If no events match, the slice is nil and total is 0.
func (a *AuditLog) Query(filters QueryFilters) ([]AuditEvent, int) {
	var agent agentSearch
	if filters.AgentID != "" {
		agent = searchFor(filters.AgentID)
	}

	a.mu.RLock()
	defer a.mu.RUnlock()

	// Without a filter the page is taken straight from the log. An export asks for
	// every page of it, and copying the whole log each time would hold up Record.
	filter := filters
	filter.Limit, filter.Offset = 0, 0
	matched := a.events
	if filter != (QueryFilters{}) {
		matched = a.matching(filters, agent)
	}

	total := len(matched)

	// Apply offset
	if filters.Offset > 0 {
		if filters.Offset >= len(matched) {
			return nil, total
		}
		matched = matched[filters.Offset:]
	}

	// Apply limit
	limit := filters.Limit
	if limit <= 0 {
		limit = 100
	}
	if limit > 1000 {
		limit = 1000
	}
	if len(matched) > limit {
		matched = matched[:limit]
	}
	if len(matched) == 0 {
		return nil, total
	}

	// A copy, so that a caller cannot reach the log itself.
	return slices.Clone(matched), total
}

// matching returns the events that fit the filters. agent is searchFor of
// the agent in them, which Query builds before it takes mu. The caller holds mu.
func (a *AuditLog) matching(filters QueryFilters, agent agentSearch) []AuditEvent {
	var matched []AuditEvent
	for _, evt := range a.events {
		if filters.AgentID != "" && !agent.matches(evt) {
			continue
		}
		if filters.TaskID != "" && !aboutTask(evt, filters.TaskID) {
			continue
		}
		if filters.EventType != "" && evt.EventType != filters.EventType {
			continue
		}
		if filters.Outcome != "" && evt.Outcome != filters.Outcome {
			continue
		}
		if filters.Since != nil && evt.Timestamp.Before(*filters.Since) {
			continue
		}
		if filters.Until != nil && evt.Timestamp.After(*filters.Until) {
			continue
		}
		matched = append(matched, evt)
	}
	return matched
}

// Events returns a copy of all audit events in insertion order. This
// method is primarily intended for testing.
func (a *AuditLog) Events() []AuditEvent {
	a.mu.RLock()
	defer a.mu.RUnlock()
	result := make([]AuditEvent, len(a.events))
	copy(result, a.events)
	return result
}
