// SPDX-License-Identifier: LicenseRef-PolyForm-Internal-Use-1.0.0

package store

import (
	"database/sql/driver"
	"fmt"
	"slices"
	"sync"
	"testing"
	"time"

	"modernc.org/sqlite"
)

// The driver keeps one list of SQL functions for the whole process, so this
// may run only once.
var registerSleep = sync.OnceValue(func() error {
	return sqlite.RegisterScalarFunction("test_sleep_ms", 1,
		func(_ *sqlite.FunctionContext, args []driver.Value) (driver.Value, error) {
			ms, _ := args[0].(int64)
			time.Sleep(time.Duration(ms) * time.Millisecond)
			return ms, nil
		})
})

// slowCancelDB returns a store in which saving a cancel takes the given number
// of milliseconds, as on a slow disk: the write itself is slow, and it holds
// the database until it ends. ms is SQL and may use NEW.target.
func slowCancelDB(t *testing.T, ms string) *SqlStore {
	t.Helper()
	if err := registerSleep(); err != nil {
		t.Fatal(err)
	}
	s := auditDB(t)
	if _, err := s.db.Exec(`CREATE TRIGGER slow_cancel AFTER INSERT ON revocations
		BEGIN SELECT test_sleep_ms(` + ms + `); END`); err != nil {
		t.Fatal(err)
	}
	return s
}

// Calls are served in the order they came. Go's own pool hands its connection
// to any waiter, so on a slow disk an unlucky call was passed over until it
// gave up while later ones were served.
func TestSlowDisk_ServedInOrder(t *testing.T) {
	s := slowCancelDB(t, `CASE NEW.target WHEN 'first' THEN 700 ELSE 2 END`)
	var wg sync.WaitGroup
	save := func(target string) {
		started := make(chan struct{})
		wg.Go(func() {
			close(started)
			if err := s.SaveRevocation("token", target); err != nil {
				t.Errorf("%s: %v", target, err)
			}
		})
		<-started
		time.Sleep(25 * time.Millisecond) // let it join before the next one starts
	}
	want := []string{"first"}
	save("first")
	for i := range 12 {
		target := fmt.Sprintf("jti-%02d", i)
		want = append(want, target)
		save(target)
	}
	wg.Wait()

	rows, err := s.db.Query(`SELECT target FROM revocations ORDER BY id`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var got []string
	for rows.Next() {
		var target string
		if err := rows.Scan(&target); err != nil {
			t.Fatal(err)
		}
		got = append(got, target)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(got, want) {
		t.Errorf("saved in the order\n%v\nwant the order they came\n%v", got, want)
	}
}

// A slow database is not a stuck one, as long as no single write takes the full
// wait. When more work is waiting than it can do in that time, some calls give
// up, but the next ones must still get the full wait: cutting it short turned
// one unlucky call into many failures.
func TestSlowDisk_NeverShortensTheWait(t *testing.T) {
	s := slowCancelDB(t, `100`)
	const (
		crowd = 40 // 4 s of work, twice what fits in the wait
		again = 4  // fits in the wait even if the disk itself adds 200 ms to each
	)
	gaveUp := make(chan struct{}, crowd)
	for i := range crowd {
		go func() {
			if s.SaveRevocation("token", fmt.Sprintf("crowd-%d", i)) != nil {
				gaveUp <- struct{}{}
			}
		}()
	}
	results := make(chan error, again)
	for i := range again {
		select {
		case <-gaveUp:
		case <-time.After(10 * time.Second):
			t.Fatal("too few calls gave up: the crowd is too small to test this")
		}
		go func() { results <- s.SaveRevocation("token", fmt.Sprintf("again-%d", i)) }()
	}
	failed := 0
	for range again {
		if err := <-results; err != nil {
			failed++
			t.Log(err)
		}
	}
	if failed > 0 {
		t.Errorf("%d of %d calls gave up early on a database that was slow but answering", failed, again)
	}
}
