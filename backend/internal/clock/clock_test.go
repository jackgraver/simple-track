package clock

import (
	"testing"
	"time"
)

func TestSetAndReset(t *testing.T) {
	t.Cleanup(Reset)
	target := time.Date(2026, 1, 15, 12, 0, 0, 0, time.UTC)
	Set(target)
	if got := Now(); got.Sub(target).Abs() > time.Second {
		t.Fatalf("Now() = %v, want ~%v", got, target)
	}
	Reset()
	if got := Now(); time.Since(got).Abs() > time.Second {
		t.Fatalf("after Reset Now() = %v, want real time", got)
	}
}

func TestMonthStartOnTheLastDayOfAMonth(t *testing.T) {
	t.Cleanup(Reset)
	Set(time.Date(2026, 1, 31, 12, 0, 0, 0, time.Local))
	for offset, want := range map[int]time.Time{
		-2: time.Date(2025, 11, 1, 0, 0, 0, 0, time.Local),
		0:  time.Date(2026, 1, 1, 0, 0, 0, 0, time.Local),
		1:  time.Date(2026, 2, 1, 0, 0, 0, 0, time.Local),
		13: time.Date(2027, 2, 1, 0, 0, 0, 0, time.Local),
	} {
		if got := MonthStart(offset); !got.Equal(want) {
			t.Errorf("MonthStart(%d) = %v, want %v", offset, got, want)
		}
	}
}
