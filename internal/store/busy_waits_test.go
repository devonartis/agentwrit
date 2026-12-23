// SPDX-License-Identifier: LicenseRef-PolyForm-Internal-Use-1.0.0

// Outside package store because it uses package revoke, which reads agent IDs
// with package identity, which imports store.
package store_test

import (
	"context"
	"fmt"
	"path/filepath"
	"testing"
	"time"

	"github.com/devonartis/agentwrit/internal/audit"
	"github.com/devonartis/agentwrit/internal/revoke"
	"github.com/devonartis/agentwrit/internal/store"
)

// Renewals save one at a time and audit entries do too, so behind a hung write
// their waits must not add up: 20 agents would otherwise wait 40 seconds.
func TestStuckDatabase_WaitsDoNotAddUp(t *testing.T) {
	s := store.NewSqlStore()
	if err := s.InitDB(filepath.Join(t.TempDir(), "audit.db")); err != nil {
		t.Fatalf("InitDB: %v", err)
	}
	t.Cleanup(func() { _ = s.Close() })
	revs := revoke.NewRevSvc(s)
	al := audit.NewAuditLog(s)
	release, err := s.HoldTurn()
	if err != nil {
		t.Fatal(err)
	}
	const crowd = 20
	took := make(chan time.Duration, 2*crowd)
	for i := range crowd {
		go func() {
			start := time.Now()
			if revs.RevokeByJTI(fmt.Sprintf("jti-%d", i)) == nil {
				t.Error("a renewal's cancel reported saved while the database is stuck")
			}
			took <- time.Since(start)
		}()
		go func() {
			start := time.Now()
			al.Record(audit.EventTokenRenewed, "a", "", "", fmt.Sprintf("n=%d", i))
			took <- time.Since(start)
		}()
	}
	longest := time.Duration(0)
	deadline := time.After(5 * time.Second)
	for range 2 * crowd {
		select {
		case d := <-took:
			longest = max(longest, d)
		case <-deadline:
			t.Fatal("calls are still waiting after 5 s: their waits add up")
		}
	}
	t.Logf("longest wait behind a hung write: %v", longest)

	// The write ends: the next call works, and nothing recorded meanwhile is lost.
	release()
	if err := revs.RevokeByJTI("after"); err != nil {
		t.Errorf("cancel once the database is free: %v", err)
	}
	if n := al.Unsaved(); n != crowd {
		t.Errorf("unsaved = %d, want %d: refused entries are kept", n, crowd)
	}
	al.Flush(context.Background())
	saved, err := s.LoadAllAuditEvents()
	if err != nil {
		t.Fatal(err)
	}
	if len(saved) != crowd || al.Unsaved() != 0 {
		t.Fatalf("saved %d, unsaved %d, want %d and 0", len(saved), al.Unsaved(), crowd)
	}
	for i, e := range al.Events() {
		if saved[i].ID != e.ID || saved[i].Hash != e.Hash || (i > 0 && saved[i].PrevHash != saved[i-1].Hash) {
			t.Errorf("entry %d: the saved chain is not the recorded one", i)
		}
	}
}
