// SPDX-License-Identifier: LicenseRef-PolyForm-Internal-Use-1.0.0

// Package audit provides a tamper-evident, hash-chain audit trail with
// automatic PII sanitization.
//
// Every event recorded via [AuditLog.Record] is assigned a monotonically
// increasing ID, timestamped in UTC, sanitized for sensitive keywords
// (secret, password, private_key, token_value), and linked to the
// previous event via a SHA-256 hash chain. The genesis event's PrevHash
// is 64 zero characters.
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
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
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
)

// AuditEvent is a single immutable entry in the audit trail. The Hash
// field chains to PrevHash of the subsequent event, creating a
// tamper-evident sequence.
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
		prevHash: "0000000000000000000000000000000000000000000000000000000000000000",
		store:    store,
	}
}

// NewAuditLogWithEvents rebuilds an audit log from a set of existing events,
// typically loaded from SQLite on broker startup. The counter and prevHash are
// derived from the last event in the slice, so new events continue the chain
// seamlessly. The counter is the last event's number, not the slice length: a
// database with a missing entry would otherwise be given ids it already has.
// Pass nil for store to use memory-only mode.
func NewAuditLogWithEvents(store AuditStore, events []AuditEvent) *AuditLog {
	al := &AuditLog{
		events: make([]AuditEvent, len(events)),
		store:  store,
		saved:  len(events),
	}
	copy(al.events, events)

	if len(events) > 0 {
		last := events[len(events)-1]
		al.prevHash = last.Hash
		al.counter = len(events)
		if n, err := strconv.Atoi(strings.TrimPrefix(last.ID, "evt-")); err == nil {
			al.counter = n
		}
	} else {
		al.prevHash = "0000000000000000000000000000000000000000000000000000000000000000"
	}
	return al
}

// Record appends a new event to the audit log. The detail string is
// automatically sanitized to redact known sensitive keywords. Caller-chosen
// values in detail must already be formatted with [Value] or [Values];
// unprintable characters in any text field are escaped here. The event's
// Hash is computed as SHA-256(prevHash | id | timestamp | fields) to
// maintain chain integrity.
func (a *AuditLog) Record(eventType, agentID, taskID, orchID, detail string, opts ...RecordOption) {
	a.mu.Lock()
	defer a.mu.Unlock()

	a.counter++
	sanitized := sanitizePII(detail)

	evt := AuditEvent{
		ID:        fmt.Sprintf("evt-%06d", a.counter),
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
	for _, f := range []*string{&evt.AgentID, &evt.TaskID, &evt.OrchID, &evt.Detail, &evt.Resource} {
		*f = printable(*f)
	}

	// Hash chain: H(prev_hash + event_data)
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
	asGiver := handOffFrom(filters.AgentID)

	a.mu.RLock()
	defer a.mu.RUnlock()

	var matched []AuditEvent

	for _, evt := range a.events {
		if filters.AgentID != "" && !aboutAgent(evt, filters.AgentID, asGiver) {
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

	return matched, total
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

func computeHash(evt AuditEvent) string {
	data := fmt.Sprintf("%s|%s|%s|%s|%s|%s|%s|%s|%s|%s|%d|%s|%d",
		evt.PrevHash, evt.ID, evt.Timestamp.Format(time.RFC3339Nano),
		evt.EventType, evt.AgentID, evt.TaskID, evt.OrchID, evt.Detail,
		evt.Resource, evt.Outcome, evt.DelegDepth, evt.DelegChainHash, evt.BytesTransferred)
	h := sha256.Sum256([]byte(data))
	return hex.EncodeToString(h[:])
}
