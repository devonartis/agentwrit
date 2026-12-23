// SPDX-License-Identifier: LicenseRef-PolyForm-Internal-Use-1.0.0

package store

import (
	"context"
	"database/sql"
	"fmt"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/devonartis/agentwrit/internal/audit"
	"github.com/devonartis/agentwrit/internal/revoke"
)

func saveTestApp(t *testing.T, s *SqlStore, id string) {
	t.Helper()
	now := time.Now()
	if err := s.SaveApp(AppRecord{
		AppID: id, Name: id, ClientID: "c-" + id, ClientSecretHash: "x", ScopeCeiling: []string{"read:data:*"},
		TokenTTL: 1800, Status: "active", CreatedAt: now, UpdatedAt: now, CreatedBy: "admin",
	}); err != nil {
		t.Fatalf("SaveApp: %v", err)
	}
}

// Private #57: the broker's own requests refused each other the database, so
// removing an app failed while its agents were busy. Every kind of call the
// broker makes while running is mixed here, and none may fail.
func TestBusy_ConcurrentCallsAllSucceed(t *testing.T) {
	s := auditDB(t)
	saveTestApp(t, s, "app-a")

	calls := map[string]func(g, i int) error{
		"audit entry": func(g, i int) error { return s.SaveAuditEvent(entry(fmt.Sprintf("evt-%d-%d", g, i), "h")) },
		"cancel":      func(g, i int) error { return s.SaveRevocation("token", fmt.Sprintf("jti-%d-%d", g, i)) },
		"app status":  func(int, int) error { return s.UpdateAppStatus("app-a", "inactive") },
		"app limit":   func(int, int) error { return s.UpdateAppCeiling("app-a", []string{"read:data:*"}) },
		"app by id":   func(int, int) error { _, err := s.GetAppByID("app-a"); return err },
		"app sign-in": func(int, int) error { _, err := s.GetAppByClientID("c-app-a"); return err },
		"app list":    func(int, int) error { _, err := s.ListApps(); return err },
	}
	var wg sync.WaitGroup
	for name, call := range calls {
		for g := range 3 {
			wg.Add(1)
			go func() {
				defer wg.Done()
				failed := 0
				var last error
				for i := range 40 {
					if err := call(g, i); err != nil {
						failed++
						last = err
					}
				}
				if failed > 0 {
					t.Errorf("%s: %d of 40 failed, last: %v", name, failed, last)
				}
			}()
		}
	}
	wg.Wait()

	// The setting has to hold for the whole pool, not for one connection of it.
	if st := s.db.Stats(); st.MaxOpenConnections != 1 {
		t.Errorf("connections allowed = %d, want 1", st.MaxOpenConnections)
	}
}

// With one connection, a statement run while rows are still open waits for
// itself. The upgrade step reads the columns and then adds one, so an old
// database is where that would hang the broker at startup.
func TestInitDB_UpgradesOldAppsTable(t *testing.T) {
	path := filepath.Join(t.TempDir(), "old.db")
	old, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := old.Exec(`CREATE TABLE apps (app_id TEXT PRIMARY KEY, name TEXT NOT NULL UNIQUE,
		client_id TEXT NOT NULL UNIQUE, client_secret_hash TEXT NOT NULL, scope_ceiling TEXT NOT NULL,
		status TEXT NOT NULL DEFAULT 'active', created_at TEXT NOT NULL, updated_at TEXT NOT NULL,
		created_by TEXT NOT NULL)`); err != nil {
		t.Fatal(err)
	}
	if err := old.Close(); err != nil {
		t.Fatal(err)
	}

	s := NewSqlStore()
	done := make(chan error, 1)
	go func() { done <- s.InitDB(path) }()
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("InitDB: %v", err)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("InitDB hangs on a database from before token_ttl")
	}
	t.Cleanup(func() { _ = s.Close() })
	saveTestApp(t, s, "app-new")
	rec, err := s.GetAppByID("app-new")
	if err != nil || rec.TokenTTL != 1800 {
		t.Fatalf("app after upgrade = %+v, %v", rec, err)
	}
}

