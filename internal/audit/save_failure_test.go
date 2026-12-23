// SPDX-License-Identifier: LicenseRef-PolyForm-Internal-Use-1.0.0

package audit

import (
	"context"
	"errors"
	"io"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/devonartis/agentwrit/internal/obs"
)

// gateStore refuses every save while down, like a locked or full database.
type gateStore struct {
	down  bool
	saved []AuditEvent
}

func (g *gateStore) SaveAuditEvent(e AuditEvent) error {
	if g.down {
		return errors.New("database is locked")
	}
	g.saved = append(g.saved, e)
	return nil
}

func record(al *AuditLog, n int) {
	for range n {
		al.Record(EventTokenIssued, "a", "t", "o", "d")
	}
}

// wantSameAsMemory checks that the saved entries are all of the log, in order.
func wantSameAsMemory(t *testing.T, al *AuditLog, saved []AuditEvent) {
	t.Helper()
	events := al.Events()
	if len(saved) != len(events) {
		t.Fatalf("saved %d entries, log has %d", len(saved), len(events))
	}
	for i := range events {
		if saved[i].ID != events[i].ID || saved[i].Hash != events[i].Hash {
			t.Fatalf("saved[%d] = %s, want %s", i, saved[i].ID, events[i].ID)
		}
		if i > 0 && saved[i].PrevHash != saved[i-1].Hash {
			t.Fatalf("saved chain broken before %s", saved[i].ID)
		}
	}
}

func TestSaveFailure_NothingIsSkipped(t *testing.T) {
	tests := []struct {
		name    string
		failing int // entries recorded while saving fails
		recover func(*AuditLog)
	}{
		{"next entry saves the held one first", 1, func(al *AuditLog) { record(al, 1) }},
		{"flush alone saves the held ones", 3, func(al *AuditLog) { al.Flush(context.Background()) }},
		{"flush drains a long backlog", 250, func(al *AuditLog) { al.Flush(context.Background()) }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			g := &gateStore{}
			al := NewAuditLog(g)
			record(al, 2)

			g.down = true
			record(al, tt.failing)
			al.Flush(context.Background())
			if got := al.Unsaved(); got != tt.failing {
				t.Fatalf("Unsaved() = %d while failing, want %d", got, tt.failing)
			}

			g.down = false
			tt.recover(al)
			if got := al.Unsaved(); got != 0 {
				t.Fatalf("Unsaved() = %d after recovery, want 0", got)
			}
			wantSameAsMemory(t, al, g.saved)
		})
	}
}

// A database written before this fix can already have a hole. New entries
// must not reuse an id that is taken.
func TestSaveFailure_RestartContinuesAfterAHole(t *testing.T) {
	g := &gateStore{}
	al := NewAuditLog(g)
	record(al, 4)
	withHole := []AuditEvent{g.saved[0], g.saved[2], g.saved[3]}

	restarted := NewAuditLogWithEvents(&gateStore{}, withHole)
	record(restarted, 1)

	events := restarted.Events()
	last := events[len(events)-1]
	if last.ID != "evt-000005" || last.PrevHash != g.saved[3].Hash {
		t.Fatalf("new entry = %s prev=%.8s, want evt-000005 chained to evt-000004", last.ID, last.PrevHash)
	}
	if got := restarted.Unsaved(); got != 0 {
		t.Fatalf("Unsaved() = %d, want 0", got)
	}
}

func TestFlush_StopsWhenItsContextEnds(t *testing.T) {
	g := &gateStore{down: true}
	al := NewAuditLog(g)
	record(al, 3)
	g.down = false

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	al.Flush(ctx)
	if got := al.Unsaved(); got != 3 {
		t.Fatalf("Unsaved() = %d after a flush with no time left, want 3", got)
	}
}

// hungStore is a disk that stops answering.
type hungStore struct{ entered, release chan struct{} }

func (h *hungStore) SaveAuditEvent(AuditEvent) error {
	h.entered <- struct{}{}
	<-h.release
	return nil
}

// The count is read by health and at shutdown, so it must not wait for a save.
func TestUnsaved_AnswersWhileASaveHangs(t *testing.T) {
	h := &hungStore{entered: make(chan struct{}), release: make(chan struct{})}
	al := NewAuditLog(h)
	recorded := make(chan struct{})
	go func() { record(al, 1); close(recorded) }()
	<-h.entered
	defer func() { close(h.release); <-recorded }()

	got := make(chan int, 1)
	go func() { got <- al.Unsaved() }()
	select {
	case n := <-got:
		if n != 1 {
			t.Fatalf("Unsaved() = %d, want 1", n)
		}
	case <-time.After(time.Second):
		t.Fatal("Unsaved() waited for the hung save")
	}
}

// An operator running at the quiet level must see that saving came back.
func TestRecoveryIsLoggedAtQuietLevel(t *testing.T) {
	obs.Configure("quiet")
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("pipe: %v", err)
	}
	out, errOut := os.Stdout, os.Stderr
	os.Stdout, os.Stderr = w, w
	defer func() {
		os.Stdout, os.Stderr = out, errOut
		obs.Configure("verbose")
	}()

	g := &gateStore{down: true}
	al := NewAuditLog(g)
	record(al, 1)
	g.down = false
	al.Flush(context.Background())

	_ = w.Close()
	logged, _ := io.ReadAll(r)
	if !strings.Contains(string(logged), "audit entries are saved again") {
		t.Fatalf("quiet log has no recovery line: %q", logged)
	}
}
