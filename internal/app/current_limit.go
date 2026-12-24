// SPDX-License-Identifier: LicenseRef-PolyForm-Internal-Use-1.0.0

package app

import (
	"errors"
	"fmt"

	"github.com/devonartis/agentwrit/internal/audit"
	"github.com/devonartis/agentwrit/internal/authz"
	"github.com/devonartis/agentwrit/internal/obs"
	"github.com/devonartis/agentwrit/internal/store"
)

// Refusals of [CurrentLimit]. What the caller is told is up to the route; it
// must not be the text of the returned error, which names the limit.
var (
	ErrAboveLimit = errors.New("scope exceeds the app's current limit")
	ErrRemoved    = errors.New("the app was removed")
	// ErrLimitNotChecked: the app could not be looked up. Nothing is wrong with
	// the caller, so the routes answer 503 and the caller can ask again, with a
	// fresh key proof: the one it sent is used up.
	ErrLimitNotChecked = errors.New("the app's current limit could not be checked")
)

// Lookup reads an app's record; [store.SqlStore] satisfies it.
type Lookup interface {
	GetAppByID(appID string) (*store.AppRecord, error)
}

// CurrentLimit holds an agent's request to its app's limit as it is now, not as
// it was when the agent signed up (ADR 034). It returns the longest lifetime a
// new token may have, in seconds; 0 or less means the app sets none.
//
// Called by: handler.RenewHdl with the whole scope of the token, because a
// renewal copies it, and deleg.DelegSvc with only the scope being handed on.
// Sign-up makes the same check itself (identity.IdSvc.checkApp).
//
// Boundaries:
//   - appID comes from a signed token or the broker's agent record. An empty one
//     (a token issued before tokens named their app, or an agent of no app)
//     has no limit to check.
//   - Nothing is changed or canceled here, so a caller that refuses before it
//     changes anything leaves the agent's own token working until its end.
//   - The caller writes the audit entry. The error text is safe for it: scopes
//     are quoted, and a database error stays in the broker's own log.
func CurrentLimit(apps Lookup, appID string, scope []string) (maxTTL int, err error) {
	if appID == "" {
		return 0, nil
	}
	rec, err := apps.GetAppByID(appID)
	if errors.Is(err, store.ErrAppNotFound) {
		return 0, ErrRemoved
	}
	if err != nil {
		obs.Fail("APP", "CurrentLimit", "app lookup failed", "app_id="+appID, "err="+err.Error())
		return 0, ErrLimitNotChecked
	}
	// The tokens of a removed app are revoked too. This holds in the moment
	// before that, and when the revocation could not be saved.
	if rec.Status != "active" {
		return 0, ErrRemoved
	}
	if !authz.ScopeIsSubset(scope, rec.ScopeCeiling) {
		return 0, fmt.Errorf("%w | requested=%s | app_limit=%s", ErrAboveLimit,
			audit.Values(scope, " "), audit.Values(rec.ScopeCeiling, " "))
	}
	return rec.TokenTTL, nil
}
