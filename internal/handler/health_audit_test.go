// SPDX-License-Identifier: LicenseRef-PolyForm-Internal-Use-1.0.0

package handler

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/devonartis/agentwrit/internal/audit"
)

type downStore struct{ down bool }

func (d *downStore) SaveAuditEvent(audit.AuditEvent) error {
	if d.down {
		return errors.New("database is locked")
	}
	return nil
}

func TestHealth_UnsavedAuditEntries(t *testing.T) {
	d := &downStore{down: true}
	al := audit.NewAuditLog(d)
	al.Record(audit.EventTokenIssued, "a", "t", "o", "d")
	h := NewHealthHdl("v", al, nil)

	check := func(status string, unsaved float64) {
		t.Helper()
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/v1/health", nil))
		var body map[string]any
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
			t.Fatalf("decode: %v", err)
		}
		if rec.Code != http.StatusOK || body["status"] != status || body["audit_unsaved_events"] != unsaved {
			t.Fatalf("got %d %v, want 200 status=%s unsaved=%v", rec.Code, body, status, unsaved)
		}
	}

	check("degraded", 1)
	d.down = false
	al.Flush(context.Background())
	check("ok", 0)
}

// Two reasons for "degraded", each with its own number.
func TestHealth_AuditLogThatDoesNotCheckOut(t *testing.T) {
	d := &downStore{}
	al := audit.NewAuditLog(d)
	al.Record(audit.EventTokenIssued, "a", "t", "o", "d")
	al.Record(audit.EventTokenIssued, "a", "t", "o", "d")
	saved := al.Events()
	saved[0].Detail = "changed"
	al = audit.NewAuditLogWithEvents(d, saved)
	al.Check()
	h := NewHealthHdl("v", al, nil)

	check := func(unsaved float64) {
		t.Helper()
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/v1/health", nil))
		var body map[string]any
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
			t.Fatalf("decode: %v", err)
		}
		if rec.Code != http.StatusOK || body["status"] != "degraded" ||
			body["audit_integrity_problems"] != 1.0 || body["audit_unsaved_events"] != unsaved {
			t.Fatalf("got %d %v, want 200 degraded, 1 problem, %v unsaved", rec.Code, body, unsaved)
		}
		rec = httptest.NewRecorder()
		NewMetricsHdl().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/v1/metrics", nil))
		if !strings.Contains(rec.Body.String(), "\nagentwrit_audit_integrity_problems 1\n") {
			t.Fatal("the gauge does not say 1")
		}
	}

	check(0)
	d.down = true
	al.Record(audit.EventTokenIssued, "a", "t", "o", "d")
	check(1)
	d.down = false
	al.Flush(context.Background())
	check(0)
}
