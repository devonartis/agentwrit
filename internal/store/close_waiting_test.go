// SPDX-License-Identifier: LicenseRef-PolyForm-Internal-Use-1.0.0

package store

import (
	"fmt"
	"path/filepath"
	"testing"
	"time"
)

// At shutdown the broker closes the store when its drain time runs out, even if
// requests are still waiting for the database. Each must get an error, not
// crash, and nothing it was refused may turn up in the file afterwards.
func TestClose_WhileCallsWait(t *testing.T) {
	path := filepath.Join(t.TempDir(), "closing.db")
	s := NewSqlStore()
	if err := s.InitDB(path); err != nil {
		t.Fatal(err)
	}
	saveTestApp(t, s, "app-a")
	_, release, err := s.turn()
	if err != nil {
		t.Fatal(err)
	}

	calls := map[string]func() error{
		"audit entry": func() error { return s.SaveAuditEvent(entry("evt-1", "h")) },
		"cancel":      func() error { return s.SaveRevocation("agent", "a") },
		"app status":  func() error { return s.UpdateAppStatus("app-a", "inactive") },
		"app limit":   func() error { return s.UpdateAppCeiling("app-a", []string{"write:data:*"}) },
		"app ttl":     func() error { return s.UpdateAppTTL("app-a", 600) },
		"app save":    func() error { return s.SaveApp(AppRecord{AppID: "b", Name: "b", ClientID: "b"}) },
		"app by id":   func() error { _, err := s.GetAppByID("app-a"); return err },
		"app sign-in": func() error { _, err := s.GetAppByClientID("c-app-a"); return err },
		"app list":    func() error { _, err := s.ListApps(); return err },
	}
	problems := make(chan string, len(calls))
	for name, call := range calls {
		go func() {
			problem := ""
			defer func() {
				if p := recover(); p != nil {
					problem = fmt.Sprintf("%s: crashed: %v", name, p)
				}
				problems <- problem
			}()
			if call() == nil {
				problem = name + ": no error although the store was closed"
			}
		}()
	}
	time.Sleep(100 * time.Millisecond) // let them all wait
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	release()
	for range calls {
		select {
		case p := <-problems:
			if p != "" {
				t.Error(p)
			}
		case <-time.After(5 * time.Second):
			t.Fatal("a call is still waiting 5 s after the store was closed")
		}
	}

	after := NewSqlStore()
	if err := after.InitDB(path); err != nil {
		t.Fatal(err)
	}
	defer after.Close()
	apps, err := after.ListApps()
	if err != nil || len(apps) != 1 {
		t.Fatalf("apps = %+v, %v, want only app-a", apps, err)
	}
	if a := apps[0]; a.Status != "active" || a.TokenTTL != 1800 || len(a.ScopeCeiling) != 1 || a.ScopeCeiling[0] != "read:data:*" {
		t.Errorf("a refused change was saved: %+v", a)
	}
	if got, err := after.LoadAllRevocations(); err != nil || len(got) != 0 {
		t.Errorf("revocations = %v, %v, want none", got, err)
	}
	if got, err := after.LoadAllAuditEvents(); err != nil || len(got) != 0 {
		t.Errorf("audit entries = %v, %v, want none", got, err)
	}
}
