// SPDX-License-Identifier: LicenseRef-PolyForm-Internal-Use-1.0.0

// Package revoke provides four-level token revocation for the AgentWrit
// broker.
//
// Revocation operates at four granularity levels:
//
//   - token: revoke a single token by its JTI.
//   - agent: revoke all tokens belonging to a SPIFFE agent ID, and every
//     token handed on through that agent, at any depth. With app:<app id> as
//     the target: the app's own tokens and every token of its agents.
//   - task:  revoke all tokens of a task's agents in one app, and every token
//     whose access passed through one of them, as giver or receiver, at any
//     depth. Apps pick their own task names, so the cancel names the app.
//   - chain: revoke a root agent's own token and every token handed down
//     from it, by the root delegator's agent ID.
//
// Revocation entries are stored in memory and checked by [RevSvc.IsRevoked]
// during middleware validation (see [authz.ValMw]). When a [RevocationStore]
// is provided, entries are written through to SQLite so they survive broker
// restarts. On startup, [RevSvc.LoadFromEntries] rebuilds in-memory state
// from the persisted records.
package revoke

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync"

	"github.com/devonartis/agentwrit/internal/identity"
	"github.com/devonartis/agentwrit/internal/obs"
	"github.com/devonartis/agentwrit/internal/token"
)

// RevocationStore is the optional persistence backend for revocations.
type RevocationStore interface {
	SaveRevocation(level, target string) error
}

// Sentinel errors returned by [RevSvc.Revoke], [RevSvc.RevokeTask] and
// [RevSvc.RevokeByJTI].
//
// ErrNotSaved means the database write failed. Handlers turn it into a 503
// so the caller knows the cancel is not permanent and must be retried; it is
// never allowed to read as success, because after a restart the cancel list
// is rebuilt from the database only (P0-1). The store's own message, which can
// hold file paths, stays in the broker log and never reaches a caller.
var (
	ErrInvalidLevel  = errors.New("invalid revocation level")
	ErrMissingTarget = errors.New("missing revocation target")
	ErrNotSaved      = errors.New("revocation not saved")
	ErrMissingApp    = errors.New("missing app for a task revocation")
)

// RevSvc maintains in-memory revocation lists at four levels (token, agent,
// task, chain). All methods are safe for concurrent use.
//
// mu is never held during a save: [RevSvc.IsRevoked] runs for every request
// that carries a token, so one slow save would stop the whole broker.
type RevSvc struct {
	mu     sync.RWMutex
	tokens map[string]bool  // JTI → revoked
	agents map[string]bool  // agent SPIFFE ID → revoked
	tasks  map[appTask]bool // app and task_id → revoked
	// taskNames holds every canceled task_id whatever its app, for tokens that
	// name no app (see taskCanceled).
	taskNames map[string]bool
	chains    map[string]bool // root delegator agent ID → revoked
	store     RevocationStore

	// byJTI makes [RevSvc.RevokeByJTI] save one token at a time, so a crowd of
	// renewing agents is one waiting save to the database, not hundreds, and
	// the operator's Revoke, which does not take it, gets its turn quickly.
	// saving holds the tokens being saved or waiting for that, guarded by mu.
	// Each channel is closed when its token's outcome is known.
	byJTI  sync.Mutex
	saving map[string]chan struct{}
}

// appTask is one app's task. An empty app is a cancel saved before cancels named
// one (ADR 031): it stops the task in every app, as it did when it was given.
type appTask struct{ app, task string }

// NewRevSvc returns an empty revocation service ready for use. If store is
// non-nil, every Revoke call writes through to the persistence backend.
func NewRevSvc(store RevocationStore) *RevSvc {
	if store == nil {
		panic("rev_svc: RevocationStore must not be nil")
	}
	return &RevSvc{
		tokens:    make(map[string]bool),
		agents:    make(map[string]bool),
		tasks:     make(map[appTask]bool),
		taskNames: make(map[string]bool),
		chains:    make(map[string]bool),
		store:     store,
		saving:    make(map[string]chan struct{}),
	}
}

