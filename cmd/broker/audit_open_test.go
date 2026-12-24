// SPDX-License-Identifier: LicenseRef-PolyForm-Internal-Use-1.0.0

package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/devonartis/agentwrit/internal/audit"
)

type keepStore struct {
	saved []audit.AuditEvent
	down  bool
}

func (k *keepStore) SaveAuditEvent(e audit.AuditEvent) error {
	if k.down {
		return errors.New("disk full")
	}
	k.saved = append(k.saved, e)
	return nil
}

// The broker must seal a log from an earlier version when it starts.
func TestOpenAuditLog_SealsAnEarlierVersionsLog(t *testing.T) {
	zeros := strings.Repeat("0", 64)
	sum := sha256.Sum256([]byte(zeros + "|evt-000001|2026-12-23T19:00:00Z|admin_auth||||d||success|0||0"))
	old := audit.AuditEvent{ID: "evt-000001", Timestamp: time.Date(2026, 12, 23, 19, 0, 0, 0, time.UTC),
		EventType: audit.EventAdminAuth, Detail: "d", Outcome: "success", PrevHash: zeros, Hash: hex.EncodeToString(sum[:])}

	k := &keepStore{}
	openAuditLog(k, []audit.AuditEvent{old})
	if len(k.saved) != 1 || k.saved[0].EventType != audit.EventLogSealed {
		t.Errorf("saved at start: %+v, want one seal", k.saved)
	}

	k = &keepStore{}
	openAuditLog(k, nil)
	if len(k.saved) != 0 {
		t.Errorf("a new database got %d entries at start, want 0", len(k.saved))
	}
}

func (k *keepStore) Close() error {
	k.saved = append(k.saved, audit.AuditEvent{ID: "closed"})
	return nil
}

// The line an operator keeps on another machine: a clean stop must name the last
// saved entry, after what was held is saved and the database is closed.
func TestCloseDatabase_NamesTheLastSavedEntry(t *testing.T) {
	k := &keepStore{}
	al := audit.NewAuditLog(k)
	al.Record("e", "", "", "", "d")
	k.down = true
	al.Record("e", "", "", "", "held")
	k.down = false
	last := al.Events()[1]

	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("pipe: %v", err)
	}
	out := os.Stdout
	os.Stdout = w
	idle := closeDatabase(context.Background(), k, al, func() {})
	os.Stdout = out
	_ = w.Close()
	text, err := io.ReadAll(r)
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	if !idle || len(k.saved) != 3 || k.saved[1].Hash != last.Hash || k.saved[2].ID != "closed" {
		t.Errorf("idle = %v, saved = %+v, want the held entry saved, then the store closed", idle, k.saved)
	}
	_, after, _ := strings.Cut(string(text), "database closed")
	if want := "saved audit log | entries=2, last_id=evt-000002, last_hash=" + last.Hash; !strings.Contains(after, want) {
		t.Errorf("log = %q, want %q after the database is closed", text, want)
	}
}

type closeFlag struct{ closed bool }

func (c *closeFlag) Close() error { c.closed = true; return nil }

// Closing waits for a write under way. If that write never returns, the broker
// must exit without closing.
func TestCloseDatabase_LeavesAStuckWriteAlone(t *testing.T) {
	s := stuckStore{release: make(chan struct{})}
	al := audit.NewAuditLog(s)
	recorded := make(chan struct{})
	go func() { al.Record("e", "", "", "", "d"); close(recorded) }()
	defer func() { close(s.release); <-recorded }()
	for al.Unsaved() == 0 { // until the save is under way
		time.Sleep(time.Millisecond)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	var db closeFlag
	result := make(chan bool, 1)
	go func() { result <- closeDatabase(ctx, &db, al, func() {}) }()
	select {
	case idle := <-result:
		if idle || db.closed {
			t.Errorf("idle = %v, closed = %v, want neither", idle, db.closed)
		}
	case <-time.After(2 * time.Second):
		t.Error("closeDatabase did not return")
	}
}
