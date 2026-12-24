// SPDX-License-Identifier: LicenseRef-PolyForm-Internal-Use-1.0.0

package app_test

import (
	"context"
	"fmt"
	"slices"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/devonartis/agentwrit/internal/app"
	"github.com/devonartis/agentwrit/internal/audit"
	"github.com/devonartis/agentwrit/internal/store"
	"github.com/devonartis/agentwrit/internal/token"
)

// Private #57: an app whose agents were busy could hold off its own removal,
// because the broker's own writes refused each other the database. Agents renew
// without a pause here, with the audit entries that come with it, while the
// operator removes their apps and cancels at every level. Each must work on the
// first try, and still hold after a restart.
func TestBusyDatabase_RemoveAndCancelWorkFirstTry(t *testing.T) {
	const rounds, renewers = 15, 6
	b := newBroker(t)
	al := audit.NewAuditLog(b.st)
	apps := app.NewAppSvc(b.st, b.tkn, b.revs, al, "", 1800)

	// Saved directly: RegisterApp hashes a secret, which is slow and not used here.
	save := func(id string) {
		now := time.Now()
		if err := b.st.SaveApp(store.AppRecord{
			AppID: id, Name: id, ClientID: id, ClientSecretHash: "x", ScopeCeiling: []string{"read:data:*"},
			TokenTTL: 1800, Status: "active", CreatedAt: now, UpdatedAt: now, CreatedBy: "admin",
		}); err != nil {
			t.Fatal(err)
		}
	}
	ids := make([]string, rounds)
	agents := make([]agent, rounds)
	for i := range ids {
		ids[i] = fmt.Sprintf("app-busy-%d", i)
		save(ids[i])
		agents[i] = b.agent(t, ids[i])
	}
	const staying = "app-staying"
	save(staying)
	good := b.agent(t, staying)

	ctx, stop := context.WithCancel(context.Background())
	var wg sync.WaitGroup
	loop := func(f func(i int)) {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := 0; ctx.Err() == nil; i++ {
				f(i)
			}
		}()
	}
	toks := make([]string, renewers)
	for i := range toks {
		toks[i] = b.agent(t, staying).tok
	}
	var renewFailed, lookupFailed, refused atomic.Int64
	for _, tok := range toks {
		loop(func(int) {
			resp, err := b.tkn.Renew(tok, 0)
			if err != nil {
				renewFailed.Add(1)
				return
			}
			tok = resp.AccessToken
			al.Record(audit.EventTokenRenewed, "a", "", "", "renewed")
		})
		loop(func(int) { al.Record(audit.EventDelegationCreated, "a", "", "", "handed on") })
	}
	loop(func(i int) { // registrations and launch tokens look the app up
		if _, err := b.st.GetAppByID(ids[i%rounds]); err != nil {
			lookupFailed.Add(1)
		}
		time.Sleep(time.Millisecond)
	})
	var waits []time.Duration // only this loop writes it; read after wg.Wait
	loop(func(int) {
		start := time.Now()
		if _, err := b.tkn.Verify(good.tok); err != nil {
			refused.Add(1)
		}
		waits = append(waits, time.Since(start))
		time.Sleep(200 * time.Microsecond)
	})
	time.Sleep(50 * time.Millisecond)

	levels := []string{"token", "agent", "task", "chain"}
	for i, id := range ids {
		if err := apps.DeregisterApp(id, "admin"); err != nil {
			t.Errorf("remove %s: %v", id, err)
		}
		for _, level := range levels {
			cancel := b.revs.Revoke
			if level == "task" {
				cancel = func(_, task string) (int, error) { return b.revs.RevokeTask(staying, task) }
			}
			if _, err := cancel(level, fmt.Sprintf("%s-%d", level, i)); err != nil {
				t.Errorf("cancel %s %d: %v", level, i, err)
			}
		}
	}
	stop()
	wg.Wait()
	if n, l, r := renewFailed.Load(), lookupFailed.Load(), refused.Load(); n+l+r > 0 {
		t.Errorf("failed: %d renewals, %d app lookups, %d checks of a good token; want none", n, l, r)
	}

	slices.Sort(waits)
	longest := waits[len(waits)-1]
	t.Logf("token checks: %d, median %v, longest %v", len(waits), waits[len(waits)/2], longest)
	if longest > time.Second {
		t.Errorf("a token check waited %v", longest)
	}

	b = b.restart(t)
	for i := range ids {
		if b.valid(t, agents[i]) {
			t.Errorf("agent of removed app %d is valid after a restart", i)
		}
		for level, claims := range map[string]token.TknClaims{
			"token": {Jti: fmt.Sprintf("token-%d", i), Sub: "x"},
			"agent": {Jti: "x", Sub: fmt.Sprintf("agent-%d", i)},
			"task":  {Jti: "x", Sub: "x", TaskId: fmt.Sprintf("task-%d", i), AppId: staying},
			"chain": {Jti: "x", Sub: fmt.Sprintf("chain-%d", i)},
		} {
			if !b.revs.IsRevoked(&claims) {
				t.Errorf("cancel %s %d is gone after a restart", level, i)
			}
		}
	}
	if !b.valid(t, good) {
		t.Error("the agent left alone must still be valid")
	}
}
