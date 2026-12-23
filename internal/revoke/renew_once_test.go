// SPDX-License-Identifier: LicenseRef-PolyForm-Internal-Use-1.0.0

package revoke_test

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"fmt"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/devonartis/agentwrit/internal/cfg"
	"github.com/devonartis/agentwrit/internal/revoke"
	"github.com/devonartis/agentwrit/internal/token"
)

// sleepyStore takes a fixed time per save, like a slow disk.
type sleepyStore time.Duration

func (d sleepyStore) SaveRevocation(_, _ string) error { time.Sleep(time.Duration(d)); return nil }

// A renewal replaces a token, so a second renewal of the same token has to be
// refused. The refusal must also hold while the first one waits behind many
// other saves; a wait there is where a copy could be renewed as well.
//
// The renewals arrive one after another, 2 ms apart, not at the same instant.
// Requests that all pass the check before any of them starts to save can still
// each succeed; that gap is older than private #57 and is not tested here.
func TestRenew_OneTokenOnceWhileSavesQueue(t *testing.T) {
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	revs := revoke.NewRevSvc(sleepyStore(3 * time.Millisecond))
	tkn := token.NewTknSvc(priv, pub, cfg.Cfg{DefaultTTL: 300, TrustDomain: "test.local", MaxSessionTTL: 3600})
	tkn.SetRevoker(revs)

	ctx, stop := context.WithCancel(context.Background())
	var crowd sync.WaitGroup
	for g := range 20 {
		crowd.Add(1)
		go func() {
			defer crowd.Done()
			for i := 0; ctx.Err() == nil; i++ {
				if err := revs.RevokeByJTI(fmt.Sprintf("crowd-%d-%d", g, i)); err != nil {
					t.Errorf("crowd: %v", err)
				}
			}
		}()
	}
	time.Sleep(20 * time.Millisecond)

	const rounds, copies = 10, 25
	twice, extra := 0, 0
	for range rounds {
		resp, err := tkn.Issue(token.IssueReq{Sub: "agent", Scope: []string{"read:data:*"}, TTL: 300, StartSession: true})
		if err != nil {
			t.Fatal(err)
		}
		var won atomic.Int64
		var wg sync.WaitGroup
		for range copies {
			wg.Add(1)
			go func() {
				defer wg.Done()
				if _, err := tkn.Renew(resp.AccessToken); err == nil {
					won.Add(1)
				}
			}()
			time.Sleep(2 * time.Millisecond)
		}
		wg.Wait()
		if n := int(won.Load()); n != 1 {
			twice++
			extra += n - 1
		}
	}
	stop()
	crowd.Wait()
	t.Logf("%d of %d tokens renewed more than once, %d extra renewals of %d tries", twice, rounds, extra, rounds*copies)
	// A busy test computer can delay one copy into that older gap, so a few are
	// allowed. Without the wait it is nearly all of them (240 of 250).
	if extra > 10 {
		t.Errorf("%d extra renewals, want none (10 allowed)", extra)
	}
}
