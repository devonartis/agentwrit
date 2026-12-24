// SPDX-License-Identifier: LicenseRef-PolyForm-Internal-Use-1.0.0

package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
)

// pagedBroker answers like GET /v1/audit/events on a log that grows with every
// request, as it does while agents work.
type pagedBroker struct {
	*httptest.Server
	size    int
	signIns int
	pages   int
	expires int                                             // expires_in of a sign-in
	broken  func(page int, w http.ResponseWriter) (ok bool) // answers in place of the broker
}

func newPagedBroker(t *testing.T, size int) *pagedBroker {
	b := &pagedBroker{size: size, expires: 300}
	b.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/v1/admin/auth" {
			b.signIns++
			b.size++
			_, _ = fmt.Fprintf(w, `{"access_token":"t%d","expires_in":%d}`, b.signIns, b.expires)
			return
		}
		b.pages++
		if b.broken != nil && b.broken(b.pages, w) {
			return
		}
		q := r.URL.Query()
		for name := range q {
			if name != "limit" && name != "offset" {
				t.Errorf("the export sent the filter %q", name)
			}
		}
		limit, _ := strconv.Atoi(q.Get("limit"))
		offset, _ := strconv.Atoi(q.Get("offset"))
		_, _ = w.Write([]byte(pageOf(b.size, offset, limit)))
		b.size += 7
	}))
	t.Cleanup(b.Close)
	t.Setenv("AACTL_BROKER_URL", b.URL)
	t.Setenv("AACTL_ADMIN_SECRET", "s")
	return b
}

func pageOf(size, offset, limit int) string {
	events := []string{}
	for i := offset; i < min(size, offset+min(limit, 1000)); i++ {
		events = append(events, fmt.Sprintf(`{"id":"evt-%06d","detail":"\u003c日本 | \ufffd","bytes_transferred":9223372036854775807}`, i+1))
	}
	return fmt.Sprintf(`{"events":[%s],"total":%d,"offset":%d,"limit":%d}`, strings.Join(events, ","), size, offset, limit)
}

func runExport(t *testing.T) (string, error) {
	t.Helper()
	var out bytes.Buffer
	auditExportCmd.SetOut(&out)
	t.Cleanup(func() { auditExportCmd.SetOut(nil) })
	err := auditExportCmd.RunE(auditExportCmd, nil)
	return out.String(), err
}

func TestAuditExport_AllPagesOneSignIn(t *testing.T) {
	for _, size := range []int{0, 1, 998, 999, 1000, 2500} {
		t.Run(strconv.Itoa(size), func(t *testing.T) {
			b := newPagedBroker(t, size)
			out, err := runExport(t)
			if err != nil {
				t.Fatal(err)
			}
			want := size + 1 // its own sign-in is in the log when the first page is read
			var doc struct {
				Events               []json.RawMessage
				Total, Offset, Limit *int
			}
			if err := json.Unmarshal([]byte(out), &doc); err != nil {
				t.Fatalf("not one JSON document: %v", err)
			}
			if doc.Total == nil || doc.Offset == nil || doc.Limit == nil {
				t.Fatal("a field of the API's answer is missing")
			}
			if len(doc.Events) != want || *doc.Total != want || *doc.Offset != 0 || *doc.Limit != want {
				t.Errorf("%d events, total %d, offset %d, limit %d; want %d", len(doc.Events), *doc.Total, *doc.Offset, *doc.Limit, want)
			}
			for i, e := range doc.Events {
				if !strings.HasPrefix(string(e), fmt.Sprintf(`{"id":"evt-%06d",`, i+1)) {
					t.Fatalf("entry %d is %s", i+1, e)
				}
				if !strings.HasSuffix(string(e), `"detail":"\u003c日本 | \ufffd","bytes_transferred":9223372036854775807}`) {
					t.Fatalf("entry %d is not as the broker sent it: %s", i+1, e)
				}
			}
			if b.signIns != 1 || b.pages != (want+999)/1000 {
				t.Errorf("%d sign-ins and %d pages", b.signIns, b.pages)
			}
		})
	}
}

// A token lasts 5 minutes by default. A large export over a slow line takes
// longer, and must not fail for that every time.
func TestAuditExport_SignsInAgainBeforeTheTokenEnds(t *testing.T) {
	b := newPagedBroker(t, 2500)
	b.expires = -1
	if _, err := runExport(t); err != nil {
		t.Fatal(err)
	}
	if b.signIns != 3 {
		t.Errorf("%d sign-ins for 3 pages with a token that is over at once, want 3", b.signIns)
	}
}

// What an interrupted export leaves behind must never pass for a whole log.
func TestAuditExport_FailureHalfwayIsNeverACompleteFile(t *testing.T) {
	answer := func(status int, body string) func(http.ResponseWriter) {
		return func(w http.ResponseWriter) {
			w.WriteHeader(status)
			_, _ = w.Write([]byte(body))
		}
	}
	asked := 0 // the position of the page the broken answer is for
	tests := []struct {
		name   string
		answer func(http.ResponseWriter)
	}{
		{"error answer", answer(500, `{"detail":"x"}`)},
		{"connection lost", func(w http.ResponseWriter) {
			w.Header().Set("Content-Length", "100000")
			_, _ = w.Write([]byte(`{"events":[`))
		}},
		{"not JSON", answer(200, "<html>")},
		{"empty answer", answer(200, `{}`)},
		{"fewer entries than there are", answer(200, `{"events":[{}],"total":2501,"offset":1000,"limit":1000}`)},
		{"the log became shorter", answer(200, pageOf(2000, 1000, 1000))},
		{"a total below zero", func(w http.ResponseWriter) {
			_, _ = w.Write([]byte(`{"events":[],"total":-1,"offset":` + strconv.Itoa(asked) + `,"limit":1000}`))
		}},
		{"another page than asked for", answer(200, pageOf(9000, 5000, 1000))},
	}
	for _, tt := range tests {
		for _, page := range []int{1, 2, 3} {
			t.Run(fmt.Sprintf("%s, page %d", tt.name, page), func(t *testing.T) {
				b := newPagedBroker(t, 2500)
				b.broken = func(n int, w http.ResponseWriter) bool {
					if n == page {
						asked = (page - 1) * 1000
						tt.answer(w)
					}
					return n == page
				}
				out, err := runExport(t)
				if err == nil {
					t.Fatalf("no error; output ends in %.80q", out[max(0, len(out)-80):])
				}
				if json.Valid([]byte(out)) {
					t.Error("the output of a failed export is a valid document")
				}
			})
		}
	}
}

type fullDisk struct{ room int }

func (d *fullDisk) Write(p []byte) (int, error) {
	if d.room -= len(p); d.room < 0 {
		return 0, errors.New("no space left on device")
	}
	return len(p), nil
}

func TestAuditExport_OutputCannotBeWritten(t *testing.T) {
	newPagedBroker(t, 2500)
	whole, err := runExport(t)
	if err != nil {
		t.Fatal(err)
	}
	for _, room := range []int{0, 100, len(whole) - 1} {
		newPagedBroker(t, 2500)
		auditExportCmd.SetOut(&fullDisk{room: room})
		if err := auditExportCmd.RunE(auditExportCmd, nil); err == nil {
			t.Errorf("room for %d of %d bytes: no error", room, len(whole))
		}
	}
}
