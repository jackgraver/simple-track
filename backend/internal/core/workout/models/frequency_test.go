package models

import "testing"

func TestSessionsUntilDue(t *testing.T) {
	tests := []struct {
		f    Frequency
		want []int
	}{
		{Frequency{}, []int{0, 0, 0}},
		{EverySession, []int{0, 0, 0}},
		{Frequency{EveryN: 3}, []int{0, 2, 1, 0, 2, 1, 0}},
		{Frequency{EveryN: 3, EveryOffset: 2}, []int{2, 1, 0, 2, 1, 0}},
		{Frequency{EveryN: 2, EveryOffset: 1}, []int{1, 0, 1, 0}},
	}
	for _, tt := range tests {
		for i, want := range tt.want {
			if got := tt.f.SessionsUntilDue(i + 1); got != want {
				t.Errorf("%+v session %d: got %d, want %d", tt.f, i+1, got, want)
			}
		}
	}
}
