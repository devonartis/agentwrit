// SPDX-License-Identifier: LicenseRef-PolyForm-Internal-Use-1.0.0

package main

import (
	"context"
	"time"

	"github.com/devonartis/agentwrit/internal/audit"
)

// startAuditRetry retries held audit entries on a timer, so a recovered
// database catches up with no traffic. The returned stop ends the timer and
// returns only when no retry is running; call it before closing the store. A
// retry already running finishes first, so the caller bounds the wait (see
// finishAudit).
func startAuditRetry(al *audit.AuditLog, every time.Duration) (stop func()) {
	quit := make(chan struct{})
	done := make(chan struct{})
	go func() {
		defer close(done)
		ticker := time.NewTicker(every)
		defer ticker.Stop()
		for {
			select {
			case <-quit:
				return
			case <-ticker.C:
				al.Flush(context.Background())
			}
		}
	}()
	return func() {
		close(quit)
		<-done
	}
}

// finishAudit stops the retry and makes the last attempt to save held entries,
// giving up when ctx ends even if a write never returns. It reports how many
// entries are still unsaved, and whether the store is idle and safe to close.
func finishAudit(ctx context.Context, al *audit.AuditLog, stopRetry func()) (unsaved int, idle bool) {
	done := make(chan struct{})
	go func() {
		defer close(done)
		stopRetry()
		al.Flush(ctx)
	}()
	select {
	case <-done:
		idle = true
	case <-ctx.Done():
	}
	return al.Unsaved(), idle
}
