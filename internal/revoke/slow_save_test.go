// SPDX-License-Identifier: LicenseRef-PolyForm-Internal-Use-1.0.0

package revoke

import (
	"errors"
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/devonartis/agentwrit/internal/token"
)

// slowStore keeps every save waiting until the test lets it finish.
type slowStore struct {
	started chan string // the target of each save as it begins
	finish  chan error  // one value ends one save
}

func newSlowStore() *slowStore {
	return &slowStore{started: make(chan string, 10), finish: make(chan error, 10)}
}

func (s *slowStore) SaveRevocation(_, target string) error {
	s.started <- target
	return <-s.finish
}

const soon = 2 * time.Second

// check runs IsRevoked and reports whether it answered in time.
func check(svc *RevSvc, c *token.TknClaims) (revoked, answered bool) {
	got := make(chan bool, 1)
	go func() { got <- svc.IsRevoked(c) }()
	select {
	case r := <-got:
		return r, true
	case <-time.After(soon):
		return false, false
	}
}

func waitStart(t *testing.T, s *slowStore, want string) {
	t.Helper()
	select {
	case got := <-s.started:
		if got != want {
			t.Fatalf("save started for %s, want %s", got, want)
		}
	case <-time.After(soon):
		t.Fatalf("save for %s did not start", want)
	}
}

// Every request that carries a token is checked here. One cancel waiting for
// the database must not stop the whole broker (private #57).
func TestSlowSave_OtherTokensAreStillChecked(t *testing.T) {
	for _, tc := range []struct {
		name   string
		cancel func(*RevSvc) error
	}{
		{"operator's cancel", func(s *RevSvc) error { _, err := s.Revoke("agent", "a"); return err }},
		{"release or renewal", func(s *RevSvc) error { return s.RevokeByJTI("a") }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			st := newSlowStore()
			svc := NewRevSvc(st)
			done := make(chan error, 1)
			go func() { done <- tc.cancel(svc) }()
			waitStart(t, st, "a")

			if revoked, ok := check(svc, &token.TknClaims{Jti: "other", Sub: "other"}); !ok || revoked {
				t.Errorf("another token: revoked=%v answered=%v, want false true", revoked, ok)
			}
			st.finish <- nil
			if err := <-done; err != nil {
				t.Errorf("cancel: %v", err)
			}
		})
	}
}

// The operator's cancel is in force before it is saved, and does not queue
// behind agents that renew.
func TestSlowSave_OperatorCancelIsNotHeldUp(t *testing.T) {
	st := newSlowStore()
	svc := NewRevSvc(st)
	done := make(chan error, 2)
	go func() { done <- svc.RevokeByJTI("renewing") }()
	waitStart(t, st, "renewing")
	go func() { _, err := svc.Revoke("agent", "bad"); done <- err }()
	waitStart(t, st, "bad")

	if revoked, ok := check(svc, &token.TknClaims{Jti: "j", Sub: "bad"}); !ok || !revoked {
		t.Errorf("canceled agent: revoked=%v answered=%v, want true true", revoked, ok)
	}
	st.finish <- nil
	st.finish <- nil
	for range 2 {
		if err := <-done; err != nil {
			t.Error(err)
		}
	}
}

// While a renewal saves the cancel of its old token, a second use of that same
// token waits for the outcome. Answering "still good" would accept a token that
// is about to be replaced; answering "revoked" would cut off an agent whose save fails.
func TestSlowSave_SameTokenWaitsForTheOutcome(t *testing.T) {
	for _, tc := range []struct {
		name string
		save error
		want bool
	}{
		{"saved", nil, true},
		{"not saved", errors.New("disk"), false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			st := newSlowStore()
			svc := NewRevSvc(st)
			done := make(chan error, 1)
			go func() { done <- svc.RevokeByJTI("a") }()
			waitStart(t, st, "a")

			got := make(chan bool, 1)
			go func() { got <- svc.IsRevoked(&token.TknClaims{Jti: "a", Sub: "s"}) }()
			select {
			case r := <-got:
				t.Fatalf("answered %v before the save ended", r)
			case <-time.After(100 * time.Millisecond):
			}
			st.finish <- tc.save
			select {
			case r := <-got:
				if r != tc.want {
					t.Errorf("revoked = %v, want %v", r, tc.want)
				}
			case <-time.After(soon):
				t.Fatal("still waiting after the save ended")
			}
			if err := <-done; (err != nil) != (tc.save != nil) {
				t.Errorf("err = %v, save = %v", err, tc.save)
			}
		})
	}
}

// The same holds while the renewal still waits behind another token's save.
func TestSlowSave_QueuedTokenWaitsForTheOutcome(t *testing.T) {
	st := newSlowStore()
	svc := NewRevSvc(st)
	done := make(chan error, 2)
	go func() { done <- svc.RevokeByJTI("first") }()
	waitStart(t, st, "first")
	go func() { done <- svc.RevokeByJTI("queued") }()
	time.Sleep(100 * time.Millisecond) // let it join the queue

	got := make(chan bool, 1)
	go func() { got <- svc.IsRevoked(&token.TknClaims{Jti: "queued", Sub: "s"}) }()
	st.finish <- nil
	waitStart(t, st, "queued")
	select {
	case r := <-got:
		t.Fatalf("answered %v before the queued token was saved", r)
	case <-time.After(100 * time.Millisecond):
	}
	st.finish <- nil
	select {
	case r := <-got:
		if !r {
			t.Error("revoked = false after the save, want true")
		}
	case <-time.After(soon):
		t.Fatal("still waiting after the save ended")
	}
	for range 2 {
		if err := <-done; err != nil {
			t.Error(err)
		}
	}
}

// oddStore fails every other save.
type oddStore struct{ n int }

func (o *oddStore) SaveRevocation(_, _ string) error {
	o.n++ // RevokeByJTI saves one at a time, so no lock; -race would object
	if o.n%2 == 0 {
		return errors.New("disk")
	}
	return nil
}

// Many checks and cancels of the same few tokens, with saves that fail: every
// waiting check has to be woken, or a request would hang forever.
func TestSlowSave_NobodyIsLeftWaiting(t *testing.T) {
	svc := NewRevSvc(&oddStore{})
	var wg sync.WaitGroup
	for g := range 16 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range 200 {
				jti := fmt.Sprintf("j%d", i) // the same few at a time in every worker
				if g%2 == 0 {
					_ = svc.RevokeByJTI(jti) // half of the saves fail on purpose, some find it canceled
				} else {
					svc.IsRevoked(&token.TknClaims{Jti: jti, Sub: "s"})
				}
			}
		}()
	}
	done := make(chan struct{})
	go func() { wg.Wait(); close(done) }()
	select {
	case <-done:
	case <-time.After(30 * time.Second):
		t.Fatal("a call is still waiting after 30 s")
	}
}
