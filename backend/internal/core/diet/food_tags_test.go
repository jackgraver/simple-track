package diet

import (
	"slices"
	"testing"
)

func TestParseFoodTags(t *testing.T) {
	got, err := ParseFoodTags(" high-protein,,low-carb ")
	if err != nil || !slices.Equal(got, []FoodTag{TagHighProtein, TagLowCarb}) {
		t.Fatalf("got %v, %v", got, err)
	}
	if got, err := ParseFoodTags(""); err != nil || len(got) != 0 {
		t.Fatalf("empty: got %v, %v", got, err)
	}
	if _, err := ParseFoodTags("high-protein,tasty"); err == nil {
		t.Fatal("unknown tag accepted")
	}
}
