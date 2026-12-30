package restaurants

import (
	"fmt"
	"net/http"
	"testing"

	"be-simpletracker/internal/database/twousers"

	"github.com/gin-gonic/gin"
)

// Two-user tests (Postgres only, TEST_DATABASE_URL): Alice's restaurants, Bob's token.

func restaurantsAPI(t *testing.T) (*twousers.Harness, *twousers.API) {
	h := twousers.New(t)
	api := h.RouterAt("/diet", func(g *gin.RouterGroup) { Register(g.Group("/restaurants")) })
	return h, api
}

type dishJSON struct {
	ID     uint     `json:"ID"`
	Name   string   `json:"name"`
	Rating *float64 `json:"rating"`
}

type restaurantJSON struct {
	ID             uint       `json:"ID"`
	Name           string     `json:"name"`
	Status         string     `json:"status"`
	Priority       *int       `json:"priority"`
	RatingOverride *float64   `json:"rating_override"`
	Rating         *float64   `json:"rating"`
	DerivedRating  *float64   `json:"derived_rating"`
	DishCount      int        `json:"dish_count"`
	UserID         *uint      `json:"user_id"`
	Dishes         []dishJSON `json:"dishes"`
}

func addRestaurant(t *testing.T, api *twousers.API, u twousers.User, body map[string]any) restaurantJSON {
	t.Helper()
	var out struct{ Restaurant restaurantJSON }
	api.Do(u, http.MethodPost, "/restaurants", body).Status(t, http.StatusOK).JSON(t, &out)
	return out.Restaurant
}

func listRestaurants(t *testing.T, api *twousers.API, u twousers.User) []restaurantJSON {
	t.Helper()
	var out struct{ Restaurants []restaurantJSON }
	api.Do(u, http.MethodGet, "/restaurants", nil).Status(t, http.StatusOK).JSON(t, &out)
	return out.Restaurants
}

func postDish(t *testing.T, api *twousers.API, u twousers.User, restaurantID uint, body map[string]any) (dishJSON, restaurantJSON) {
	t.Helper()
	var out struct {
		Dish       dishJSON
		Restaurant restaurantJSON
	}
	api.Do(u, http.MethodPost, fmt.Sprintf("/restaurants/%d/dishes", restaurantID), body).Status(t, http.StatusOK).JSON(t, &out)
	return out.Dish, out.Restaurant
}

func names(rs []restaurantJSON) []string {
	out := make([]string, len(rs))
	for i, r := range rs {
		out[i] = r.Name
	}
	return out
}

func TestRestaurants_eachUserSeesOnlyTheirOwn(t *testing.T) {
	h, api := restaurantsAPI(t)
	alices := addRestaurant(t, api, h.Alice, map[string]any{"name": "Sushi Taro"})
	dish, _ := postDish(t, api, h.Alice, alices.ID, map[string]any{"name": "Nigiri", "rating": 5})

	if got := listRestaurants(t, api, h.Bob); len(got) != 0 {
		t.Fatalf("Bob sees %+v, want none", got)
	}
	got := listRestaurants(t, api, h.Alice)
	if len(got) != 1 || got[0].Name != "Sushi Taro" || got[0].UserID != nil {
		t.Fatalf("Alice sees %+v, want only Sushi Taro and no user_id", got)
	}

	base := fmt.Sprintf("/restaurants/%d", alices.ID)
	api.Do(h.Bob, http.MethodGet, base, nil).NotFound(t)
	api.Do(h.Bob, http.MethodPatch, base, map[string]any{"name": "Mine"}).NotFound(t)
	api.Do(h.Bob, http.MethodDelete, base, nil).NotFound(t)
	api.Do(h.Bob, http.MethodPost, base+"/dishes", map[string]any{"name": "Sneaky"}).NotFound(t)
	api.Do(h.Bob, http.MethodPatch, fmt.Sprintf("%s/dishes/%d", base, dish.ID), map[string]any{"rating": 1}).NotFound(t)
	api.Do(h.Bob, http.MethodDelete, fmt.Sprintf("%s/dishes/%d", base, dish.ID), nil).NotFound(t)
	api.Do(h.Bob, http.MethodPut, "/restaurants/want-to-try/order", map[string]any{"ids": []uint{alices.ID}}).Status(t, http.StatusBadRequest)
	api.Do(twousers.Anonymous, http.MethodGet, "/restaurants", nil).Status(t, http.StatusUnauthorized)

	var detail struct{ Restaurant restaurantJSON }
	api.Do(h.Alice, http.MethodGet, base, nil).Status(t, http.StatusOK).JSON(t, &detail)
	if detail.Restaurant.Name != "Sushi Taro" || len(detail.Restaurant.Dishes) != 1 || *detail.Restaurant.Dishes[0].Rating != 5 {
		t.Fatalf("Alice's restaurant after Bob's attempts: %+v", detail.Restaurant)
	}
}

