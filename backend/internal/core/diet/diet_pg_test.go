package diet_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"reflect"
	"strings"
	"testing"
	"time"

	"be-simpletracker/internal/core/diet"
	"be-simpletracker/internal/core/diet/testutil"
	"be-simpletracker/internal/database"
	"be-simpletracker/internal/database/twousers"

	"github.com/gin-gonic/gin"
)

// Two-user tests for diet: foods are global (the admin's) or private to their creator;
// days, meals, saved meals, recipes, plans and everything under them are each user's own.
// Postgres only (TEST_DATABASE_URL), so row-level security applies.

func dietAPI(t *testing.T) (*twousers.Harness, *twousers.API) {
	h := twousers.New(t)
	return h, h.Router(func(g *gin.RouterGroup) { diet.Register(g.Group("/diet")) })
}

type idJSON struct {
	ID uint `json:"ID"`
}

func do(t *testing.T, api *twousers.API, u twousers.User, method, path string, body any, want int) *twousers.Response {
	t.Helper()
	return api.Do(u, method, path, body).Status(t, want)
}

// food creates a catalog food as u and returns its ID.
func food(t *testing.T, api *twousers.API, u twousers.User, name string, extra map[string]any) uint {
	t.Helper()
	body := map[string]any{"name": name, "serving_type": "g", "serving_amount": 100, "calories": 100, "protein": 10}
	for k, v := range extra {
		body[k] = v
	}
	var out struct {
		Food struct {
			ID        uint `json:"ID"`
			CreatedBy uint `json:"created_by"`
		} `json:"food"`
	}
	do(t, api, u, http.MethodPost, "/diet/foods", body, http.StatusCreated).JSON(t, &out)
	return out.Food.ID
}

func mealBody(name string, foodID uint, extra map[string]any) map[string]any {
	m := map[string]any{"name": name, "items": []map[string]any{{"food_id": foodID, "amount": 2}}}
	for k, v := range extra {
		m[k] = v
	}
	return m
}

// newMeal creates a meal (not logged) as u and returns its ID.
func newMeal(t *testing.T, api *twousers.API, u twousers.User, name string, foodID uint) uint {
	t.Helper()
	var out struct {
		MealID uint `json:"meal_id"`
	}
	do(t, api, u, http.MethodPost, "/diet/meals/meal/new", map[string]any{"meal": mealBody(name, foodID, nil)}, http.StatusCreated).JSON(t, &out)
	return out.MealID
}

// today is the caller's diet day for today (created on first read) and its plan.
func today(t *testing.T, api *twousers.API, u twousers.User) (dayID, planID uint) {
	t.Helper()
	var out struct {
		Day struct {
			ID     uint `json:"ID"`
			PlanID uint `json:"plan_id"`
		} `json:"day"`
	}
	do(t, api, u, http.MethodGet, "/diet/logs/today?date="+testutil.Today().String(), nil, http.StatusOK).JSON(t, &out)
	return out.Day.ID, out.Day.PlanID
}

func foodNames(t *testing.T, api *twousers.API, u twousers.User) (foods []string, composites []string) {
	t.Helper()
	var out struct {
		Foods []struct {
			Name string `json:"name"`
		} `json:"foods"`
		Composite []struct {
			Name string `json:"name"`
		} `json:"composite_foods"`
	}
	do(t, api, u, http.MethodGet, "/diet/meals/food/all", nil, http.StatusOK).JSON(t, &out)
	for _, f := range out.Foods {
		foods = append(foods, f.Name)
	}
	for _, c := range out.Composite {
		composites = append(composites, c.Name)
	}
	return foods, composites
}

func contains(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}

type foodRow struct {
	ID        uint   `json:"ID"`
	Name      string `json:"name"`
	CreatedBy uint   `json:"created_by"`
	IsGlobal  bool   `json:"is_global"`
	CanEdit   bool   `json:"can_edit"`
}

func createFood(t *testing.T, api *twousers.API, u twousers.User, body map[string]any, want int) foodRow {
	t.Helper()
	full := map[string]any{"serving_type": "g", "serving_amount": 100, "calories": 100}
	for k, v := range body {
		full[k] = v
	}
	var out struct {
		Food foodRow `json:"food"`
	}
	r := do(t, api, u, http.MethodPost, "/diet/foods", full, want)
	if want == http.StatusCreated {
		r.JSON(t, &out)
	}
	return out.Food
}

func myFoods(t *testing.T, api *twousers.API, u twousers.User) []string {
	t.Helper()
	var out struct {
		Foods []foodRow `json:"foods"`
		Total int64     `json:"total"`
	}
	do(t, api, u, http.MethodGet, "/diet/foods", nil, http.StatusOK).JSON(t, &out)
	names := []string{}
	for _, f := range out.Foods {
		if !f.CanEdit {
			t.Errorf("My foods lists %q, which %s can't edit", f.Name, u.Username)
		}
		names = append(names, f.Name)
	}
	if int(out.Total) != len(names) {
		t.Errorf("total %d, listed %d", out.Total, len(names))
	}
	return names
}

func editFood(name string, extra map[string]any) map[string]any {
	m := map[string]any{"name": name, "serving_type": "g", "serving_amount": 40, "calories": 160}
	for k, v := range extra {
		m[k] = v
	}
	return m
}

