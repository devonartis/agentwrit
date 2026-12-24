// SPDX-License-Identifier: LicenseRef-PolyForm-Internal-Use-1.0.0

package main

import (
	"crypto/sha256"
	"encoding/hex"
	"strings"
	"testing"
	"time"

	"github.com/devonartis/agentwrit/internal/audit"
)

type keepStore struct{ saved []audit.AuditEvent }

func (k *keepStore) SaveAuditEvent(e audit.AuditEvent) error {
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
