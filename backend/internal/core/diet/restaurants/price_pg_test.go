package restaurants

import (
	"fmt"
	"net/http"
	"testing"
)

func TestDishPrice(t *testing.T) {
	h, api := restaurantsAPI(t)
	r := addRestaurant(t, api, h.Alice, map[string]any{"name": "Pizzaface"})
	type result struct {
		Dish struct {
			ID    uint
			Price *float64
		}
	}
	base := fmt.Sprintf("/restaurants/%d/dishes", r.ID)
	var got result
	api.Do(h.Alice, http.MethodPost, base, map[string]any{"name": "Slice", "price": 6.5}).Status(t, http.StatusOK).JSON(t, &got)
	if got.Dish.Price == nil || *got.Dish.Price != 6.5 {
		t.Fatalf("price = %v, want 6.5", got.Dish.Price)
	}
	dish := fmt.Sprintf("%s/%d", base, got.Dish.ID)
	api.Do(h.Alice, http.MethodPatch, dish, map[string]any{"price": -1}).Status(t, http.StatusBadRequest)
	api.Do(h.Alice, http.MethodPatch, dish, map[string]any{"price": 100000}).Status(t, http.StatusBadRequest)

	var kept, cleared result
	api.Do(h.Alice, http.MethodPatch, dish, map[string]any{"name": "Big slice"}).Status(t, http.StatusOK).JSON(t, &kept)
	if kept.Dish.Price == nil || *kept.Dish.Price != 6.5 {
		t.Errorf("price after a rename = %v, want 6.5", kept.Dish.Price)
	}
	api.Do(h.Alice, http.MethodPatch, dish, map[string]any{"price": nil}).Status(t, http.StatusOK).JSON(t, &cleared)
	if cleared.Dish.Price != nil {
		t.Errorf("price after null = %v, want none", *cleared.Dish.Price)
	}
}