// A user's foods are private to them; the admin's are the global catalog everyone sees.
func TestDiet_personalFoods(t *testing.T) {
	h, api := dietAPI(t)

	// created_by is the caller whatever the body says; a user's food is private.
	oj := createFood(t, api, h.Alice, map[string]any{"name": "Local OJ", "created_by": h.Bob.ID, "user_id": h.Bob.ID}, http.StatusCreated)
	if oj.CreatedBy != h.Alice.ID || oj.IsGlobal || !oj.CanEdit {
		t.Fatalf("Alice's food %+v: want hers, private, editable", oj)
	}
	createFood(t, api, h.Alice, map[string]any{"name": "Forged global", "is_global": true}, http.StatusForbidden)

	// Bob neither sees nor uses it, and to him it doesn't exist.
	if foods, _ := foodNames(t, api, h.Bob); contains(foods, "Local OJ") {
		t.Fatalf("Bob's picker %v has Alice's private food", foods)
	}
	do(t, api, h.Bob, http.MethodPost, "/diet/meals/meal/new", map[string]any{"meal": mealBody("Brunch", oj.ID, nil)}, http.StatusBadRequest)
	do(t, api, h.Bob, http.MethodPut, fmt.Sprintf("/diet/foods/%d", oj.ID), editFood("Mine now", nil), http.StatusNotFound)
	do(t, api, h.Bob, http.MethodDelete, fmt.Sprintf("/diet/foods/%d", oj.ID), nil, http.StatusNotFound)

	// Names are unique per user among private foods, and among global foods.
	createFood(t, api, h.Bob, map[string]any{"name": "Local OJ"}, http.StatusCreated)
	createFood(t, api, h.Alice, map[string]any{"name": "Local OJ"}, http.StatusConflict)
	oats := createFood(t, api, h.Admin, map[string]any{"name": "Oats"}, http.StatusCreated)
	if !oats.IsGlobal || !oats.CanEdit {
		t.Fatalf("admin's food %+v: want global, editable", oats)
	}
	createFood(t, api, h.Admin, map[string]any{"name": "Oats"}, http.StatusConflict)
	createFood(t, api, h.Alice, map[string]any{"name": "Oats"}, http.StatusCreated)

	// Everyone reads a global food; only the admin edits or deletes it.
	if foods, _ := foodNames(t, api, h.Bob); !contains(foods, "Oats") {
		t.Fatalf("Bob's picker %v lacks the global food", foods)
	}
	do(t, api, h.Alice, http.MethodPut, fmt.Sprintf("/diet/foods/%d", oats.ID), editFood("Rolled oats", nil), http.StatusForbidden)
	do(t, api, h.Alice, http.MethodDelete, fmt.Sprintf("/diet/foods/%d", oats.ID), nil, http.StatusForbidden)
	do(t, api, h.Admin, http.MethodPut, fmt.Sprintf("/diet/foods/%d", oats.ID), editFood("Rolled oats", nil), http.StatusOK)
	do(t, api, h.Bob, http.MethodPut, "/diet/foods/999999", editFood("x", nil), http.StatusNotFound)

	do(t, api, h.Alice, http.MethodPut, fmt.Sprintf("/diet/foods/%d", oj.ID), editFood("Local OJ (pulp)", nil), http.StatusOK)
	var calories float64
	if err := h.Owner.Raw("SELECT calories FROM foods WHERE id = ?", oj.ID).Scan(&calories).Error; err != nil || calories != 160 {
		t.Fatalf("calories %v (%v), want the edit's 160", calories, err)
	}

	// My foods: a user's own private foods; the admin's global and own ones.
	if got := myFoods(t, api, h.Alice); !reflect.DeepEqual(got, []string{"Local OJ (pulp)", "Oats"}) {
		t.Fatalf("Alice's foods %v", got)
	}
	if got := myFoods(t, api, h.Admin); !reflect.DeepEqual(got, []string{"Rolled oats"}) {
		t.Fatalf("admin's foods %v", got)
	}

	do(t, api, h.Alice, http.MethodPut, fmt.Sprintf("/diet/foods/%d", oj.ID), editFood("Local OJ (pulp)", map[string]any{"is_global": true}), http.StatusForbidden)
	snack := createFood(t, api, h.Admin, map[string]any{"name": "Admin snack"}, http.StatusCreated)
	do(t, api, h.Admin, http.MethodPut, fmt.Sprintf("/diet/foods/%d", snack.ID), editFood("Admin snack", map[string]any{"is_global": false}), http.StatusOK)
	if foods, _ := foodNames(t, api, h.Bob); contains(foods, "Admin snack") {
		t.Fatalf("a food made private is still in Bob's picker: %v", foods)
	}
	do(t, api, h.Admin, http.MethodPut, fmt.Sprintf("/diet/foods/%d", snack.ID), editFood("Admin snack", map[string]any{"is_global": true}), http.StatusOK)
	if foods, _ := foodNames(t, api, h.Bob); !contains(foods, "Admin snack") {
		t.Fatalf("a food made global is missing from Bob's picker: %v", foods)
	}

	// A global food in another user's saved meal stays global.
	do(t, api, h.Bob, http.MethodPost, "/diet/meals/saved-meal/new", map[string]any{
		"name": "Breakfast", "items": []map[string]any{{"food_id": oats.ID, "amount": 1}}}, http.StatusCreated)
	do(t, api, h.Admin, http.MethodPut, fmt.Sprintf("/diet/foods/%d", oats.ID), editFood("Rolled oats", map[string]any{"is_global": false}), http.StatusConflict)

	// Deleting keeps history: the saved meal still shows the food, plans and edits with it.
	do(t, api, h.Admin, http.MethodDelete, fmt.Sprintf("/diet/foods/%d", oats.ID), nil, http.StatusNoContent)
	var saved struct {
		Saved []struct {
			ID    uint `json:"ID"`
			Items []struct {
				Food struct{ Name string } `json:"food"`
			} `json:"items"`
		} `json:"saved_meals"`
	}
	do(t, api, h.Bob, http.MethodGet, "/diet/meals/saved-meal/all", nil, http.StatusOK).JSON(t, &saved)
	if len(saved.Saved) != 1 || saved.Saved[0].Items[0].Food.Name == "" {
		t.Fatalf("history lost the deleted food: %+v", saved.Saved)
	}
	do(t, api, h.Bob, http.MethodPost, "/diet/meals/planned/from-saved", map[string]any{"date": testutil.Today().String(), "saved_meal_id": saved.Saved[0].ID}, http.StatusOK)
	do(t, api, h.Bob, http.MethodPut, fmt.Sprintf("/diet/meals/saved-meal/%d", saved.Saved[0].ID), map[string]any{
		"name": "Breakfast", "items": []map[string]any{{"food_id": oats.ID, "amount": 2}}}, http.StatusOK)
	if foods, _ := foodNames(t, api, h.Bob); contains(foods, "Rolled oats") {
		t.Fatalf("deleted food still in the picker: %v", foods)
	}
	do(t, api, h.Alice, http.MethodDelete, fmt.Sprintf("/diet/foods/%d", oj.ID), nil, http.StatusNoContent)
	if got := myFoods(t, api, h.Alice); !reflect.DeepEqual(got, []string{"Oats"}) {
		t.Fatalf("Alice's foods after deleting one: %v", got)
	}
}

// A body that carries a nested food never creates or edits a catalog food.
func TestDiet_nestedFoodIsIgnored(t *testing.T) {
	h, api := dietAPI(t)
	rice := food(t, api, h.Admin, "Rice", nil)
	nested := map[string]any{"ID": 0, "name": "Smuggled", "calories": 1, "serving_type": "g", "serving_amount": 1}
	item := map[string]any{"food_id": rice, "amount": 1, "food": nested}

	do(t, api, h.Bob, http.MethodPost, "/diet/meals/meal/new", map[string]any{"meal": map[string]any{"name": "Bowl", "items": []any{item}}}, http.StatusCreated)
	do(t, api, h.Bob, http.MethodPost, "/diet/meals/saved-meal/new", map[string]any{"name": "Bowl", "items": []any{item}}, http.StatusCreated)
	do(t, api, h.Bob, http.MethodPost, "/diet/meals/composite-food/new", map[string]any{"name": "Mix", "items": []any{item}}, http.StatusCreated)

	var n int64
	if err := h.Owner.Raw("SELECT count(*) FROM foods WHERE name = 'Smuggled'").Scan(&n).Error; err != nil || n != 0 {
		t.Fatalf("%d foods created through a nested body (%v)", n, err)
	}
	var cal float64
	if err := h.Owner.Raw("SELECT calories FROM foods WHERE id = ?", rice).Scan(&cal).Error; err != nil || cal != 100 {
		t.Fatalf("nested food edited Alice's: calories %v (%v)", cal, err)
	}
}

// A global food can go private again once no one else has it in a plan or saved meal.
func TestDiet_foodUnlocksWhenOthersRemoveIt(t *testing.T) {
	h, api := dietAPI(t)
	oats := food(t, api, h.Admin, "Oats", nil)
	makePrivate := func(want int) {
		t.Helper()
		do(t, api, h.Admin, http.MethodPut, fmt.Sprintf("/diet/foods/%d", oats), editFood("Oats", map[string]any{"is_global": false}), want)
	}

	do(t, api, h.Bob, http.MethodPost, "/diet/meals/saved-meal/new", mealBody("Porridge", oats, nil), http.StatusCreated)
	var savedID, plannedID uint
	h.Owner.Raw("SELECT id FROM saved_meals WHERE user_id = ?", h.Bob.ID).Scan(&savedID)
	today := testutil.Today().String()
	do(t, api, h.Bob, http.MethodPost, "/diet/meals/planned/from-saved", map[string]any{"date": today, "saved_meal_id": savedID}, http.StatusOK)
	h.Owner.Raw("SELECT id FROM planned_meals WHERE user_id = ?", h.Bob.ID).Scan(&plannedID)
	makePrivate(http.StatusConflict)

	do(t, api, h.Bob, http.MethodDelete, "/diet/meals/planned", map[string]any{"date": today, "planned_meal_id": plannedID}, http.StatusOK)
	makePrivate(http.StatusConflict)

	if err := h.Owner.Exec("UPDATE saved_meals SET deleted_at = now() WHERE id = ?", savedID).Error; err != nil {
		t.Fatal(err)
	}
	makePrivate(http.StatusOK)
}

// Users can't see each other's variant groups, so new ones must not share a number.
func TestDiet_variantGroupsDontCollide(t *testing.T) {
	h, api := dietAPI(t)
	groups := map[uint]string{}
	for _, u := range []twousers.User{h.Alice, h.Bob, h.Admin} {
		first := food(t, api, u, u.Username+"'s bread", nil)
		food(t, api, u, u.Username+"'s rye bread", map[string]any{"related_food_id": first})
		var group uint
		h.Owner.Raw("SELECT variant_group_id FROM foods WHERE id = ?", first).Scan(&group)
		if other, taken := groups[group]; taken || group == 0 {
			t.Fatalf("%s's variant group %d is also %q's", u.Username, group, other)
		}
		groups[group] = u.Username
	}
}