func TestRestaurants_firstDishMarksTriedAndRatingsRollUp(t *testing.T) {
	h, api := restaurantsAPI(t)
	r := addRestaurant(t, api, h.Alice, map[string]any{"name": "Nonna's", "cuisine": "Italian"})
	if r.Status != "want_to_try" || r.Priority == nil || *r.Priority != 1 {
		t.Fatalf("new restaurant: %+v, want want_to_try at priority 1", r)
	}

	_, after := postDish(t, api, h.Alice, r.ID, map[string]any{"name": "Cacio e pepe", "rating": 5})
	if after.Status != "tried" || after.Priority != nil {
		t.Fatalf("after the first dish: %+v, want tried with no priority", after)
	}
	postDish(t, api, h.Alice, r.ID, map[string]any{"name": "Tiramisu", "rating": 5})
	bad, after := postDish(t, api, h.Alice, r.ID, map[string]any{"name": "Bread", "rating": 1})
	if after.DerivedRating == nil || *after.DerivedRating != 4.43 || *after.Rating != 4.43 || after.DishCount != 3 {
		t.Fatalf("derived rating: %+v, want 4.43 from 3 dishes", after)
	}

	api.Do(h.Alice, http.MethodPost, fmt.Sprintf("/restaurants/%d/dishes", r.ID), map[string]any{"name": " bread "}).
		Status(t, http.StatusConflict)

	var patched struct{ Restaurant restaurantJSON }
	api.Do(h.Alice, http.MethodPatch, fmt.Sprintf("/restaurants/%d", r.ID), map[string]any{"rating_override": 3}).
		Status(t, http.StatusOK).JSON(t, &patched)
	if *patched.Restaurant.Rating != 3 || *patched.Restaurant.DerivedRating != 4.43 {
		t.Fatalf("override: %+v, want rating 3 and derived 4.43", patched.Restaurant)
	}
	api.Do(h.Alice, http.MethodPatch, fmt.Sprintf("/restaurants/%d", r.ID), map[string]any{"rating_override": nil}).
		Status(t, http.StatusOK).JSON(t, &patched)
	if patched.Restaurant.RatingOverride != nil || *patched.Restaurant.Rating != 4.43 {
		t.Fatalf("cleared override: %+v", patched.Restaurant)
	}

	var removed struct{ Restaurant restaurantJSON }
	api.Do(h.Alice, http.MethodDelete, fmt.Sprintf("/restaurants/%d/dishes/%d", r.ID, bad.ID), nil).
		Status(t, http.StatusOK).JSON(t, &removed)
	if *removed.Restaurant.Rating != 5 || removed.Restaurant.DishCount != 2 {
		t.Fatalf("after deleting the bad dish: %+v, want 5 from 2 dishes", removed.Restaurant)
	}

	api.Do(h.Alice, http.MethodPatch, fmt.Sprintf("/restaurants/%d", r.ID), map[string]any{"rating_override": 4.2}).
		Status(t, http.StatusBadRequest)
	api.Do(h.Alice, http.MethodPost, fmt.Sprintf("/restaurants/%d/dishes", r.ID), map[string]any{"name": "Soup", "rating": 0}).
		Status(t, http.StatusBadRequest)
	api.Do(h.Alice, http.MethodPost, "/restaurants", map[string]any{"name": "  "}).Status(t, http.StatusBadRequest)
	api.Do(h.Alice, http.MethodPost, "/restaurants", map[string]any{"name": "X", "status": "loved"}).Status(t, http.StatusBadRequest)
}

func TestRestaurants_listOrderAndReorder(t *testing.T) {
	h, api := restaurantsAPI(t)
	a := addRestaurant(t, api, h.Alice, map[string]any{"name": "A"})
	b := addRestaurant(t, api, h.Alice, map[string]any{"name": "B"})
	c := addRestaurant(t, api, h.Alice, map[string]any{"name": "C"})
	good := addRestaurant(t, api, h.Alice, map[string]any{"name": "Good", "status": "tried"})
	okay := addRestaurant(t, api, h.Alice, map[string]any{"name": "Okay", "status": "tried"})
	addRestaurant(t, api, h.Alice, map[string]any{"name": "Unrated", "status": "tried"})
	postDish(t, api, h.Alice, okay.ID, map[string]any{"name": "x", "rating": 3})
	postDish(t, api, h.Alice, good.ID, map[string]any{"name": "y", "rating": 4.5})

	want := "[A B C Good Okay Unrated]"
	if got := fmt.Sprint(names(listRestaurants(t, api, h.Alice))); got != want {
		t.Fatalf("list order %s, want %s", got, want)
	}

	api.Do(h.Alice, http.MethodPut, "/restaurants/want-to-try/order", map[string]any{"ids": []uint{c.ID, a.ID}}).
		Status(t, http.StatusNoContent)
	if got := fmt.Sprint(names(listRestaurants(t, api, h.Alice))[:3]); got != "[C B A]" {
		t.Fatalf("after swapping A and C: %s, want [C B A]", got)
	}
	api.Do(h.Alice, http.MethodPut, "/restaurants/want-to-try/order", map[string]any{"ids": []uint{b.ID, good.ID}}).
		Status(t, http.StatusBadRequest)

	api.Do(h.Alice, http.MethodPatch, fmt.Sprintf("/restaurants/%d", good.ID), map[string]any{"status": "want_to_try"}).
		Status(t, http.StatusOK)
	if got := fmt.Sprint(names(listRestaurants(t, api, h.Alice))[:4]); got != "[C B A Good]" {
		t.Fatalf("a restaurant moved back to want to try goes last: %s", got)
	}

	api.Do(h.Alice, http.MethodDelete, fmt.Sprintf("/restaurants/%d", okay.ID), nil).Status(t, http.StatusNoContent)
	api.Do(h.Alice, http.MethodGet, fmt.Sprintf("/restaurants/%d", okay.ID), nil).NotFound(t)
}
