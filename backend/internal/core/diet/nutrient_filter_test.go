package diet

import (
	"slices"
	"testing"
)

func TestParseNutrientFilters(t *testing.T) {
	got, err := ParseNutrientFilters(" high-protein,,low-carbs ")
	if err != nil || !slices.Equal(got, []NutrientFilter{HighProtein, LowCarbs}) {
		t.Fatalf("got %v, %v", got, err)
	}
	if got, err := ParseNutrientFilters(""); err != nil || len(got) != 0 {
		t.Fatalf("empty: got %v, %v", got, err)
	}
	if _, err := ParseNutrientFilters("high-protein,tasty"); err == nil {
		t.Fatal("unknown filter accepted")
	}
}
