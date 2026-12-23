// SPDX-License-Identifier: LicenseRef-PolyForm-Internal-Use-1.0.0

package main

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"

	"github.com/devonartis/agentwrit/internal/audit"
)

type countingStore struct{ calls atomic.Int64 }

func (c *countingStore) SaveAuditEvent(audit.AuditEvent) error {
	c.calls.Add(1)
	return errors.New("database is locked")
}

type stuckStore struct{ release chan struct{} }

func (s stuckStore) SaveAuditEvent(audit.AuditEvent) error {
	<-s.release
	return nil
}

// Once stop returns, the retry must not touch the store again: it is about to
// be closed.
func TestAuditRetry_StopWaits(t *testing.T) {
	c := &countingStore{}
	al := audit.NewAuditLog(c)
	al.Record("e", "", "", "", "d")
	stop := startAuditRetry(al, time.Millisecond)
	for c.calls.Load() < 3 {
		time.Sleep(time.Millisecond)
	}
	stop()
	after := c.calls.Load()
	time.Sleep(20 * time.Millisecond)
	if got := c.calls.Load(); got != after {
		t.Fatalf("%d saves after stop returned", got-after)
	}
}

// A disk that stops answering must not keep the broker from saying how many
// entries it is about to lose.
func TestFinishAudit_GivesUpAtTheDeadline(t *testing.T) {
	s := stuckStore{release: make(chan struct{})}
	al := audit.NewAuditLog(s)
	recorded := make(chan struct{})
	go func() { al.Record("e", "", "", "", "d"); close(recorded) }()
	defer func() { close(s.release); <-recorded }()
	stop := startAuditRetry(al, time.Millisecond)
	time.Sleep(20 * time.Millisecond) // let the retry get stuck behind the save

	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()
	result := make(chan bool, 1)
	var unsaved int
	go func() {
		var done bool
		unsaved, done = finishAudit(ctx, al, stop)
		result <- done
	}()
	select {
	case done := <-result:
		if done || unsaved != 1 {
			t.Fatalf("finishAudit = %d, %v, want 1, false", unsaved, done)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("finishAudit did not return at its deadline")
	}
}