// A write that hangs keeps its turn at the database. Everything behind it must get
// an error in bounded time, not wait forever: the caller of a cancel has to
// hear that it was not saved, and the audit log and the health check wait on
// an audit save. Holding a turn stands in for the hung write.
func TestStuckDatabase_CallsGiveUp(t *testing.T) {
	s := auditDB(t)
	saveTestApp(t, s, "app-a")
	if err := s.UpdateAppCeiling("app-a", []string{"write:data:*"}); err != nil {
		t.Fatal(err)
	}
	_, release, err := s.turn()
	if err != nil {
		t.Fatal(err)
	}

	calls := map[string]func() error{
		"audit entry": func() error { return s.SaveAuditEvent(entry("evt-1", "h")) },
		"cancel":      func() error { return s.SaveRevocation("agent", "a") },
		"app status":  func() error { return s.UpdateAppStatus("app-a", "inactive") },
		"app limit":   func() error { return s.UpdateAppCeiling("app-a", []string{"read:data:*"}) },
		"app ttl":     func() error { return s.UpdateAppTTL("app-a", 600) },
		"app save":    func() error { return s.SaveApp(AppRecord{AppID: "b", Name: "b", ClientID: "b"}) },
		"app by id":   func() error { _, err := s.GetAppByID("app-a"); return err },
		"app sign-in": func() error { _, err := s.GetAppByClientID("c-app-a"); return err },
		"app list":    func() error { _, err := s.ListApps(); return err },
	}
	const limit = 3 * time.Second // the wait is 2 s; the container health check allows 3
	type result struct {
		name string
		err  error
		took time.Duration
	}
	results := make(chan result, len(calls))
	for name, call := range calls {
		go func() {
			start := time.Now()
			err := call()
			results <- result{name, err, time.Since(start)}
		}()
	}
	deadline := time.After(10 * time.Second)
	for range calls {
		select {
		case r := <-results:
			if r.err == nil {
				t.Errorf("%s: no error while the database is stuck", r.name)
			}
			if r.took > limit {
				t.Errorf("%s: gave up after %v, want under %v", r.name, r.took, limit)
			}
		case <-deadline:
			t.Fatal("a call is still waiting after 10 s")
		}
	}

	release()

	// A call that gave up never started its statement, so nothing it was asked
	// to save may turn up later: the caller was told that it was not saved.
	time.Sleep(100 * time.Millisecond)
	apps, err := s.ListApps()
	if err != nil || len(apps) != 1 {
		t.Fatalf("apps = %+v, %v, want only app-a", apps, err)
	}
	if a := apps[0]; a.Status != "active" || a.TokenTTL != 1800 || len(a.ScopeCeiling) != 1 || a.ScopeCeiling[0] != "write:data:*" {
		t.Errorf("a refused change took effect later: %+v", a)
	}
	if got, err := s.LoadAllRevocations(); err != nil || len(got) != 0 {
		t.Errorf("revocations = %v, %v, want none", got, err)
	}
	if got, err := s.LoadAllAuditEvents(); err != nil || len(got) != 0 {
		t.Errorf("audit entries = %v, %v, want none", got, err)
	}

	if err := s.SaveRevocation("agent", "a"); err != nil {
		t.Errorf("cancel once the database is free: %v", err)
	}
	if err := s.UpdateAppStatus("app-a", "inactive"); err != nil {
		t.Errorf("app status once the database is free: %v", err)
	}
}

// Another program holding the database is a save that cannot happen. The answer
// stays immediate, as before #57: waiting here would hold up every other call.
func TestDatabaseHeldByAnotherProgram_FailsAtOnce(t *testing.T) {
	path := filepath.Join(t.TempDir(), "shared.db")
	s := NewSqlStore()
	if err := s.InitDB(path); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close() })

	other, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	defer other.Close()
	other.SetMaxOpenConns(1)
	if _, err := other.Exec("BEGIN EXCLUSIVE"); err != nil {
		t.Fatal(err)
	}
	start := time.Now()
	if err := s.SaveRevocation("agent", "a"); err == nil {
		t.Error("cancel reported saved while another program holds the database")
	}
	if err := s.SaveAuditEvent(audit.AuditEvent{ID: "evt-1", Hash: "h"}); err == nil {
		t.Error("audit entry reported saved while another program holds the database")
	}
	if took := time.Since(start); took > time.Second {
		t.Errorf("two refused saves took %v, want at once", took)
	}
	if _, err := other.Exec("ROLLBACK"); err != nil {
		t.Fatal(err)
	}
	if err := s.SaveRevocation("agent", "a"); err != nil {
		t.Errorf("cancel after the other program let go: %v", err)
	}
}

// Renewals save one at a time and audit entries do too, so behind a hung write
// their waits must not add up: 20 agents would otherwise wait 40 seconds.
func TestStuckDatabase_WaitsDoNotAddUp(t *testing.T) {
	s := auditDB(t)
	revs := revoke.NewRevSvc(s)
	al := audit.NewAuditLog(s)
	_, release, err := s.turn()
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

// The short wait is only for a database that does not answer. Once it answers
// again, calls get their full wait back: with 10 ms left for good, ordinary
// load would make removals fail again after one hang.
func TestStuckDatabase_FullWaitComesBack(t *testing.T) {
	s := auditDB(t)
	hold := func() func() {
		t.Helper()
		_, release, err := s.turn()
		if err != nil {
			t.Fatal(err)
		}
		return release
	}
	release := hold()
	if err := s.SaveRevocation("agent", "a"); err == nil {
		t.Fatal("no error while the database is stuck")
	}
	release()
	if err := s.SaveRevocation("agent", "a"); err != nil {
		t.Fatalf("first call after the hang: %v", err)
	}
	// Left set, it could make a later call take a new hold for this old one.
	if since := s.servedSince.Load(); since != nil {
		t.Errorf("nobody is being served, but servedSince is still set to %v", since)
	}

	release = hold()
	time.AfterFunc(20*stuckTurnWait, release)
	if err := s.SaveRevocation("agent", "b"); err != nil {
		t.Errorf("gave up on a database that was only busy for %v: %v", 20*stuckTurnWait, err)
	}
}
