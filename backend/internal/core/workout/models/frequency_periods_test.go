package models

import "testing"

func TestPeriodsUntilDue(t *testing.T) {
	f := Frequency{EveryN: 3, EveryOffset: 1, EveryUnit: UnitWeek}
	for p, want := range []int{1, 0, 2, 1, 0, 2} {
		if got := f.PeriodsUntilDue(p); got != want {
			t.Errorf("period %d: got %d, want %d", p, got, want)
		}
	}
	if (Frequency{EveryN: 1, EveryUnit: UnitMonth}).Always() {
		t.Error("first session of every month is not every session")
	}
	if !(Frequency{}).Always() || !EverySession.Always() {
		t.Error("the zero value and EverySession are every session")
	}
}
