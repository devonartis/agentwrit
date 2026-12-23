// SPDX-License-Identifier: LicenseRef-PolyForm-Internal-Use-1.0.0

package store

import (
	"fmt"
	"path/filepath"
	"testing"
	"time"

	"github.com/devonartis/agentwrit/internal/audit"
)

func auditDB(t *testing.T) *SqlStore {
	t.Helper()
	s := NewSqlStore()
	if err := s.InitDB(filepath.Join(t.TempDir(), "audit.db")); err != nil {
		t.Fatalf("InitDB: %v", err)
	}
	t.Cleanup(func() { _ = s.Close() })
	return s
}

func entry(id, hash string) audit.AuditEvent {
	return audit.AuditEvent{ID: id, Timestamp: time.Now().UTC(), EventType: "t", Hash: hash, PrevHash: "p"}
}

// The last loaded entry is the one a restarted broker chains to, so the order
// must be by number, also past six digits.
func TestLoadAllAuditEvents_NumberOrder(t *testing.T) {
	s := auditDB(t)
	for _, id := range []string{"evt-1000000", "evt-999999"} {
		if err := s.SaveAuditEvent(entry(id, id)); err != nil {
			t.Fatalf("save %s: %v", id, err)
		}
	}
	got, err := s.LoadAllAuditEvents()
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if got[0].ID != "evt-999999" || got[1].ID != "evt-1000000" {
		t.Fatalf("order = %s, %s", got[0].ID, got[1].ID)
	}
}

// Saving is retried, so an entry that is already there counts as saved. A
// different entry under a taken id is still an error.
func TestSaveAuditEvent_Again(t *testing.T) {
	s := auditDB(t)
	e := entry("evt-000001", "h1")
	if err := s.SaveAuditEvent(e); err != nil {
		t.Fatalf("first save: %v", err)
	}
	if err := s.SaveAuditEvent(e); err != nil {
		t.Errorf("same entry again: %v, want nil", err)
	}
	if err := s.SaveAuditEvent(entry("evt-000001", "h2")); err == nil {
		t.Error("another entry with a taken id: nil, want an error")
	}
}

// A request still running when the broker shuts down may save while the store
// closes. Run with -race.
func TestSaveAuditEvent_DuringClose(t *testing.T) {
	s := auditDB(t)
	done := make(chan struct{})
	go func() {
		defer close(done)
		for i := range 200 {
			_ = s.SaveAuditEvent(entry(fmt.Sprintf("evt-%06d", i), "h")) // an error after Close is fine
		}
	}()
	if err := s.Close(); err != nil {
		t.Errorf("close: %v", err)
	}
	<-done
}