func TestDiet_variantLinks(t *testing.T) {
	h, api := dietAPI(t)
	lean := food(t, api, h.Admin, "Ground beef 90/10", nil)
	alices := food(t, api, h.Alice, "Alice's mince", nil)

	// Bob can't start a group on a global food (that edits the admin's row), nor link to a food
	// he can't see, and nothing is created.
	do(t, api, h.Bob, http.MethodPost, "/diet/foods", map[string]any{
		"name": "Ground beef 80/20", "serving_type": "g", "serving_amount": 100, "calories": 250, "related_food_id": lean,
	}, http.StatusForbidden)
	do(t, api, h.Bob, http.MethodPost, "/diet/foods", map[string]any{
		"name": "Ground beef 80/20", "serving_type": "g", "serving_amount": 100, "calories": 250, "related_food_id": alices,
	}, http.StatusBadRequest)
	if foods, _ := foodNames(t, api, h.Bob); contains(foods, "Ground beef 80/20") {
		t.Fatalf("a refused food was created anyway: %v", foods)
	}

	// The admin can, and once the group exists anyone can join it without touching the admin's row.
	food(t, api, h.Admin, "Ground beef 85/15", map[string]any{"related_food_id": lean})
	var before, after struct {
		VariantGroupID *uint
		UpdatedAt      time.Time
	}
	h.Owner.Raw("SELECT variant_group_id, updated_at FROM foods WHERE id = ?", lean).Scan(&before)
	bobs := food(t, api, h.Bob, "Ground beef 80/20", map[string]any{"related_food_id": lean})
	h.Owner.Raw("SELECT variant_group_id, updated_at FROM foods WHERE id = ?", lean).Scan(&after)
	if before.VariantGroupID == nil || after.VariantGroupID == nil || *after.VariantGroupID != *before.VariantGroupID || !after.UpdatedAt.Equal(before.UpdatedAt) {
		t.Fatalf("the admin's food changed when Bob joined its group: %+v -> %+v", before, after)
	}
	var group *uint
	h.Owner.Raw("SELECT variant_group_id FROM foods WHERE id = ?", bobs).Scan(&group)
	if group == nil || *group != *before.VariantGroupID {
		t.Fatalf("Bob's food group %v, want %v", group, before.VariantGroupID)
	}

	// An unknown related food is a 400.
	do(t, api, h.Bob, http.MethodPost, "/diet/foods", map[string]any{
		"name": "Nothing", "serving_type": "g", "serving_amount": 1, "calories": 1, "related_food_id": 999999,
	}, http.StatusBadRequest)
}

func TestDiet_daysAndPlansArePerUser(t *testing.T) {
	h, api := dietAPI(t)
	aliceDay, alicePlan := today(t, api, h.Alice)

	// Bob has nothing of Alice's, and reading today creates his own day and plan (same date: no collision).
	bobDay, bobPlan := today(t, api, h.Bob)
	if bobDay == aliceDay || bobPlan == alicePlan {
		t.Fatalf("Bob got Alice's day %d/%d or plan %d/%d", bobDay, aliceDay, bobPlan, alicePlan)
	}
	missing := do(t, api, h.Bob, http.MethodGet, "/diet/logs/day/999999", nil, http.StatusNotFound)
	other := do(t, api, h.Bob, http.MethodGet, fmt.Sprintf("/diet/logs/day/%d", aliceDay), nil, http.StatusNotFound)
	if string(missing.Body) != string(other.Body) {
		t.Fatalf("Alice's day answers %s, a missing day %s: they must match", other.Body, missing.Body)
	}
	do(t, api, h.Alice, http.MethodGet, fmt.Sprintf("/diet/logs/day/%d", aliceDay), nil, http.StatusOK)

	var week struct {
		Days []idJSON `json:"days"`
	}
	do(t, api, h.Bob, http.MethodGet, "/diet/logs/week", nil, http.StatusOK).JSON(t, &week)
	if len(week.Days) != 1 || week.Days[0].ID != bobDay {
		t.Fatalf("Bob's week %+v, want only his day %d", week.Days, bobDay)
	}

	// Plans: each user's own list; editing Alice's plan as Bob is the missing-ID 404.
	var plans struct {
		Plans []idJSON `json:"plans"`
	}
	do(t, api, h.Bob, http.MethodGet, "/diet/plans/plan/all", nil, http.StatusOK).JSON(t, &plans)
	if len(plans.Plans) != 1 || plans.Plans[0].ID != bobPlan {
		t.Fatalf("Bob's plans %+v, want only %d", plans.Plans, bobPlan)
	}
	macros := map[string]any{"calories": 1800, "protein": 120, "fiber": 25, "carbs": 150, "fat": 60}
	do(t, api, h.Bob, http.MethodPut, fmt.Sprintf("/diet/plans/plan/%d", alicePlan), macros, http.StatusNotFound)
	do(t, api, h.Bob, http.MethodPut, "/diet/plans/plan/999999", macros, http.StatusNotFound)
	do(t, api, h.Alice, http.MethodPut, fmt.Sprintf("/diet/plans/plan/%d", alicePlan), macros, http.StatusOK)
	var goals struct {
		Calories float64 `json:"calories"`
	}
	do(t, api, h.Bob, http.MethodGet, "/diet/logs/goals/today", nil, http.StatusOK).JSON(t, &goals)
	if goals.Calories == 1800 {
		t.Fatal("Alice's new targets showed up as Bob's goals")
	}
}

func TestDiet_mealsAreInvisibleToOthers(t *testing.T) {
	h, api := dietAPI(t)
	rice := food(t, api, h.Admin, "Rice", nil)
	aliceDay, _ := today(t, api, h.Alice)
	today(t, api, h.Bob)

	// Alice logs a meal on her day.
	var logged struct {
		Day struct {
			Logs []struct {
				MealID uint `json:"meal_id"`
			} `json:"loggedMeals"`
		} `json:"day"`
	}
	do(t, api, h.Alice, http.MethodPost, "/diet/meals/meal/logedited", map[string]any{
		"meal": mealBody("Lunch", rice, nil), "day_id": aliceDay,
	}, http.StatusOK).JSON(t, &logged)
	if len(logged.Day.Logs) != 1 {
		t.Fatalf("Alice's logs %+v", logged.Day.Logs)
	}
	aliceMeal := logged.Day.Logs[0].MealID

	// Reads: same 404 as a missing meal; lists are empty.
	missing := do(t, api, h.Bob, http.MethodGet, "/diet/meals/meal/999999", nil, http.StatusNotFound)
	other := do(t, api, h.Bob, http.MethodGet, fmt.Sprintf("/diet/meals/meal/%d", aliceMeal), nil, http.StatusNotFound)
	if string(missing.Body) != string(other.Body) {
		t.Fatalf("Alice's meal answers %s, a missing meal %s", other.Body, missing.Body)
	}
	do(t, api, h.Alice, http.MethodGet, fmt.Sprintf("/diet/meals/meal/%d", aliceMeal), nil, http.StatusOK)
	var meals struct {
		Meals []idJSON `json:"meals"`
	}
	do(t, api, h.Bob, http.MethodGet, "/diet/meals/meal/all", nil, http.StatusOK).JSON(t, &meals)
	if len(meals.Meals) != 0 {
		t.Fatalf("Bob sees meals %+v", meals.Meals)
	}

	// Writes against Alice's day or meal are the missing-ID 404, and change nothing.
	do(t, api, h.Bob, http.MethodPost, "/diet/meals/meal/logedited", map[string]any{
		"meal": mealBody("Intruder", rice, nil), "day_id": aliceDay,
	}, http.StatusNotFound)
	do(t, api, h.Bob, http.MethodPost, "/diet/meals/meal/editlogged", map[string]any{
		"meal": mealBody("Intruder", rice, nil), "oldMealID": aliceMeal, "day_id": aliceDay,
	}, http.StatusNotFound)
	do(t, api, h.Bob, http.MethodPost, "/diet/meals/meal/log-planned", map[string]any{"meal_id": aliceMeal, "day_id": aliceDay}, http.StatusNotFound)
	do(t, api, h.Bob, http.MethodDelete, "/diet/meals/meal/logged", map[string]any{"meal_id": aliceMeal, "day_id": aliceDay}, http.StatusNotFound)
	// Bob's own day with Alice's meal ID: nothing to unlog or edit there.
	bobDay, _ := today(t, api, h.Bob)
	do(t, api, h.Bob, http.MethodPost, "/diet/meals/meal/editlogged", map[string]any{
		"meal": mealBody("Intruder", rice, nil), "oldMealID": aliceMeal, "day_id": bobDay,
	}, http.StatusNotFound)

	var n int64
	h.Owner.Raw("SELECT count(*) FROM meals WHERE name = 'Intruder'").Scan(&n)
	if n != 0 {
		t.Fatalf("%d meals created by refused requests", n)
	}
	var items int64
	h.Owner.Raw("SELECT count(*) FROM meal_items WHERE meal_id = ?", aliceMeal).Scan(&items)
	if items != 1 {
		t.Fatalf("Alice's meal has %d items, want 1", items)
	}

	// Bob can't use her private rows as ingredients (a quick-entry food or a recipe): a 400.
	do(t, api, h.Alice, http.MethodPost, "/diet/meals/quick-log", map[string]any{"date": testutil.Today().String(), "name": "Secret snack", "calories": 400}, http.StatusOK)
	var quickFood uint
	h.Owner.Raw("SELECT id FROM foods WHERE quick_entry").Scan(&quickFood)
	do(t, api, h.Bob, http.MethodPost, "/diet/meals/meal/new", map[string]any{"meal": mealBody("X", quickFood, nil)}, http.StatusBadRequest)
	var recipe struct {
		CF idJSON `json:"composite_food"`
	}
	do(t, api, h.Alice, http.MethodPost, "/diet/meals/composite-food/new", map[string]any{
		"name": "Pico", "items": []map[string]any{{"food_id": rice, "amount": 1}},
	}, http.StatusCreated).JSON(t, &recipe)
	bobFood := food(t, api, h.Bob, "Bread", nil)
	do(t, api, h.Bob, http.MethodPost, "/diet/meals/meal/new", map[string]any{"meal": mealBody("X", bobFood, map[string]any{
		"items": []map[string]any{{"food_id": bobFood, "amount": 1, "composite_food_id": recipe.CF.ID}},
	})}, http.StatusBadRequest)
}

