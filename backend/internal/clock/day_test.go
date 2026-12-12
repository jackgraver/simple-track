package clock

import (
	"encoding/json"
	"testing"
	"time"
)

func mustDay(s string) *Day {
	d, err := ParseDay(s)
	if err != nil {
		panic(err)
	}
	return &d
}

func TestDayJSONAndScan(t *testing.T) {
	b, err := json.Marshal(mustDay("2026-12-07"))
	if err != nil || string(b) != `"2026-12-07"` {
		t.Fatalf("marshal = %s, %v", b, err)
	}
	var back Day
	if err := json.Unmarshal([]byte(`"2027-01-31"`), &back); err != nil || back.String() != "2027-01-31" {
		t.Fatalf("unmarshal = %v, %v", back, err)
	}
	if err := json.Unmarshal([]byte(`"31/01/2027"`), &back); err == nil {
		t.Fatal("expected an error for a non-ISO date")
	}
	for _, src := range []any{
		time.Date(2026, 12, 7, 0, 0, 0, 0, time.UTC),
		"2026-12-07",
		"2026-12-07T00:00:00Z",
		[]byte("2026-12-07"),
	} {
		var got Day
		if err := got.Scan(src); err != nil || got.String() != "2026-12-07" {
			t.Errorf("Scan(%#v) = %v, %v", src, got, err)
		}
	}
}