// IsRevoked checks whether the given token claims match any active
// revocation entry. It checks all four levels in order: token (JTI),
// agent (subject, any earlier holder in the delegation chain, or the app the
// agent belongs to), task (task_id, or the task of the subject or any earlier
// holder, in the app the token names), and chain (the root of the token's
// delegation tree).
// It returns true if any match is found.
//
// It waits only when this same token is being released or renewed right now
// and is not canceled yet. Until that save ends either answer could be wrong:
// "not revoked" would accept a token that is about to be replaced, "revoked"
// would refuse a token that stays valid if the save fails.
func (s *RevSvc) IsRevoked(claims *token.TknClaims) bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for known := s.saving[claims.Jti]; known != nil && !s.tokens[claims.Jti]; known = s.saving[claims.Jti] {
		s.mu.RUnlock()
		<-known
		s.mu.RLock()
	}

	// Check token-level (JTI)
	if s.tokens[claims.Jti] {
		return true
	}

	// Check agent-level: the subject, and every agent that handed this access
	// on. Canceling an agent in the middle of a chain must also stop what it
	// passed further down (private #43). The chain is inside the signed token,
	// so nothing extra is stored and the saved agent entry still works after a
	// restart.
	if s.agents[claims.Sub] {
		return true
	}
	for _, rec := range claims.DelegChain {
		if s.agents[rec.Agent] {
			return true
		}
	}

	// Check the app the agent belongs to (ADR 030). Removing an app saves one
	// agent-level entry for app:<id> (app.AppSvc.DeregisterApp), which matches
	// the app's own tokens by subject above; here it also stops its agents and
	// what they handed on, because every such token names the app. The agents
	// are not looked up: their records are lost at a restart and their tokens
	// are not. The entry works the same when the operator cancels app:<id>
	// directly. A token issued before the claim existed names no app and is not
	// matched; the operator cancels that agent by its ID.
	if claims.AppId != "" && s.agents["app:"+claims.AppId] {
		return true
	}

	// Check task-level. The same function names the tasks in the audit log, so
	// the refusal and the log cannot disagree.
	if len(s.canceledTasks(claims)) > 0 {
		return true
	}

	// Check chain-level: the operator names the root of a tree. A handed-on
	// token's root is the first entry in its chain. A token with no chain is
	// the start of its own tree, so the root agent's own token is canceled
	// with the rest (private #27). Naming an agent in the middle of a chain
	// does not reach what it was handed or passed on from that: the agent
	// level above does.
	root := claims.Sub
	if len(claims.DelegChain) > 0 {
		root = claims.DelegChain[0].Agent
	}
	return s.chains[root]
}

// CanceledTasks names every canceled task that covers the token, also when
// another cancel stopped it first. It implements [token.Revoker] and is called
// only for a token already refused, to write the audit entry: the operator who
// canceled a task searches the log for that task, and a handed-on token names
// another one.
func (s *RevSvc) CanceledTasks(claims *token.TknClaims) []string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.canceledTasks(claims)
}

// canceledTasks looks at the token's task and the task of every agent the
// access passed through (ADR 033), and returns each canceled one once. The
// caller holds mu. A handed-on token names only the task of the agent that
// started the chain; the others are in the agents' IDs, so this also covers
// tokens issued before the rule. The token's own app counts for every holder,
// because access is handed on only inside one app (deleg.DelegSvc.Delegate).
// [RevSvc.IsRevoked] runs this on every request that carries a token, so no ID
// is parsed while no task is canceled.
//
// An ID that is not an agent's names no task and never matches: operator and
// app tokens have such a subject, and for them a task cancel means nothing.
func (s *RevSvc) canceledTasks(claims *token.TknClaims) []string {
	if len(s.tasks) == 0 {
		return nil
	}
	var found []string
	check := func(task string) {
		if s.taskCanceled(claims.AppId, task) && !slices.Contains(found, task) {
			found = append(found, task)
		}
	}
	if claims.TaskId != "" {
		check(claims.TaskId)
	}
	checkAgent := func(agentID string) {
		if _, task, _, err := identity.ParseSpiffeId(agentID); err == nil {
			check(task)
		}
	}
	for _, rec := range claims.DelegChain {
		checkAgent(rec.Agent)
	}
	checkAgent(claims.Sub)
	return found
}