func TestDiet_quickEntryFoodStaysInItsQuickLog(t *testing.T) {
	h, api := dietAPI(t)
	do(t, api, h.Alice, http.MethodPost, "/diet/meals/quick-log", map[string]any{"date": testutil.Today().String(), "name": "Snack", "calories": 400}, http.StatusOK)
	var quick struct{ FoodID, MealID, DayID uint }
	h.Owner.Raw(`SELECT i.food_id, i.meal_id, l.day_id FROM meal_items i
		JOIN foods f ON f.id = i.food_id JOIN day_logs l ON l.meal_id = i.meal_id WHERE f.quick_entry`).Scan(&quick)
	if quick.FoodID == 0 {
		t.Fatal("the quick log has no item")
	}

	meal := mealBody("Reuse", quick.FoodID, nil)
	for path, body := range map[string]map[string]any{
		"meal/new":           {"meal": meal},
		"meal/logedited":     {"meal": meal, "day_id": quick.DayID},
		"meal/editlogged":    {"meal": meal, "oldMealID": quick.MealID, "day_id": quick.DayID},
		"saved-meal/new":     meal,
		"composite-food/new": meal,
	} {
		t.Run(path, func(t *testing.T) {
			do(t, api, h.Alice, http.MethodPost, "/diet/meals/"+path, body, http.StatusBadRequest)
		})
	}

	var uses int64
	h.Owner.Raw(`SELECT (SELECT count(*) FROM meal_items WHERE food_id = @id) + (SELECT count(*) FROM saved_meal_items WHERE food_id = @id)
		+ (SELECT count(*) FROM composite_food_items WHERE food_id = @id)`, map[string]any{"id": quick.FoodID}).Scan(&uses)
	if uses != 1 {
		t.Errorf("the quick-entry food is used %d times, want only by its quick log", uses)
	}
}

func TestDiet_forgedOwnerIsIgnored(t *testing.T) {
	h, api := dietAPI(t)
	rice := food(t, api, h.Bob, "Rice", nil)
	var out struct {
		MealID uint `json:"meal_id"`
	}
	do(t, api, h.Bob, http.MethodPost, "/diet/meals/meal/new", map[string]any{"meal": mealBody("Mine", rice, map[string]any{
		"user_id": h.Alice.ID, "UserID": h.Alice.ID, "ID": 1, "deleted_at": "2020-01-01T00:00:00Z",
	}), "user_id": h.Alice.ID}, http.StatusCreated).JSON(t, &out)
	var owner uint
	if err := h.Owner.Raw("SELECT user_id FROM meals WHERE id = ?", out.MealID).Scan(&owner).Error; err != nil || owner != h.Bob.ID {
		t.Fatalf("meal owner %d (%v), want Bob %d", owner, err, h.Bob.ID)
	}
	h.Owner.Raw("SELECT user_id FROM meal_items WHERE meal_id = ?", out.MealID).Scan(&owner)
	if owner != h.Bob.ID {
		t.Fatalf("meal item owner %d, want Bob", owner)
	}
}

func TestDiet_savedMealsAndPlannedMeals(t *testing.T) {
	h, api := dietAPI(t)
	rice := food(t, api, h.Admin, "Rice", nil)
	today(t, api, h.Alice)
	today(t, api, h.Bob)

	var created struct {
		ID uint `json:"saved_meal_id"`
	}
	do(t, api, h.Alice, http.MethodPost, "/diet/meals/saved-meal/new", map[string]any{
		"name": "Bowl", "items": []map[string]any{{"food_id": rice, "amount": 2}},
	}, http.StatusCreated).JSON(t, &created)
	saved := created.ID
	path := fmt.Sprintf("/diet/meals/saved-meal/%d", saved)

	do(t, api, h.Alice, http.MethodGet, path, nil, http.StatusOK)
	missing := do(t, api, h.Bob, http.MethodGet, "/diet/meals/saved-meal/999999", nil, http.StatusNotFound)
	for _, req := range []struct {
		method string
		path   string
		body   any
	}{
		{http.MethodGet, path, nil},
		{http.MethodPut, path, map[string]any{"name": "Hijacked", "items": []map[string]any{{"food_id": rice, "amount": 9}}}},
		{http.MethodDelete, path + "?force=true", nil},
		{http.MethodDelete, path, nil},
	} {
		res := do(t, api, h.Bob, req.method, req.path, req.body, http.StatusNotFound)
		if string(res.Body) != string(missing.Body) {
			t.Errorf("%s %s: %s, want the missing-ID answer %s", req.method, req.path, res.Body, missing.Body)
		}
	}
	var list struct {
		Saved []idJSON `json:"saved_meals"`
	}
	do(t, api, h.Bob, http.MethodGet, "/diet/meals/saved-meal/all", nil, http.StatusOK).JSON(t, &list)
	if len(list.Saved) != 0 {
		t.Fatalf("Bob sees saved meals %+v", list.Saved)
	}
	var name string
	h.Owner.Raw("SELECT name FROM saved_meals WHERE id = ?", saved).Scan(&name)
	if name != "Bowl" {
		t.Fatalf("Alice's saved meal is now %q", name)
	}

	// Planning from someone else's saved meal is the same 404; Alice plans, copies and reorders her own.
	do(t, api, h.Bob, http.MethodPost, "/diet/meals/planned/from-saved", map[string]any{"date": testutil.Today().String(), "saved_meal_id": saved}, http.StatusNotFound)
	for i := 0; i < 2; i++ {
		do(t, api, h.Alice, http.MethodPost, "/diet/meals/planned/from-saved", map[string]any{"date": testutil.Today().String(), "saved_meal_id": saved}, http.StatusOK)
	}
	var day struct {
		Day struct {
			ID      uint     `json:"ID"`
			Planned []idJSON `json:"plannedMeals"`
		} `json:"day"`
	}
	do(t, api, h.Alice, http.MethodGet, "/diet/logs/today?date="+testutil.Today().String(), nil, http.StatusOK).JSON(t, &day)
	if len(day.Day.Planned) != 2 {
		t.Fatalf("Alice planned %d meals, want 2", len(day.Day.Planned))
	}
	ids := []uint{day.Day.Planned[1].ID, day.Day.Planned[0].ID}

	do(t, api, h.Bob, http.MethodPost, "/diet/meals/planned/reorder", map[string]any{"date": testutil.Today().String(), "planned_meal_ids": ids}, http.StatusBadRequest)
	do(t, api, h.Bob, http.MethodDelete, "/diet/meals/planned", map[string]any{"date": testutil.Today().String(), "planned_meal_id": ids[0]}, http.StatusNotFound)
	copied := do(t, api, h.Bob, http.MethodPost, "/diet/meals/planned/copy-day", map[string]any{"from_date": testutil.Day(0).String(), "to_dates": []string{testutil.Day(1).String()}}, http.StatusOK)
	var copy struct {
		N int `json:"copied_meals"`
	}
	copied.JSON(t, &copy)
	if copy.N != 0 {
		t.Fatalf("Bob copied %d of Alice's planned meals", copy.N)
	}
	do(t, api, h.Alice, http.MethodPost, "/diet/meals/planned/reorder", map[string]any{"date": testutil.Today().String(), "planned_meal_ids": ids}, http.StatusOK)

	// Changing one day's planned meal: Bob gets the missing-ID 404; Alice's own works until it is logged.
	plannedPath := fmt.Sprintf("/diet/meals/planned/%d", ids[1])
	edit := map[string]any{"items": []map[string]any{{"food_id": rice, "amount": 5}}}
	missingPlanned := do(t, api, h.Bob, http.MethodPut, "/diet/meals/planned/999999", edit, http.StatusNotFound)
	if res := do(t, api, h.Bob, http.MethodPut, plannedPath, edit, http.StatusNotFound); string(res.Body) != string(missingPlanned.Body) {
		t.Errorf("PUT %s: %s, want the missing-ID answer %s", plannedPath, res.Body, missingPlanned.Body)
	}
	var edited struct {
		Day struct {
			Planned []struct {
				ID     uint `json:"ID"`
				MealID uint `json:"meal_id"`
			} `json:"plannedMeals"`
		} `json:"day"`
	}
	do(t, api, h.Alice, http.MethodPut, plannedPath, edit, http.StatusOK).JSON(t, &edited)
	var amount float32
	for _, p := range edited.Day.Planned {
		if p.ID == ids[1] {
			h.Owner.Raw("SELECT amount FROM meal_items WHERE meal_id = ? AND deleted_at IS NULL", p.MealID).Scan(&amount)
		}
	}
	if amount != 5 {
		t.Fatalf("planned meal amount %v, want 5", amount)
	}
	var savedAmount float32
	h.Owner.Raw("SELECT amount FROM saved_meal_items WHERE saved_meal_id = ?", saved).Scan(&savedAmount)
	if savedAmount != 2 {
		t.Fatalf("saved meal amount %v, want 2 (planned edits are for the day only)", savedAmount)
	}
	var mealID uint
	for _, p := range edited.Day.Planned {
		if p.ID == ids[1] {
			mealID = p.MealID
		}
	}
	do(t, api, h.Alice, http.MethodPost, "/diet/meals/meal/log-planned", map[string]any{"meal_id": mealID, "day_id": day.Day.ID}, http.StatusOK)
	do(t, api, h.Alice, http.MethodPut, plannedPath, edit, http.StatusConflict)

	do(t, api, h.Alice, http.MethodDelete, "/diet/meals/planned", map[string]any{"date": testutil.Today().String(), "planned_meal_id": ids[0]}, http.StatusOK)

	// Alice can still replace and delete her own.
	do(t, api, h.Alice, http.MethodPut, path, map[string]any{"name": "Bowl 2", "items": []map[string]any{{"food_id": rice, "amount": 1}}}, http.StatusOK)
	do(t, api, h.Alice, http.MethodDelete, path+"?force=true", nil, http.StatusNoContent)
}

