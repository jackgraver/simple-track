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

func TestStartInIsTheFirstInstantOfTheDay(t *testing.T) {
	for _, zone := range []string{"UTC", "America/Edmonton", "Asia/Tokyo", "Pacific/Kiritimati", "Pacific/Pago_Pago"} {
		loc, err := time.LoadLocation(zone)
		if err != nil {
			t.Fatal(err)
		}
		// 2026-03-08 and 2026-11-01 are DST changes in Edmonton.
		for _, s := range []string{"2026-03-08", "2026-11-01", "2026-12-07"} {
			day := *mustDay(s)
			start := day.StartIn(loc)
			if got := DayAt(start, loc); got != day {
				t.Errorf("%s %s: the start %v is on %v", zone, s, start, got)
			}
			if got := DayAt(start.Add(-time.Nanosecond), loc); got != day.AddDays(-1) {
				t.Errorf("%s %s: just before the start is on %v", zone, s, got)
			}
		}
	}
}
