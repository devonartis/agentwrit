// SPDX-License-Identifier: LicenseRef-PolyForm-Internal-Use-1.0.0

package store

import (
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
			for start := 1; start <= 2; start++ {
				events, err := s.LoadAllAuditEvents()
				if err != nil {
					t.Fatalf("start %d: load: %v", start, err)
				}
				al = audit.NewAuditLogWithEvents(s, events)
				al.Check()
				if got := al.IntegrityProblems() > 0; got != tt.problem {
					t.Errorf("start %d: reported = %v, want %v", start, got, tt.problem)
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