func TestDiet_recipesArePerUser(t *testing.T) {
	h, api := dietAPI(t)
	rice := food(t, api, h.Admin, "Rice", nil)
	body := map[string]any{"name": "Pico", "items": []map[string]any{{"food_id": rice, "amount": 1}}}

	do(t, api, h.Alice, http.MethodPost, "/diet/meals/composite-food/new", body, http.StatusCreated)
	if _, c := foodNames(t, api, h.Alice); !contains(c, "Pico") {
		t.Fatalf("Alice's recipes %v", c)
	}
	if _, c := foodNames(t, api, h.Bob); len(c) != 0 {
		t.Fatalf("Bob sees recipes %v", c)
	}
	// The same name is free for Bob, but not twice for Alice.
	do(t, api, h.Bob, http.MethodPost, "/diet/meals/composite-food/new", body, http.StatusCreated)
	do(t, api, h.Alice, http.MethodPost, "/diet/meals/composite-food/new", body, http.StatusConflict)
	// An unknown ingredient is a 400.
	do(t, api, h.Bob, http.MethodPost, "/diet/meals/composite-food/new",
		map[string]any{"name": "Ghost", "items": []map[string]any{{"food_id": 999999, "amount": 1}}}, http.StatusBadRequest)
}

// The same client_id from two users is two rows, each user's replay stays idempotent, and nobody
// waits on the other's advisory lock.
func TestDiet_clientIDsArePerUser(t *testing.T) {
	h, api := dietAPI(t)
	cid := "6f1c2c1e-0000-4000-8000-0000000000aa"
	quick := func(u twousers.User) {
		do(t, api, u, http.MethodPost, "/diet/meals/quick-log", map[string]any{"date": testutil.Today().String(), "name": "Bar", "calories": 200, "client_id": cid}, http.StatusOK)
	}
	quick(h.Alice)
	quick(h.Bob)
	quick(h.Alice) // replay
	quick(h.Bob)   // replay
	for _, u := range []twousers.User{h.Alice, h.Bob} {
		var n int64
		h.Owner.Raw("SELECT count(*) FROM meals WHERE client_id = ? AND user_id = ?", cid, u.ID).Scan(&n)
		if n != 1 {
			t.Errorf("%s has %d meals for the client_id, want 1", u.Username, n)
		}
	}

	// Planned meals too.
	rice := food(t, api, h.Admin, "Rice", nil)
	var created struct {
		ID uint `json:"saved_meal_id"`
	}
	do(t, api, h.Alice, http.MethodPost, "/diet/meals/saved-meal/new", map[string]any{"name": "Bowl", "items": []map[string]any{{"food_id": rice, "amount": 1}}}, http.StatusCreated).JSON(t, &created)
	bobRice := food(t, api, h.Bob, "Bread", nil)
	var bobs struct {
		ID uint `json:"saved_meal_id"`
	}
	do(t, api, h.Bob, http.MethodPost, "/diet/meals/saved-meal/new", map[string]any{"name": "Toast", "items": []map[string]any{{"food_id": bobRice, "amount": 1}}}, http.StatusCreated).JSON(t, &bobs)
	pcid := "6f1c2c1e-0000-4000-8000-0000000000bb"
	for i := 0; i < 2; i++ {
		do(t, api, h.Alice, http.MethodPost, "/diet/meals/planned/from-saved", map[string]any{"date": testutil.Today().String(), "saved_meal_id": created.ID, "client_id": pcid}, http.StatusOK)
		do(t, api, h.Bob, http.MethodPost, "/diet/meals/planned/from-saved", map[string]any{"date": testutil.Today().String(), "saved_meal_id": bobs.ID, "client_id": pcid}, http.StatusOK)
	}
	for _, u := range []twousers.User{h.Alice, h.Bob} {
		var n int64
		h.Owner.Raw("SELECT count(*) FROM planned_meals WHERE client_id = ? AND user_id = ?", pcid, u.ID).Scan(&n)
		if n != 1 {
			t.Errorf("%s has %d planned meals for the client_id, want 1", u.Username, n)
		}
	}
}

func TestDiet_lockIsPerUser(t *testing.T) {
	h, _ := dietAPI(t)
	cid := "6f1c2c1e-0000-4000-8000-0000000000cc"

	// Alice's request is mid-flight holding the lock for the client_id.
	aliceCtx, endAlice := h.Ctx(h.Alice)
	if err := database.XactLock(aliceCtx, database.From(aliceCtx), "meals.client_id", cid); err != nil {
		t.Fatal(err)
	}
	defer endAlice(false)

	done := make(chan error, 1)
	go func() {
		done <- h.Run(h.Bob, func(ctx context.Context) error {
			_, err := diet.QuickLogMeal(ctx, diet.QuickLogParams{
				DisplayName: "Bar", FoodRowName: "Bar [ql-1]", Calories: 100, ClientID: cid,
			})
			return err
		})
	}()
	select {
	case err := <-done:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("Bob's quick log waits on Alice's advisory lock for the same client_id")
	}
}

