// SPDX-License-Identifier: LicenseRef-PolyForm-Internal-Use-1.0.0

package store

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/devonartis/agentwrit/internal/audit"
)

// One changed row must not stop the broker from starting, from showing the log
// or from saving new entries. The check at startup has to report it.
func TestLoadAllAuditEvents_ChangedRows(t *testing.T) {
	tests := []struct {
		name, set string
		problem   bool // false: the row still says the same
	}{
		{"time is not a time", "timestamp = 'yesterday'", true},
		{"time is empty", "timestamp = ''", true},
		{"time the API cannot show", "timestamp = '2026-12-23T19:00:00+24:00'", true},
		{"depth is text", "deleg_depth = 'two'", true},
		{"depth is bytes", "deleg_depth = x'ff'", true},
		{"depth is gone", "deleg_depth = NULL", true},
		{"bytes is text", "bytes_transferred = 'many'", true},
		{"text where no bytes were counted", "bytes_transferred = 'none' WHERE id = 'evt-000001' --", false},
		{"id is text", "id = 'zzzzzzzzzzzzzzz'", true},
		{"id is gone", "id = NULL", true},
		{"id is bytes", "id = CAST(id AS BLOB)", false},
		{"id in the middle is bytes", "id = CAST(id AS BLOB) WHERE id = 'evt-000002' --", false},
		{"first id is bytes", "id = CAST(id AS BLOB) WHERE id = 'evt-000001' --", false},
		{"id has a number far ahead", "id = 'evt-999999999999999999'", true},
		{"id in the middle has a number far ahead", "id = 'evt-999999999999999999' WHERE id = 'evt-000002' --", true},
		{"text is bytes", "detail = x'ff00'", true},
		{"hash is empty", "hash = ''", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := auditDB(t)
			al := audit.NewAuditLog(s)
			al.Record("t", "", "", "", "d")
			al.Record("t", "", "", "", "d")
			al.Record("t", "", "", "", "d", audit.WithDelegDepth(2), audit.WithBytesTransferred(3))
			if _, err := s.db.Exec("UPDATE audit_events SET " + tt.set + " WHERE id = 'evt-000003'"); err != nil {
				t.Fatalf("change the row: %v", err)
			}
			problems := 0
			for start := 1; start <= 3; start++ {
				events, err := s.LoadAllAuditEvents()
				if err != nil {
					t.Fatalf("start %d: load: %v", start, err)
				}
				al = audit.NewAuditLogWithEvents(s, events)
				al.Check()
				if got := al.IntegrityProblems() > 0; got != tt.problem {
					t.Errorf("start %d: reported = %v, want %v", start, got, tt.problem)
				}
				if start == 1 {
					problems = al.IntegrityProblems()
				} else if n := al.IntegrityProblems(); n != problems {
					t.Errorf("start %d: %d problems, first start %d", start, n, problems)
				}
				al.Record("t", "", "", "", "after")
				if n := al.Unsaved(); n != 0 {
					t.Errorf("start %d: %d new entries not saved", start, n)
				}
				if _, err := json.Marshal(al.Events()); err != nil {
					t.Errorf("start %d: the API cannot show the log: %v", start, err)
				}
			}
		})
	}
}

// Somebody who can write to the file can also build the table again without its
// constraints. A missing text must not stop the broker either.
func TestLoadAllAuditEvents_TableRebuiltWithoutConstraints(t *testing.T) {
	for _, column := range []string{"id", "timestamp", "event_type", "agent_id", "task_id", "orch_id", "detail", "hash", "prev_hash"} {
		t.Run(column, func(t *testing.T) {
			s := auditDB(t)
			al := audit.NewAuditLog(s)
			al.Record("t", "agent", "task", "orch", "d")
			al.Record("t", "agent", "task", "orch", "d")
			for _, q := range []string{
				"CREATE TABLE copy AS SELECT * FROM audit_events", "DROP TABLE audit_events",
				"ALTER TABLE copy RENAME TO audit_events", "UPDATE audit_events SET " + column + " = NULL WHERE id = 'evt-000001'",
			} {
				if _, err := s.db.Exec(q); err != nil {
					t.Fatalf("%s: %v", q, err)
				}
			}
			events, err := s.LoadAllAuditEvents()
			if err != nil || len(events) != 2 {
				t.Fatalf("load: %d entries, %v", len(events), err)
			}
			al = audit.NewAuditLogWithEvents(s, events)
			al.Check()
			if al.IntegrityProblems() == 0 {
				t.Error("the missing text is not reported")
			}
		})
	}
}

// A trigger can make the database drop an entry without an error.
func TestSaveAuditEvent_InsertIgnoredByTheDatabase(t *testing.T) {
	s := auditDB(t)
	al := audit.NewAuditLog(s)
	if _, err := s.db.Exec("CREATE TRIGGER drop_all BEFORE INSERT ON audit_events BEGIN SELECT RAISE(IGNORE); END"); err != nil {
		t.Fatalf("trigger: %v", err)
	}
	al.Record("t", "", "", "", "d")
	if al.Unsaved() != 1 {
		t.Fatalf("Unsaved() = %d, want 1: the entry is not in the table", al.Unsaved())
	}
	if _, err := s.db.Exec("DROP TRIGGER drop_all"); err != nil {
		t.Fatalf("drop trigger: %v", err)
	}
	al.Flush(context.Background())
	if events, err := s.LoadAllAuditEvents(); err != nil || len(events) != 1 || al.Unsaved() != 0 {
		t.Errorf("after the trigger is gone: %d entries, %d unsaved, %v, want 1 and 0", len(events), al.Unsaved(), err)
	}
}
