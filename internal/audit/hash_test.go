// SPDX-License-Identifier: LicenseRef-PolyForm-Internal-Use-1.0.0

package audit

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"reflect"
	"sort"
	"strings"
	"testing"
	"time"
)

var hashTime = time.Date(2026, 12, 23, 19, 0, 0, 500_000_000, time.UTC)

// oldHash is the hash an earlier release gave an entry.
func oldHash(e AuditEvent) string {
	h := hexSum(appendOldRule(nil, &e))
	return string(h[:])
}

func TestComputeHash_FixedExample(t *testing.T) {
	got := computeHash(AuditEvent{ID: "evt-000001", Timestamp: hashTime, EventType: "token_revoked",
		AgentID: "naïve | x", Outcome: "success", DelegDepth: 2, PrevHash: strings.Repeat("0", 64)})
	// Computed by a separate program. If this changes, every saved entry stops checking.
	if want := "8e17b5b5623761e9edc83df7d881e970e3768106cc566edcf84905dcd413080d"; got != want {
		t.Fatalf("computeHash = %s, want %s", got, want)
	}
}

func TestComputeHash_EntriesThatDifferNeverShareAHash(t *testing.T) {
	tests := []struct {
		name string
		a, b AuditEvent
	}{
		{"separator moves from task to agent", AuditEvent{AgentID: "a", TaskID: "b|c"}, AuditEvent{AgentID: "a|b", TaskID: "c"}},
		{"separator moves out of the detail", AuditEvent{OrchID: "o", Detail: "x | y"}, AuditEvent{OrchID: "o|x ", Detail: " y"}},
		{"value that imitates the next field", AuditEvent{AgentID: "a\ndetail:1:x"}, AuditEvent{AgentID: "a", Detail: "x"}},
		{"value in one field or the other", AuditEvent{AgentID: "x"}, AuditEvent{TaskID: "x"}},
		{"number moves between fields", AuditEvent{DelegDepth: 7}, AuditEvent{BytesTransferred: 7}},
		{"large numbers", AuditEvent{BytesTransferred: 1<<63 - 1}, AuditEvent{BytesTransferred: 1<<63 - 2}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if computeHash(tt.a) == computeHash(tt.b) {
				t.Errorf("same hash for %+v and %+v", tt.a, tt.b)
			}
		})
	}
}

// hashFromJSON is the documented rule applied to what the API returns, as
// somebody outside the broker would write it.
func hashFromJSON(t *testing.T, e AuditEvent) string {
	t.Helper()
	raw, err := json.Marshal(e)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	dec := json.NewDecoder(strings.NewReader(string(raw)))
	dec.UseNumber()
	fields := map[string]any{}
	if err := dec.Decode(&fields); err != nil {
		t.Fatalf("decode: %v", err)
	}
	names := make([]string, 0, len(fields))
	for name := range fields {
		names = append(names, name)
	}
	sort.Strings(names)
	text := "agentwrit-audit-v2\n"
	for _, name := range names {
		value := fmt.Sprint(fields[name])
		if name != "hash" && value != "" && fields[name] != json.Number("0") {
			text += fmt.Sprintf("%s:%d:%s\n", name, len(value), value)
		}
	}
	sum := sha256.Sum256([]byte(text))
	return hex.EncodeToString(sum[:])
}

// A field added to AuditEvent and forgotten in the hash could be edited
// unnoticed. This finds it by the field, not by a list kept here.
func TestComputeHash_CoversEveryFieldTheAPIReturns(t *testing.T) {
	base := AuditEvent{Timestamp: hashTime}
	typ := reflect.TypeOf(base)
	for i := range typ.NumField() {
		field := typ.Field(i)
		if field.Name == "Hash" {
			continue
		}
		t.Run(field.Name, func(t *testing.T) {
			changed := base
			v := reflect.ValueOf(&changed).Elem().Field(i)
			switch v.Interface().(type) {
			case string:
				v.SetString("x")
			case int, int64:
				v.SetInt(7)
			case time.Time:
				v.Set(reflect.ValueOf(hashTime.Add(time.Nanosecond)))
			default:
				t.Fatalf("only text and whole numbers may be added to AuditEvent, not %s", v.Type())
			}
			if computeHash(changed) == computeHash(base) {
				t.Errorf("changing %s does not change the hash", field.Name)
			}
			if computeHash(changed) != hashFromJSON(t, changed) {
				t.Errorf("the hash of %s cannot be recomputed from the API's JSON", field.Name)
			}
		})
	}
}

func TestComputeHash_CanBeRecomputedFromTheAPI(t *testing.T) {
	values := []string{"", "plain", "a | b", "日本語 naïve", "tab\tnull\x00bell\x07", "quote\"back\\slash", "<a&b>\u2028",
		"bad\xff\xfebytes", "cut\xe6\x97", "\ufffd", "agentwrit-audit-v2\nid:1:x\n", "0"}
	for i, v := range values {
		e := AuditEvent{ID: "evt-000001", Timestamp: hashTime, EventType: "t", AgentID: v, Detail: v + "|" + values[len(values)-1-i],
			Resource: v, DelegDepth: i, BytesTransferred: int64(i) << 50, PrevHash: genesisHash}
		if computeHash(e) != hashFromJSON(t, e) {
			t.Errorf("value %q: the hash cannot be recomputed from the API's JSON", v)
		}
	}
}

// Every entry written since v1.0.0 has this hash. It must keep checking.
func TestOldHash_FixedExample(t *testing.T) {
	e := AuditEvent{ID: "evt-000001", Timestamp: hashTime, EventType: "token_revoked", AgentID: "naïve | x",
		Outcome: "success", DelegDepth: 2, PrevHash: genesisHash}
	sum := sha256.Sum256([]byte(genesisHash + "|evt-000001|2026-12-23T19:00:00.5Z|token_revoked|naïve | x|||||success|2||0"))
	if got, want := oldHash(e), hex.EncodeToString(sum[:]); got != want {
		t.Fatalf("oldHash = %s, want %s", got, want)
	}
}

func TestRecord_EveryTextFieldIsEscapedBeforeHashing(t *testing.T) {
	al := NewAuditLog(nil)
	bad := "x\xff\ny"
	al.Record("x\ny", bad, bad, bad, bad, WithResource(bad), WithOutcome(bad), WithDelegChainHash(bad))
	e := al.Events()[0]
	v := reflect.ValueOf(e)
	for i := range v.NumField() {
		if s, ok := v.Field(i).Interface().(string); ok && s != printable(s) {
			t.Errorf("%s was saved unescaped: %q", v.Type().Field(i).Name, s)
		}
	}
	if e.Hash != computeHash(e) {
		t.Error("the hash does not cover what was saved")
	}
}
