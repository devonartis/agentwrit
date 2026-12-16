// SPDX-License-Identifier: LicenseRef-PolyForm-Internal-Use-1.0.0

package store

import (
	"errors"
	"sync"
	"testing"
	"time"
)

// P0-2: a key proof (DPoP) works once. authz.KeyProofChecker records each
// proof id (jkt + "." + jti) here until the proof's iat + 30 s.

func TestUseProofID(t *testing.T) {
	now := time.Now()
	cases := []struct {
		name    string
		first   time.Time // until for the first use of "id-1"
		id      string    // second call
		until   time.Time
		wantErr error
	}{
		{"same id again before until is refused", now.Add(30 * time.Second), "id-1", now.Add(30 * time.Second), ErrProofIDUsed},
		{"other id is accepted", now.Add(30 * time.Second), "id-2", now.Add(30 * time.Second), nil},
		{"same id after until is accepted", now.Add(-time.Second), "id-1", now.Add(30 * time.Second), nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			st := NewSqlStore()
			if err := st.UseProofID("id-1", now, tc.first); err != nil {
				t.Fatalf("first use: %v", err)
			}
			if err := st.UseProofID(tc.id, now, tc.until); !errors.Is(err, tc.wantErr) {
				t.Errorf("second use = %v, want %v", err, tc.wantErr)
			}
		})
	}
}

// The store judges "still used" by the caller's clock, not its own (review N2).
func TestUseProofID_CallerClock(t *testing.T) {
	st := NewSqlStore()
	past := time.Unix(1_000_000_000, 0)
	if err := st.UseProofID("id-past", past, past.Add(30*time.Second)); err != nil {
		t.Fatalf("first use: %v", err)
	}
	if err := st.UseProofID("id-past", past.Add(10*time.Second), past.Add(40*time.Second)); !errors.Is(err, ErrProofIDUsed) {
		t.Errorf("reuse within the caller's window = %v, want ErrProofIDUsed", err)
	}
	if got := st.PruneProofIDs(past.Add(10 * time.Second)); got != 0 {
		t.Errorf("prune by the caller's clock removed %d live entries", got)
	}
}

func TestPruneProofIDs(t *testing.T) {
	st := NewSqlStore()
	now := time.Now()
	for _, id := range []string{"old-1", "old-2"} {
		if err := st.UseProofID(id, now, now.Add(-time.Second)); err != nil {
			t.Fatalf("use %s: %v", id, err)
		}
	}
	if err := st.UseProofID("live", now, now.Add(30*time.Second)); err != nil {
		t.Fatalf("use live: %v", err)
	}
	if got := st.PruneProofIDs(now); got != 2 {
		t.Errorf("pruned %d, want 2", got)
	}
	if err := st.UseProofID("live", now, now.Add(30*time.Second)); !errors.Is(err, ErrProofIDUsed) {
		t.Errorf("prune removed a live entry: reuse = %v, want ErrProofIDUsed", err)
	}
	if got := st.PruneProofIDs(now); got != 0 {
		t.Errorf("second prune removed %d, want 0", got)
	}
}

func TestUseProofID_Concurrent(t *testing.T) {
	st := NewSqlStore()
	until := time.Now().Add(30 * time.Second)
	var wg sync.WaitGroup
	results := make(chan error, 50)
	for range 50 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			results <- st.UseProofID("same-id", time.Now(), until)
		}()
	}
	wg.Wait()
	close(results)
	ok := 0
	for err := range results {
		if err == nil {
			ok++
		} else if !errors.Is(err, ErrProofIDUsed) {
			t.Errorf("unexpected error %v", err)
		}
	}
	if ok != 1 {
		t.Errorf("%d of 50 concurrent uses accepted, want exactly 1", ok)
	}
}
