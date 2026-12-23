// SPDX-License-Identifier: LicenseRef-PolyForm-Internal-Use-1.0.0

package handler

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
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
