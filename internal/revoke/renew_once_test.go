// SPDX-License-Identifier: LicenseRef-PolyForm-Internal-Use-1.0.0

package revoke_test

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/devonartis/agentwrit/internal/cfg"
	"github.com/devonartis/agentwrit/internal/revoke"
	"github.com/devonartis/agentwrit/internal/token"
)

// storeFunc is a store whose save is a function.
type storeFunc func(level, target string) error

func (f storeFunc) SaveRevocation(level, target string) error { return f(level, target) }

func sleepySave(_, _ string) error { time.Sleep(3 * time.Millisecond); return nil }

func newRenewer(t *testing.T, st revoke.RevocationStore) (*token.TknSvc, *revoke.RevSvc) {
	t.Helper()
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	revs := revoke.NewRevSvc(st)
	tkn := token.NewTknSvc(priv, pub, cfg.Cfg{DefaultTTL: 300, TrustDomain: "test.local", MaxSessionTTL: 3600})
	tkn.SetRevoker(revs)
	return tkn, revs
}

func issue(t *testing.T, tkn *token.TknSvc) *token.IssueResp {
	t.Helper()
	resp, err := tkn.Issue(token.IssueReq{Sub: "agent", Scope: []string{"read:data:*"}, TTL: 300, StartSession: true})
	if err != nil {
		t.Fatal(err)
	}
	return resp
}

// renewCopies renews one token n times at the same instant.
func renewCopies(tkn *token.TknSvc, tok string, n int) []error {
	errs := make([]error, n)
	start := make(chan struct{})
	var wg sync.WaitGroup
	for i := range n {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			_, errs[i] = tkn.Renew(tok, 0)
		}()
	}
	close(start)
	wg.Wait()
	return errs
}

// A renewal replaces a token, so of many copies sent at the same instant
// exactly one may get a new token. The rest are refused as revoked. It must
// hold when the broker is idle and when other saves queue in front.
func TestRenew_OneTokenOnce(t *testing.T) {
	for _, tc := range []struct {
		name  string
		save  storeFunc
		crowd int
	}{
		{"idle, instant save", func(_, _ string) error { return nil }, 0},
		{"idle, slow save", sleepySave, 0},
		{"busy, slow save", sleepySave, 20},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tkn, revs := newRenewer(t, tc.save)
			ctx, stop := context.WithCancel(context.Background())
			var crowd sync.WaitGroup
			for g := range tc.crowd {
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
			if tc.crowd > 0 {
				time.Sleep(20 * time.Millisecond)
			}
			const rounds, copies = 10, 20
			extra := 0
			for range rounds {
				won := 0
				for _, err := range renewCopies(tkn, issue(t, tkn).AccessToken, copies) {
					if err == nil {
						won++
					} else if !errors.Is(err, token.ErrTokenRevoked) {
						t.Errorf("a losing copy got %v, want ErrTokenRevoked", err)
					}
				}
				if won == 0 {
					t.Error("no copy won")
				}
				extra += max(0, won-1)
			}
			stop()
			crowd.Wait()
			if extra > 0 {
				t.Errorf("%d extra renewals of %d tries, want 0", extra, rounds*copies)
			}
		})
	}
}

// A copy whose save failed changed nothing, so the next copy may still win.
func TestRenew_NextCopyMayTryAfterAFailedSave(t *testing.T) {
	var saves atomic.Int64
	tkn, _ := newRenewer(t, storeFunc(func(_, _ string) error {
		time.Sleep(3 * time.Millisecond)
		if saves.Add(1) == 1 {
			return errors.New("disk")
		}
		return nil
	}))
	won, notSaved := 0, 0
	for _, err := range renewCopies(tkn, issue(t, tkn).AccessToken, 10) {
		switch {
		case err == nil:
			won++
		case errors.Is(err, revoke.ErrNotSaved):
			notSaved++
		}
	}
	if won != 1 || notSaved != 1 {
		t.Errorf("won %d, not saved %d, want 1 and 1", won, notSaved)
	}
}

// The operator cancels a token while its renewal is being saved. The cancel
// wins: the agent must not walk away with a fresh token. That holds even when
// the renewal's own save fails.
func TestRenew_OperatorCancelDuringRenewalWins(t *testing.T) {
	for _, saveErr := range []error{nil, errors.New("disk")} {
		t.Run(fmt.Sprintf("renewal save error %v", saveErr), func(t *testing.T) {
			started, finish := make(chan struct{}), make(chan struct{})
			var saves atomic.Int64
			tkn, revs := newRenewer(t, storeFunc(func(_, _ string) error {
				if saves.Add(1) > 1 {
					return nil // the operator's
				}
				close(started)
				<-finish
				return saveErr
			}))
			resp := issue(t, tkn)
			done := make(chan error, 1)
			go func() { _, err := tkn.Renew(resp.AccessToken, 0); done <- err }()
			<-started
			if _, err := revs.Revoke("token", resp.Claims.Jti); err != nil {
				t.Fatal(err)
			}
			// Already canceled, so a check has nothing to wait for.
			checked := make(chan bool, 1)
			go func() { checked <- revs.IsRevoked(resp.Claims) }()
			select {
			case r := <-checked:
				if !r {
					t.Error("the canceled token is still accepted")
				}
			case <-time.After(2 * time.Second):
				t.Error("a check of a canceled token waits for the renewal")
			}
			close(finish)
			if err := <-done; !errors.Is(err, token.ErrTokenRevoked) {
				t.Errorf("renewal = %v, want ErrTokenRevoked", err)
			}
		})
	}
}

// net/http recovers a panic in a request and the broker runs on. A panic in a
// save must not leave the queue or the token locked behind it, and it counts
// as not saved.
func TestPanicInSave_NothingStaysLocked(t *testing.T) {
	var saves atomic.Int64
	_, revs := newRenewer(t, storeFunc(func(_, _ string) error {
		if saves.Add(1) == 1 {
			panic("driver bug")
		}
		return nil
	}))
	func() {
		defer func() {
			if recover() == nil {
				t.Error("the panic was swallowed")
			}
		}()
		_ = revs.RevokeByJTI("a")
	}()

	done := make(chan struct{})
	go func() {
		defer close(done)
		if revs.IsRevoked(&token.TknClaims{Jti: "a", Sub: "s"}) {
			t.Error("the token counts as revoked, but its save never happened")
		}
		for _, jti := range []string{"b", "a"} {
			if err := revs.RevokeByJTI(jti); err != nil {
				t.Errorf("%s after the panic: %v", jti, err)
			}
		}
	}()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("still blocked 5 s after the panic")
	}
}
