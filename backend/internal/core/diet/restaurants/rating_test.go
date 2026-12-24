package restaurants

import "testing"

func TestDerivedRating(t *testing.T) {
	for _, tc := range []struct {
		name    string
		ratings []float64
		want    *float64
	}{
		{"nothing rated", nil, nil},
		{"one dish", []float64{4}, ptr(4)},
		{"order does not matter", []float64{2, 5}, ptr(4)},
		{"one bad dish barely moves a great place", []float64{5, 5, 1}, ptr(4.43)},
		{"best dishes lead", []float64{3, 3, 3, 5}, ptr(4.07)},
	} {
		got := DerivedRating(tc.ratings)
		if (got == nil) != (tc.want == nil) || (got != nil && *got != *tc.want) {
			t.Errorf("%s: DerivedRating(%v) = %v, want %v", tc.name, tc.ratings, show(got), show(tc.want))
		}
	}
}

func ptr(v float64) *float64 { return &v }

func show(v *float64) any {
	if v == nil {
		return nil
	}
	return *v
}
