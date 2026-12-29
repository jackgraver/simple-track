package restaurants

import (
	"cmp"
	"math"
	"slices"
)

// DerivedRating weights the rated dishes by rank, best first (1, 1/2, 1/4, ...), so the dishes worth
// ordering again set the score and one bad dish barely moves it. Nil when nothing is rated.
func DerivedRating(ratings []float64) *float64 {
	if len(ratings) == 0 {
		return nil
	}
	sorted := slices.Clone(ratings)
	slices.SortFunc(sorted, func(a, b float64) int { return cmp.Compare(b, a) })
	var sum, weights float64
	w := 1.0
	for _, r := range sorted {
		sum += w * r
		weights += w
		w /= 2
	}
	v := math.Round(sum/weights*100) / 100
	return &v
}
