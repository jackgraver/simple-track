package logx

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log/slog"
	"testing"
	"time"
)

func render(t *testing.T, e *Event) map[string]any {
	t.Helper()
	var buf bytes.Buffer
	slog.New(slog.NewJSONHandler(&buf, nil)).LogAttrs(nil, slog.LevelInfo, "x", e.Attrs()...) //nolint:staticcheck
	m := map[string]any{}
	if err := json.Unmarshal(buf.Bytes(), &m); err != nil {
		t.Fatal(err)
	}
	return m
}

func TestEvent_fewQueriesStayShort(t *testing.T) {
	e := NewEvent()
	e.RecordQuery(`SELECT 1`, time.Millisecond, 1, false)
	e.RecordQuery(`SELECT 2`, time.Millisecond, 1, false)
	m := render(t, e)
	if _, ok := m["db_calls"]; ok {
		t.Errorf("a quiet request should not carry db_calls: %v", m)
	}
	if _, ok := m["db_repeated"]; ok {
		t.Errorf("no repeats expected: %v", m)
	}
}

func TestEvent_repeatedStatementIsReported(t *testing.T) {
	e := NewEvent()
	for i := 1; i <= 6; i++ { // an N+1: one lookup per item, IN lists of differing length
		in := ""
		for j := 1; j <= i; j++ {
			in += fmt.Sprintf(", $%d", j)
		}
		e.RecordQuery(`SELECT * FROM foods WHERE id IN (`+in[2:]+`)`, 2*time.Millisecond, 1, false)
	}
	e.RecordQuery(`SELECT * FROM users WHERE id = $1`, time.Millisecond, 1, false)
	m := render(t, e)

	reps, _ := m["db_repeated"].([]any)
	if len(reps) != 1 {
		t.Fatalf("want one repeated shape, got %v", m["db_repeated"])
	}
	if r := reps[0].(map[string]any); r["count"] != float64(6) {
		t.Errorf("want count 6, got %v", r)
	}
	// 7 statements is busy enough to carry the individual calls, slowest first, with positions.
	calls, _ := m["db_calls"].([]any)
	if len(calls) != 7 {
		t.Fatalf("want 7 calls, got %v", m["db_calls"])
	}
	if c := calls[len(calls)-1].(map[string]any); c["n"] != float64(7) {
		t.Errorf("the fastest call (the users lookup) should be last with n=7: %v", c)
	}
}

func TestEvent_slowRequestCarriesCalls(t *testing.T) {
	e := NewEvent()
	e.RecordQuery(`SELECT slow`, 80*time.Millisecond, 0, false)
	if _, ok := render(t, e)["db_calls"]; !ok {
		t.Error("a request with 80ms of query time should carry db_calls")
	}
}

func TestEvent_callsEnvOverride(t *testing.T) {
	e := NewEvent()
	e.RecordQuery(`SELECT 1`, time.Millisecond, 1, false)
	t.Cleanup(func() { setDBCallsMode("") })
	setDBCallsMode("always")
	if _, ok := render(t, e)["db_calls"]; !ok {
		t.Error("LOG_DB_CALLS=always should attach db_calls")
	}
	setDBCallsMode("Never")
	for i := 0; i < 10; i++ {
		e.RecordQuery(`SELECT 1`, time.Millisecond, 1, false)
	}
	if _, ok := render(t, e)["db_calls"]; ok {
		t.Error("LOG_DB_CALLS=never should omit db_calls")
	}
}

func TestEvent_memoryIsBounded(t *testing.T) {
	e := NewEvent()
	for i := 0; i < 1000; i++ {
		e.RecordQuery(fmt.Sprintf("SELECT %d", i), time.Microsecond, 0, false)
	}
	if len(e.calls) > maxCalls || len(e.reps) > maxRepShapes {
		t.Errorf("calls %d, shapes %d exceed the caps", len(e.calls), len(e.reps))
	}
	if e.DB().Queries != 1000 {
		t.Errorf("DBStats should still count every statement, got %d", e.DB().Queries)
	}
}

func TestSQLShape_groupsLongStatementsBeforeTruncating(t *testing.T) {
	in := func(n int) string {
		s := ""
		for j := 1; j <= n; j++ {
			s += fmt.Sprintf(", $%d", j)
		}
		return "SELECT *\n FROM foods WHERE id IN (" + s[2:] + ")"
	}
	// 5 and 80 placeholders: one under the log limit, one far over it, same statement.
	if a, b := SQLShape(in(5)), SQLShape(in(80)); a != b {
		t.Errorf("shapes differ:\n%s\n%s", a, b)
	}
	if got := SQLForLog(in(80)); got != "SELECT * FROM foods WHERE id IN ($?)" {
		t.Errorf("SQLForLog = %q", got)
	}
}

func TestTruncate(t *testing.T) {
	if got := Truncate("SELECT  é", 8); got != "SELECT  ..." {
		t.Errorf("got %q", got) // é is 2 bytes at offset 8: not split
	}
	if got := Truncate("abc", 3); got != "abc" {
		t.Errorf("got %q", got)
	}
	if got := Truncate("aébc", 2); got != "a..." {
		t.Errorf("got %q", got)
	}
}