// Row-level security alone, with no scoping in the query: as Bob, unscoped SQL sees and changes
// nothing of Alice's, and the schema refuses rows that point across users.
func TestDiet_rlsBackstop(t *testing.T) {
	h, api := dietAPI(t)
	rice := food(t, api, h.Alice, "Rice", nil)
	day, plan := today(t, api, h.Alice)
	meal := newMeal(t, api, h.Alice, "Lunch", rice)
	do(t, api, h.Alice, http.MethodPost, "/diet/meals/meal/logedited", map[string]any{"meal": mealBody("Dinner", rice, nil), "day_id": day}, http.StatusOK)
	do(t, api, h.Alice, http.MethodPost, "/diet/meals/saved-meal/new", map[string]any{"name": "Bowl", "items": []map[string]any{{"food_id": rice, "amount": 1}}}, http.StatusCreated)
	do(t, api, h.Alice, http.MethodPost, "/diet/meals/composite-food/new", map[string]any{"name": "Pico", "items": []map[string]any{{"food_id": rice, "amount": 1}}}, http.StatusCreated)
	var saved uint
	h.Owner.Raw("SELECT id FROM saved_meals").Scan(&saved)
	do(t, api, h.Alice, http.MethodPost, "/diet/meals/planned/from-saved", map[string]any{"date": testutil.Today().String(), "saved_meal_id": saved}, http.StatusOK)
	do(t, api, h.Alice, http.MethodPost, "/diet/meals/quick-log", map[string]any{"date": testutil.Today().String(), "name": "Snack", "calories": 300}, http.StatusOK)

	owned := []string{"plans", "days", "meals", "planned_meals", "saved_meals", "composite_foods",
		"day_logs", "meal_items", "saved_meal_items", "composite_food_items"}
	for _, tb := range owned {
		var total int64
		h.Owner.Raw("SELECT count(*) FROM " + tb).Scan(&total)
		if total == 0 {
			t.Fatalf("%s: arrange step left no rows for Alice", tb)
		}
		err := h.Run(h.Bob, func(ctx context.Context) error {
			db := database.From(ctx)
			var seen int64
			if err := db.Raw("SELECT count(*) FROM " + tb).Scan(&seen).Error; err != nil {
				return err
			}
			if seen != 0 {
				t.Errorf("%s: Bob sees %d of Alice's %d rows", tb, seen, total)
			}
			if res := db.Exec("UPDATE " + tb + " SET updated_at = now()"); res.Error != nil || res.RowsAffected != 0 {
				t.Errorf("%s: Bob's update touched %d rows (%v)", tb, res.RowsAffected, res.Error)
			}
			if res := db.Exec("DELETE FROM " + tb); res.Error != nil || res.RowsAffected != 0 {
				t.Errorf("%s: Bob's delete touched %d rows (%v)", tb, res.RowsAffected, res.Error)
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}

	// A row for Alice written as Bob is refused outright.
	err := h.Run(h.Bob, func(ctx context.Context) error {
		return database.From(ctx).Exec("INSERT INTO plans (name, user_id) VALUES ('x', ?)", h.Alice.ID).Error
	})
	if err == nil {
		t.Error("Bob inserted a plan for Alice")
	}

	// Foods: Alice's (and her quick-entry ones) are hers alone, not even the admin's to read.
	// A global food is read by all and changed only by the admin; only the admin flips is_global.
	global := food(t, api, h.Admin, "Oats", nil)
	err = h.Run(h.Bob, func(ctx context.Context) error {
		db := database.From(ctx)
		var seen int64
		db.Raw("SELECT count(*) FROM foods WHERE created_by = ?", h.Alice.ID).Scan(&seen)
		if seen != 0 {
			t.Errorf("Bob sees %d of Alice's foods", seen)
		}
		db.Raw("SELECT count(*) FROM foods WHERE id = ?", global).Scan(&seen)
		if seen != 1 {
			t.Errorf("Bob can't read the global food (%d)", seen)
		}
		for _, id := range []uint{rice, global} {
			if res := db.Exec("UPDATE foods SET calories = 1 WHERE id = ?", id); res.Error == nil && res.RowsAffected != 0 {
				t.Errorf("Bob edited food %d (%d rows)", id, res.RowsAffected)
			}
			if res := db.Exec("UPDATE foods SET deleted_at = now() WHERE id = ?", id); res.Error == nil && res.RowsAffected != 0 {
				t.Errorf("Bob soft-deleted food %d (%d rows)", id, res.RowsAffected)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	for name, stmt := range map[string]string{
		"a food as Alice": fmt.Sprintf("INSERT INTO foods (name, serving_type, serving_amount, calories, created_by) VALUES ('Forged', 'g', 1, 1, %d)", h.Alice.ID),
		"a global food":   fmt.Sprintf("INSERT INTO foods (name, serving_type, serving_amount, calories, created_by, is_global) VALUES ('Forged', 'g', 1, 1, %d, true)", h.Bob.ID),
	} {
		if err := h.Run(h.Bob, func(ctx context.Context) error { return database.From(ctx).Exec(stmt).Error }); err == nil {
			t.Errorf("Bob added %s", name)
		}
	}
	bobs := food(t, api, h.Bob, "Bread", nil)
	err = h.Run(h.Bob, func(ctx context.Context) error {
		return database.From(ctx).Exec("UPDATE foods SET is_global = true WHERE id = ?", bobs).Error
	})
	if err == nil {
		t.Error("Bob made his own food global")
	}
	_ = h.Run(h.Admin, func(ctx context.Context) error {
		var seen int64
		database.From(ctx).Raw("SELECT count(*) FROM foods WHERE created_by = ?", h.Alice.ID).Scan(&seen)
		if seen != 0 {
			t.Errorf("the admin sees %d of Alice's private foods", seen)
		}
		return nil
	})
	// The trigger is the backstop for "a global food someone else uses stays global".
	do(t, api, h.Bob, http.MethodPost, "/diet/meals/saved-meal/new", mealBody("Porridge", global, nil), http.StatusCreated)
	err = h.Run(h.Admin, func(ctx context.Context) error {
		return database.From(ctx).Exec("UPDATE foods SET is_global = false WHERE id = ?", global).Error
	})
	if err == nil {
		t.Error("the admin made a food another user has saved private")
	}

	// FK checks bypass RLS, so the composite FKs are what stop a row pointing at someone else's
	// parent. As the schema owner (no RLS) each of these must still be refused.
	for name, stmt := range map[string]string{
		"meal item on Alice's meal":   fmt.Sprintf("INSERT INTO meal_items (meal_id, food_id, amount, user_id) VALUES (%d, %d, 1, %d)", meal, rice, h.Bob.ID),
		"day log on Alice's day":      fmt.Sprintf("INSERT INTO day_logs (day_id, meal_id, user_id) VALUES (%d, %d, %d)", day, meal, h.Bob.ID),
		"day on Alice's plan":         fmt.Sprintf("INSERT INTO days (date, plan_id, user_id) VALUES ('2030-01-01', %d, %d)", plan, h.Bob.ID),
		"planned meal from her saved": fmt.Sprintf("INSERT INTO planned_meals (day_id, meal_id, saved_meal_id, user_id) VALUES (%d, %d, %d, %d)", day, meal, saved, h.Bob.ID),
		"saved meal item on hers":     fmt.Sprintf("INSERT INTO saved_meal_items (saved_meal_id, food_id, amount, user_id) VALUES (%d, %d, 1, %d)", saved, rice, h.Bob.ID),
	} {
		if err := h.Owner.Exec(stmt).Error; err == nil {
			t.Errorf("%s: the schema accepted it", name)
		}
	}
}

// GET /diet/logs/month-planned-summary counts only the caller's unlogged planned meals.
func TestDiet_monthPlannedSummaryIsPerUser(t *testing.T) {
	h, api := dietAPI(t)
	rice := food(t, api, h.Admin, "Rice", nil)
	today(t, api, h.Alice)
	today(t, api, h.Bob)
	var created struct {
		ID uint `json:"saved_meal_id"`
	}
	do(t, api, h.Alice, http.MethodPost, "/diet/meals/saved-meal/new", map[string]any{
		"name": "Bowl", "items": []map[string]any{{"food_id": rice, "amount": 2}},
	}, http.StatusCreated).JSON(t, &created)
	do(t, api, h.Alice, http.MethodPost, "/diet/meals/planned/from-saved", map[string]any{"date": testutil.Today().String(), "saved_meal_id": created.ID}, http.StatusOK)

	sum := func(u twousers.User) (total int) {
		var out struct {
			Counts []int `json:"planned_counts"`
		}
		do(t, api, u, http.MethodGet, "/diet/logs/month-planned-summary?month="+testutil.Today().String()[:7], nil, http.StatusOK).JSON(t, &out)
		for _, n := range out.Counts {
			total += n
		}
		return total
	}
	if got := sum(h.Alice); got != 1 {
		t.Fatalf("Alice's planned count = %d, want 1", got)
	}
	if got := sum(h.Bob); got != 0 {
		t.Fatalf("Bob's planned count = %d, want 0 (Alice's plan leaked)", got)
	}
}

// The food picker ranks catalog foods and the caller's composite foods together for q: every row
// has a score, limit applies to the merged list, another user's composites never appear. With no
// q and no limit it is still the full list (non-picker callers rely on that).
func TestFoodPicker_rankedSearch(t *testing.T) {
	h, api := dietAPI(t)
	chicken := food(t, api, h.Admin, "Chicken Breast", nil)
	food(t, api, h.Admin, "Chickpeas", nil)
	food(t, api, h.Admin, "Rice", nil)
	do(t, api, h.Alice, http.MethodPost, "/diet/meals/composite-food/new",
		map[string]any{"name": "Chicken Curry", "items": []map[string]any{{"food_id": chicken, "amount": 1}}}, http.StatusCreated)
	do(t, api, h.Bob, http.MethodPost, "/diet/meals/composite-food/new",
		map[string]any{"name": "Chicken Soup", "items": []map[string]any{{"food_id": chicken, "amount": 1}}}, http.StatusCreated)

	type row struct {
		Name  string   `json:"name"`
		Score *float64 `json:"score"`
	}
	get := func(path string) (foods, composites []row) {
		var out struct {
			Foods     []row `json:"foods"`
			Composite []row `json:"composite_foods"`
		}
		do(t, api, h.Alice, http.MethodGet, path, nil, http.StatusOK).JSON(t, &out)
		return out.Foods, out.Composite
	}

	foods, composites := get("/diet/meals/food/all?q=chiken")
	if len(foods) != 1 || foods[0].Name != "Chicken Breast" || len(composites) != 1 || composites[0].Name != "Chicken Curry" {
		t.Fatalf("chiken: foods %+v composites %+v", foods, composites)
	}
	for _, r := range append(foods, composites...) {
		if r.Score == nil || *r.Score <= 0 {
			t.Fatalf("row without a score: %+v", r)
		}
	}
	foods, composites = get("/diet/meals/food/all?q=chicken&limit=1")
	if len(foods)+len(composites) != 1 {
		t.Fatalf("limit 1 over the merged list: foods %+v composites %+v", foods, composites)
	}
	foods, composites = get("/diet/meals/food/all")
	if len(foods) != 3 || len(composites) != 1 || foods[0].Score != nil {
		t.Fatalf("full list: foods %+v composites %+v", foods, composites)
	}
	foods, _ = get("/diet/meals/food/all?limit=2&offset=2")
	if len(foods) != 1 {
		t.Fatalf("browse page: %+v", foods)
	}
}

func TestFoodPicker_nutrients(t *testing.T) {
	h, api := dietAPI(t)
	macros := func(cal, protein, fiber, carbs, fat float64) map[string]any {
		return map[string]any{"calories": cal, "protein": protein, "fiber": fiber, "carbs": carbs, "fat": fat}
	}
	chicken := food(t, api, h.Admin, "Chicken", macros(165, 31, 0, 0, 3.6))
	food(t, api, h.Admin, "Egg", macros(72, 6.3, 0, 0.4, 4.8))
	rice := food(t, api, h.Admin, "Rice", macros(130, 2.7, 0.4, 28, 0.3))
	food(t, api, h.Admin, "Broccoli", macros(34, 2.8, 2.6, 7, 0.4))
	food(t, api, h.Admin, "Water", macros(0, 0, 0, 0, 0))
	recipe := func(u twousers.User, name string, items ...map[string]any) {
		do(t, api, u, http.MethodPost, "/diet/meals/composite-food/new", map[string]any{"name": name, "items": items}, http.StatusCreated)
	}
	recipe(h.Alice, "Chicken and rice", map[string]any{"food_id": chicken, "amount": 1}, map[string]any{"food_id": rice, "amount": 2})
	recipe(h.Alice, "Rice bowl", map[string]any{"food_id": rice, "amount": 3})
	recipe(h.Bob, "Bob's chicken", map[string]any{"food_id": chicken, "amount": 2})

	for _, tc := range []struct{ query, foods, recipes string }{
		{"nutrients=high-protein", "Chicken", ""},
		{"nutrients=high-fiber", "Broccoli", ""},
		{"nutrients=high-carbs", "Rice,Broccoli", "Rice bowl,Chicken and rice"},
		{"nutrients=low-carbs", "Chicken,Water,Egg", ""},
		{"nutrients=low-fat,low-carbs", "Water,Chicken", ""},
		{"nutrients=high-protein&q=chicken", "Chicken", ""},
		{"nutrients=high-fiber&q=chicken", "", ""},
	} {
		var out struct {
			Foods   []struct{ Name string } `json:"foods"`
			Recipes []struct{ Name string } `json:"composite_foods"`
		}
		do(t, api, h.Alice, http.MethodGet, "/diet/meals/food/all?"+tc.query, nil, http.StatusOK).JSON(t, &out)
		names := func(rows []struct{ Name string }) string {
			list := make([]string, len(rows))
			for i, r := range rows {
				list[i] = r.Name
			}
			return strings.Join(list, ",")
		}
		if foods, recipes := names(out.Foods), names(out.Recipes); foods != tc.foods || recipes != tc.recipes {
			t.Errorf("%s: foods %q recipes %q, want %q and %q", tc.query, foods, recipes, tc.foods, tc.recipes)
		}
	}
	do(t, api, h.Alice, http.MethodGet, "/diet/meals/food/all?nutrients=tasty", nil, http.StatusBadRequest)
}

// Tags are each user's own: they filter the picker, a plain search finds them, and nobody else sees them.
func TestFoodTags(t *testing.T) {
	h, api := dietAPI(t)
	oats := food(t, api, h.Admin, "Oats", nil)
	flakes := food(t, api, h.Admin, "Corn Flakes", nil)
	food(t, api, h.Admin, "Rice", nil)
	setTags := func(u twousers.User, id uint, want int, tags ...string) {
		t.Helper()
		do(t, api, u, http.MethodPut, fmt.Sprintf("/diet/foods/%d/tags", id), map[string]any{"tags": tags}, want)
	}
	find := func(u twousers.User, query string) string {
		t.Helper()
		var out struct {
			Foods []struct {
				Name string
				Tags []string
			}
		}
		do(t, api, u, http.MethodGet, "/diet/meals/food/all?"+query, nil, http.StatusOK).JSON(t, &out)
		rows := make([]string, len(out.Foods))
		for i, f := range out.Foods {
			rows[i] = f.Name + "[" + strings.Join(f.Tags, " ") + "]"
		}
		return strings.Join(rows, ",")
	}
	setTags(h.Alice, oats, http.StatusOK, "Cereal", " meal  prep ", "cereal")
	setTags(h.Alice, flakes, http.StatusOK, "cereal")
	setTags(h.Bob, oats, http.StatusOK, "bland")
	mine := food(t, api, h.Alice, "Alice's granola", nil)
	setTags(h.Bob, mine, http.StatusNotFound, "cereal")
	setTags(h.Alice, mine, http.StatusOK, "homemade")
	var editable struct{ Foods []struct{ Tags []string } }
	do(t, api, h.Alice, http.MethodGet, "/diet/foods", nil, http.StatusOK).JSON(t, &editable)
	if len(editable.Foods) != 1 || !reflect.DeepEqual(editable.Foods[0].Tags, []string{"homemade"}) {
		t.Errorf("Alice's My foods: %+v, want her granola with its tag", editable.Foods)
	}
	do(t, api, h.Alice, http.MethodDelete, fmt.Sprintf("/diet/foods/%d", mine), nil, http.StatusNoContent)
	var used struct{ Tags []string }
	do(t, api, h.Alice, http.MethodGet, "/diet/foods/tags", nil, http.StatusOK).JSON(t, &used)
	if got := strings.Join(used.Tags, ","); got != "cereal,meal prep" {
		t.Errorf("Alice's tags after deleting her granola: %q", got)
	}

	for query, want := range map[string]string{
		"tags=cereal":             "Corn Flakes[cereal],Oats[cereal meal prep]",
		"tags=cereal,meal%20prep": "Oats[cereal meal prep]",
		"tags=cereal&q=oat":       "Oats[cereal meal prep]",
		"q=cereal%20flakes":       "Corn Flakes[cereal]",
		"tags=bland":              "",
		"q=bland":                 "",
	} {
		if got := find(h.Alice, query); got != want {
			t.Errorf("Alice %s: %q, want %q", query, got, want)
		}
	}
	if got := find(h.Bob, "q=oats"); got != "Oats[bland]" {
		t.Errorf("Bob: %q", got)
	}

	setTags(h.Alice, oats, http.StatusOK, "breakfast")
	var list struct{ Tags []string }
	do(t, api, h.Alice, http.MethodGet, "/diet/foods/tags", nil, http.StatusOK).JSON(t, &list)
	if got := strings.Join(list.Tags, ","); got != "breakfast,cereal" {
		t.Errorf("Alice's tags after replacing: %q", got)
	}
	setTags(h.Alice, oats, http.StatusOK)
	if got := find(h.Alice, "q=oats"); got != "Oats[]" {
		t.Errorf("after clearing: %q", got)
	}
	setTags(h.Alice, oats, http.StatusBadRequest, "a,b")
	setTags(h.Alice, oats, http.StatusBadRequest, strings.Repeat("x", 31))
	setTags(h.Alice, 999999, http.StatusNotFound, "cereal")
}

func daysPath(ago ...int) string {
	q := url.Values{}
	for _, n := range ago {
		q.Add("date", testutil.Day(n).String())
	}
	return "/diet/logs/days?" + q.Encode()
}

// GET /diet/logs/days returns, per date and in order, what GET /diet/logs/today returns for it,
// creating missing days the same way, and only the caller's days.
func TestDiet_daysMatchToday(t *testing.T) {
	h, api := dietAPI(t)
	lean := food(t, api, h.Alice, "Ground beef 90/10", nil)
	food(t, api, h.Alice, "Ground beef 85/15", map[string]any{"related_food_id": lean})
	var saved struct {
		ID uint `json:"saved_meal_id"`
	}
	do(t, api, h.Alice, http.MethodPost, "/diet/meals/saved-meal/new", map[string]any{
		"name": "Beef bowl", "items": []map[string]any{{"food_id": lean, "amount": 2}},
	}, http.StatusCreated).JSON(t, &saved)
	for _, offset := range []int{0, 0, -1} {
		do(t, api, h.Alice, http.MethodPost, "/diet/meals/planned/from-saved", map[string]any{"saved_meal_id": saved.ID, "date": testutil.Day(offset).String()}, http.StatusOK)
	}
	var day struct {
		Day struct {
			ID      uint `json:"ID"`
			Planned []struct {
				MealID uint `json:"meal_id"`
			} `json:"plannedMeals"`
		} `json:"day"`
	}
	do(t, api, h.Alice, http.MethodGet, "/diet/logs/today?date="+testutil.Today().String(), nil, http.StatusOK).JSON(t, &day)
	do(t, api, h.Alice, http.MethodPost, "/diet/meals/meal/log-planned", map[string]any{"meal_id": day.Day.Planned[0].MealID, "day_id": day.Day.ID}, http.StatusOK)
	do(t, api, h.Alice, http.MethodPost, "/diet/meals/quick-log", map[string]any{"name": "Snack", "calories": 150, "protein": 5, "date": testutil.Day(1).String()}, http.StatusOK)

	dayRows := func(u twousers.User) (n int64) {
		h.Owner.Raw("SELECT count(*) FROM days WHERE user_id = ? AND deleted_at IS NULL", u.ID).Scan(&n)
		return n
	}
	before := dayRows(h.Alice)

	offsets := []int{0, 2, -1, 1, 0}
	var got struct {
		Days []map[string]any `json:"days"`
	}
	do(t, api, h.Alice, http.MethodGet, daysPath(0, 2, -1, 1, 0), nil, http.StatusOK).JSON(t, &got)
	if len(got.Days) != len(offsets) {
		t.Fatalf("got %d days, want %d", len(got.Days), len(offsets))
	}
	if after := dayRows(h.Alice); after != before+1 {
		t.Fatalf("Alice has %d days after the call, want %d (offset 2 created)", after, before+1)
	}
	for i, o := range offsets {
		entry := got.Days[i]
		var want map[string]any
		do(t, api, h.Alice, http.MethodGet, "/diet/logs/today?date="+testutil.Day(o).String(), nil, http.StatusOK).JSON(t, &want)
		delete(want, "today")
		if !reflect.DeepEqual(entry, want) {
			gotJSON, _ := json.Marshal(entry)
			wantJSON, _ := json.Marshal(want)
			t.Fatalf("offset %d:\n days: %s\ntoday: %s", o, gotJSON, wantJSON)
		}
	}
	if got.Days[0]["totalCalories"] == float64(0) || got.Days[3]["totalCalories"] != float64(150) {
		t.Fatalf("totals not loaded: today %v, yesterday %v", got.Days[0]["totalCalories"], got.Days[3]["totalCalories"])
	}

	var bob struct {
		Days []struct {
			Day struct {
				ID      uint  `json:"ID"`
				Planned []any `json:"plannedMeals"`
				Logged  []any `json:"loggedMeals"`
			} `json:"day"`
			Calories float64 `json:"totalCalories"`
		} `json:"days"`
	}
	do(t, api, h.Bob, http.MethodGet, daysPath(0, -1, 1), nil, http.StatusOK).JSON(t, &bob)
	for i, d := range bob.Days {
		alice := uint(got.Days[[]int{0, 2, 3}[i]]["day"].(map[string]any)["ID"].(float64))
		if d.Day.ID == alice || len(d.Day.Planned) != 0 || len(d.Day.Logged) != 0 || d.Calories != 0 {
			t.Fatalf("Bob's day %d shows Alice's data: %+v", i, d)
		}
	}

	tooMany := daysPath(make([]int, diet.MaxDaysPerRequest+1)...)
	for _, path := range []string{"/diet/logs/days", "/diet/logs/days?date=x", daysPath(0) + "&date=", tooMany} {
		do(t, api, h.Alice, http.MethodGet, path, nil, http.StatusBadRequest)
	}
}

func TestDiet_concurrentTargetSavesKeepOneVersion(t *testing.T) {
	h, api := dietAPI(t)
	_, planID := today(t, api, h.Alice)

	first, end := h.Ctx(h.Alice)
	if _, err := diet.UpdatePlanMacros(first, planID, diet.PlanMacros{Calories: 2100}); err != nil {
		_ = end(false)
		t.Fatal(err)
	}
	second := make(chan error, 1)
	go func() {
		second <- h.Run(h.Alice, func(ctx context.Context) error {
			_, err := diet.UpdatePlanMacros(ctx, planID, diet.PlanMacros{Calories: 2200})
			return err
		})
	}()
	var waiting int64
	for deadline := time.Now().Add(10 * time.Second); waiting == 0 && time.Now().Before(deadline); time.Sleep(10 * time.Millisecond) {
		if err := h.Owner.Raw("SELECT count(*) FROM pg_stat_activity WHERE datname = current_database() AND wait_event_type = 'Lock'").Scan(&waiting).Error; err != nil {
			t.Error(err)
			break
		}
	}
	if err := end(true); err != nil {
		t.Fatal(err)
	}
	if err := <-second; err != nil {
		t.Fatal(err)
	}
	if waiting == 0 {
		t.Fatal("the second save never waited for the first")
	}

	var versions []diet.Plan
	if err := h.Owner.Where("user_id = ? AND effective_from IS NOT NULL", h.Alice.ID).Find(&versions).Error; err != nil {
		t.Fatal(err)
	}
	if len(versions) != 1 || versions[0].Calories != 2200 {
		t.Fatalf("versions %+v, want one at 2200 kcal", versions)
	}
}