// taskCanceled is for canceledTasks, whose caller holds mu. An agent token issued
// before tokens named their app has none, so nobody can say whose task it is:
// any app's cancel of that task name stops it. Stopping too much is safer than
// missing one, and such tokens end with their session.
func (s *RevSvc) taskCanceled(app, task string) bool {
	return s.tasks[appTask{app, task}] || s.tasks[appTask{"", task}] || (app == "" && s.taskNames[task])
}

// Revoke adds a revocation entry at the specified level for the given
// target. Valid levels are "token", "agent", and "chain". The target is the
// JTI, SPIFFE ID, or root agent ID respectively. A task has its own method,
// [RevSvc.RevokeTask]: here "task" is refused with [ErrMissingApp], so that no
// caller cancels a task in every app by leaving the app out.
// It returns the count of entries affected (always 1 on success) and an
// error if the level is invalid or the target is empty.
//
// Called by: the operator's cancel route (POST /v1/revoke, scope
// admin:revoke:*) and the heartbeat monitor. The operator is reaching for
// this in an emergency, so the entry is marked in memory FIRST and stays
// marked even when the save fails: blocked until the next restart is better
// than not blocked. In that case it returns 0 and [ErrNotSaved] so the
// caller can say "not permanent, retry". A retry is safe, because the store
// ignores a duplicate entry. Compare [RevSvc.RevokeByJTI], which orders
// these steps the other way round on purpose.
func (s *RevSvc) Revoke(level, target string) (int, error) {
	if target == "" {
		return 0, ErrMissingTarget
	}
	if level == "task" {
		return 0, ErrMissingApp
	}

	if !s.mark(level, target) {
		return 0, ErrInvalidLevel
	}
	return s.save(level, target)
}

// RevokeTask cancels one app's task: its agents, what they were handed and what
// they handed on (ADR 031, ADR 033). Another app's task of the same name keeps
// working. Like [RevSvc.Revoke] it marks memory first and keeps the mark when
// the save fails.
//
// Called by: the operator's cancel route, which checks that the app exists; an
// unknown app is not noticed here.
//
// It is saved as level "task", target <app>/<task>. Neither an app ID
// (app.AppSvc.RegisterApp) nor a task (one segment of an agent ID) can hold a
// slash. A broker from before this reads the entry as a task of that whole name,
// which no agent has, so it stops nobody there.
func (s *RevSvc) RevokeTask(app, task string) (int, error) {
	if task == "" {
		return 0, ErrMissingTarget
	}
	if app == "" {
		return 0, ErrMissingApp
	}
	target := app + "/" + task
	s.mark("task", target)
	return s.save("task", target)
}

// HoldTask stops the tokens that name this app and task, in memory only. The
// cancel route calls it before it looks the app up, because an app that keeps
// the database busy could otherwise hold off its own cancel, and then calls
// [RevSvc.RevokeTask] to finish. If the app turns out not to exist the entry
// stays until a restart. For a mistyped app it stops nobody, and tokens that name
// no app are left out so that this stays true. It does stop agents whose app is
// missing only because the database was replaced, which is what the operator
// asked for. An empty app would mean every app, so it does nothing.
func (s *RevSvc) HoldTask(app, task string) {
	if app == "" {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.tasks[appTask{app, task}] = true
}

// save writes an entry that is already in memory.
func (s *RevSvc) save(level, target string) (int, error) {
	if s.store != nil {
		if err := s.store.SaveRevocation(level, target); err != nil {
			obs.Warn("REVOKE", "svc", "persistence failed", "level="+level, "target="+target, "err="+err.Error())
			return 0, fmt.Errorf("%w: %w", ErrNotSaved, err)
		}
	}
	return 1, nil
}

// mark puts an entry in memory. It reports false for an unknown level.
func (s *RevSvc) mark(level, target string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	switch level {
	case "token":
		s.tokens[target] = true
	case "agent":
		s.agents[target] = true
	case "task":
		s.markTask(target)
	case "chain":
		s.chains[target] = true
	default:
		return false
	}
	return true
}

// markTask reads a task entry in its saved form. The caller holds mu. No slash
// means it was saved before cancels named the app. A target mistyped back then
// may hold one. "/x" stays a task of that whole name, which no agent has: split,
// its empty app would mean every app. "y/x" names no real app, so it reaches only
// old tokens on task x that name none (taskCanceled).
func (s *RevSvc) markTask(target string) {
	app, task, named := strings.Cut(target, "/")
	if !named || app == "" {
		app, task = "", target
	}
	s.tasks[appTask{app, task}] = true
	s.taskNames[task] = true
}

// RevokeByJTI revokes a single token by its JTI. This implements
// [token.Revoker] so RevSvc can be wired into TknSvc for revocation
// checks inside Verify() and Renew().
//
// Called by: token release (POST /v1/token/release) and renewal. Unlike
// [RevSvc.Revoke] it SAVES FIRST and marks memory only if the save worked.
// The holder asked for this cancel itself, so nobody is in danger if it
// fails; leaving the token valid lets the caller retry. Marking memory first
// would make the retry fail with 401 and cut a healthy agent off because of a
// busy disk. Returns [ErrNotSaved] when the save fails.
//
// Copies of one request can pass the token check together. They take turns
// here, and only the first to be saved gets nil. The others, and one whose
// token the operator canceled meanwhile, get [token.ErrTokenRevoked]: a
// renewal then hands out nothing, a release has nothing left to do. The entry
// is saved even then, because the one in memory may be an operator's cancel
// that was not saved; if this save fails too, the error is both.
func (s *RevSvc) RevokeByJTI(jti string) error {
	if jti == "" {
		return ErrMissingTarget
	}
	// Deferred, also inside saveInTurn: net/http recovers a panic in a save and
	// the broker runs on, so the token and the queue must not stay locked.
	defer s.startSaving(jti)()
	err := s.saveInTurn(jti)

	s.mu.Lock()
	revoked := s.tokens[jti]
	if err == nil {
		s.tokens[jti] = true
	}
	s.mu.Unlock()

	if err != nil {
		obs.Warn("REVOKE", "svc", "persistence failed", "level=token", "target="+jti, "err="+err.Error())
		err = fmt.Errorf("%w: %w", ErrNotSaved, err)
	}
	if revoked {
		return errors.Join(token.ErrTokenRevoked, err)
	}
	return err
}

// startSaving lists the token as being saved, after any other save of it has
// ended. It is listed before it queues, so a check of it waits from here on.
// The caller must call the returned function when the outcome is in memory.
func (s *RevSvc) startSaving(jti string) (done func()) {
	outcome := make(chan struct{})
	s.mu.Lock()
	defer s.mu.Unlock()
	for known := s.saving[jti]; known != nil; known = s.saving[jti] {
		s.mu.Unlock()
		<-known
		s.mu.Lock()
	}
	s.saving[jti] = outcome
	return func() {
		s.mu.Lock()
		defer s.mu.Unlock()
		delete(s.saving, jti)
		close(outcome)
	}
}

func (s *RevSvc) saveInTurn(jti string) error {
	s.byJTI.Lock()
	defer s.byJTI.Unlock()
	return s.store.SaveRevocation("token", jti)
}

// LoadFromEntries populates the in-memory revocation maps from a slice
// of level/target pairs. Called at broker startup after loading from SQLite.
func (s *RevSvc) LoadFromEntries(entries []struct{ Level, Target string }) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, e := range entries {
		switch e.Level {
		case "token":
			s.tokens[e.Target] = true
		case "agent":
			s.agents[e.Target] = true
		case "task":
			s.markTask(e.Target)
		case "chain":
			s.chains[e.Target] = true
		}
	}
}
