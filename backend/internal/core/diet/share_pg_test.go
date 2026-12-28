package diet_test

import (
	"context"
	"net/http"
	"slices"
	"testing"

	"be-simpletracker/internal/core/auth"
	"be-simpletracker/internal/core/diet"
	"be-simpletracker/internal/core/diet/testutil"
	"be-simpletracker/internal/core/diet/water"
	"be-simpletracker/internal/database"
	"be-simpletracker/internal/database/twousers"
	"be-simpletracker/internal/sharing"

	"github.com/gin-gonic/gin"
)

// Diet shared with a grant (simple-track-173.4): Bob acts on Alice's diet with X-Owner.

type sharedDay struct {
	Day struct {
		ID          uint `json:"ID"`
		PlanID      uint `json:"plan_id"`
		LoggedMeals []struct {
			MealID   uint  `json:"meal_id"`
			LoggedBy *uint `json:"logged_by"`
			Meal     struct {
				Name  string `json:"name"`
				Items []struct {
					Food struct {
						Name string `json:"name"`
					} `json:"food"`
				} `json:"items"`
			} `json:"meal"`
		} `json:"loggedMeals"`
	} `json:"day"`
	TotalCalories float32 `json:"totalCalories"`
}

func TestDietShared(t *testing.T) {
	h := twousers.New(t)
	api := h.Router(func(g *gin.RouterGroup) {
		diet.Register(g.Group("/diet"))
		water.Register(g.Group("/tracking/water"))
	})
	A, B := h.Alice, h.Bob
	view := map[sharing.Node]sharing.Access{sharing.Diet: sharing.Read}
	log := map[sharing.Node]sharing.Access{sharing.Diet: sharing.Write, sharing.DietPlans: sharing.Read}
	manage := map[sharing.Node]sharing.Access{sharing.Diet: sharing.Write}
	grant := func(grants map[sharing.Node]sharing.Access) { h.Share(A, B, sharing.Diet, grants) }
	refused := func(rec *twousers.Response, need string) {
		t.Helper()
		var body struct{ Code, Node, Access string }
		rec.JSON(t, &body)
		if rec.Code != http.StatusForbidden || body.Code != auth.NotSharedCode || body.Node+":"+body.Access != need {
			t.Fatalf("%d %s, want 403 not_shared needing %s", rec.Code, rec.Body, need)
		}
	}
	todayOf := func(u, owner twousers.User) sharedDay {
		t.Helper()
		var d sharedDay
		api.DoFor(u, owner, http.MethodGet, "/diet/logs/today", nil).Status(t, http.StatusOK).JSON(t, &d)
		return d
	}
	quickLog := func(name string) map[string]any { return map[string]any{"name": name, "calories": 300} }
	date := testutil.Today().String()

	refused(api.DoFor(B, A, http.MethodGet, "/diet/logs/today", nil), "diet:read")

	// View. Alice has never opened diet: Bob's read creates her day and default plan.
	grant(view)
	viewed := todayOf(B, A)
	if viewed.Day.ID == 0 || viewed.Day.PlanID == 0 {
		t.Fatalf("bob's view of alice's today: %+v, want her day and plan", viewed)
	}
	var owners []uint
	h.Owner.Raw(`SELECT user_id FROM days UNION ALL SELECT user_id FROM plans`).Scan(&owners)
	if len(owners) != 2 || owners[0] != A.ID || owners[1] != A.ID {
		t.Fatalf("day and plan owners %v, want alice's", owners)
	}
	if got := todayOf(A, A); got.Day.ID != viewed.Day.ID {
		t.Fatalf("alice's today is day %d, bob saw %d", got.Day.ID, viewed.Day.ID)
	}

	api.Do(A, http.MethodPost, "/diet/meals/quick-log", quickLog("Toast")).Status(t, http.StatusOK)
	api.Do(A, http.MethodPost, "/tracking/water", map[string]any{"date": date, "amount_oz": 12}).Status(t, http.StatusOK)
	viewed = todayOf(B, A)
	if len(viewed.Day.LoggedMeals) != 1 || viewed.Day.LoggedMeals[0].Meal.Items[0].Food.Name == "" || viewed.TotalCalories != 300 {
		t.Fatalf("bob's view: %+v, want alice's toast with its quick-entry food", viewed)
	}
	var waterOut struct{ Logs []water.WaterLog }
	api.DoFor(B, A, http.MethodGet, "/tracking/water?date="+date, nil).Status(t, http.StatusOK).JSON(t, &waterOut)
	if len(waterOut.Logs) != 1 {
		t.Fatalf("bob sees %d of alice's water logs, want 1", len(waterOut.Logs))
	}
	if got := todayOf(B, B); len(got.Day.LoggedMeals) != 0 {
		t.Fatalf("bob's own day shows %+v", got.Day.LoggedMeals)
	}
	refused(api.DoFor(B, A, http.MethodPost, "/diet/meals/quick-log", quickLog("Cake")), "diet:write")
	refused(api.DoFor(B, A, http.MethodPost, "/tracking/water", map[string]any{"date": date, "amount_oz": 8}), "diet:write")

	// Log: Bob's entries land in Alice's diet, marked as his.
	grant(log)
	api.DoFor(B, A, http.MethodPost, "/diet/meals/quick-log", quickLog("Soup")).Status(t, http.StatusOK)
	api.DoFor(B, A, http.MethodPost, "/tracking/water", map[string]any{"date": date, "amount_oz": 8}).Status(t, http.StatusOK)
	mine := todayOf(A, A)
	if len(mine.Day.LoggedMeals) != 2 {
		t.Fatalf("alice has %d logged meals, want 2", len(mine.Day.LoggedMeals))
	}
	var soup uint
	for _, l := range mine.Day.LoggedMeals {
		switch l.Meal.Name {
		case "Toast":
			if l.LoggedBy != nil {
				t.Fatalf("alice's own toast has logged_by %d", *l.LoggedBy)
			}
		case "Soup":
			soup = l.MealID
			if l.LoggedBy == nil || *l.LoggedBy != B.ID || l.Meal.Items[0].Food.Name == "" {
				t.Fatalf("soup %+v, want logged_by bob with its food readable by alice", l)
			}
		}
	}
	api.Do(A, http.MethodGet, "/tracking/water?date="+date, nil).Status(t, http.StatusOK).JSON(t, &waterOut)
	byBob := 0
	for _, w := range waterOut.Logs {
		if w.LoggedBy != nil && *w.LoggedBy == B.ID {
			byBob++
		}
	}
	if len(waterOut.Logs) != 2 || byBob != 1 {
		t.Fatalf("alice's water %+v, want 2 with one logged by bob", waterOut.Logs)
	}

	// Alice editing the log Bob made keeps it his.
	foodID := food(t, api, A, "Rice", nil)
	api.Do(A, http.MethodPost, "/diet/meals/meal/editlogged", map[string]any{
		"day_id": mine.Day.ID, "oldMealID": soup, "meal": mealBody("Soup", foodID, nil),
	}).Status(t, http.StatusOK)
	var loggedBy []*uint
	h.Owner.Raw(`SELECT logged_by FROM day_logs WHERE deleted_at IS NULL ORDER BY id`).Scan(&loggedBy)
	if len(loggedBy) != 2 || loggedBy[1] == nil || *loggedBy[1] != B.ID {
		t.Fatalf("logged_by %v after alice's edit, want bob's kept", loggedBy)
	}

	saved := map[string]any{"name": "Bowl", "items": []any{map[string]any{"food_id": foodID, "amount": 1}}}
	refused(api.DoFor(B, A, http.MethodPost, "/diet/meals/saved-meal/new", saved), "diet.plans:write")
	refused(api.DoFor(B, A, http.MethodPost, "/diet/meals/meal/new", map[string]any{
		"meal": mealBody("Bowl", foodID, nil), "log": true, "save_to_library": true}), "diet.plans:write")
	refused(api.DoFor(B, A, http.MethodPost, "/tracking/water/presets", map[string]any{"name": "Mug", "amount_oz": 12}), "diet.plans:write")

	// Row-level security holds on its own: with the app's checks skipped, a log grant still can't
	// write Alice's saved meals.
	ctx, end := h.Ctx(B)
	if err := database.SetOwner(ctx, A.ID); err != nil {
		t.Fatal(err)
	}
	if err := database.From(ctx).Create(&diet.SavedMeal{Name: "Sneaky"}).Error; err == nil {
		t.Fatal("bob wrote alice's saved meal with a log grant")
	}
	_ = end(false)

	// Manage.
	grant(manage)
	api.DoFor(B, A, http.MethodPost, "/diet/meals/saved-meal/new", saved).Status(t, http.StatusCreated)
	var savedResp struct {
		SavedMeals []struct {
			Name string `json:"name"`
		} `json:"saved_meals"`
	}
	api.Do(A, http.MethodGet, "/diet/meals/saved-meal/all", nil).Status(t, http.StatusOK).JSON(t, &savedResp)
	if len(savedResp.SavedMeals) != 1 || savedResp.SavedMeals[0].Name != "Bowl" {
		t.Fatalf("alice's saved meals %+v, want bob's bowl", savedResp.SavedMeals)
	}

	// Owner's feature off: dormant, not gone.
	h.Owner.Exec(`UPDATE users SET feature_overrides = '{"diet": false}' WHERE id = ?`, A.ID)
	refused(api.DoFor(B, A, http.MethodGet, "/diet/logs/today", nil), "diet:read")
	h.Owner.Exec(`UPDATE users SET feature_overrides = '{}' WHERE id = ?`, A.ID)
	todayOf(B, A)

	// Revoked: refused, and row-level security shows Bob nothing of Alice's.
	h.Owner.Exec(`DELETE FROM access_grants`)
	refused(api.DoFor(B, A, http.MethodGet, "/diet/logs/today", nil), "diet:read")
	ctx, end = h.Ctx(B)
	defer func() { _ = end(false) }()
	if err := database.SetOwner(ctx, A.ID); err != nil {
		t.Fatal(err)
	}
	var visible int64
	database.From(ctx).Raw(`SELECT (SELECT count(*) FROM days WHERE user_id = @a) + (SELECT count(*) FROM day_logs WHERE user_id = @a)
		+ (SELECT count(*) FROM water_logs WHERE user_id = @a) + (SELECT count(*) FROM saved_meals WHERE user_id = @a)`,
		map[string]any{"a": A.ID}).Scan(&visible)
	if visible != 0 {
		t.Fatalf("bob still sees %d of alice's diet rows after the revoke", visible)
	}
}

func TestDietShared_recipeWithQuickEntryFood(t *testing.T) {
	h := twousers.New(t)
	api := h.Router(func(g *gin.RouterGroup) { diet.Register(g.Group("/diet")) })
	A, B := h.Alice, h.Bob
	carol := h.NewUser("carol", false)

	rice := food(t, api, A, "Rice", nil)
	// Rows no meal uses, so the recipe is the only thing that can make them visible. Bob created
	// one of them, as he would by quick-logging for Alice.
	quickEntry := func(name string, creator twousers.User) uint {
		t.Helper()
		var id uint
		if err := h.Owner.Raw(`INSERT INTO foods (name, serving_type, serving_amount, calories, quick_entry, created_by)
			VALUES (?, 'g', 1, 100, true, ?) RETURNING id`, name, creator.ID).Scan(&id).Error; err != nil {
			t.Fatal(err)
		}
		return id
	}
	alices, bobs := quickEntry("Salsa", A), quickEntry("Stock", B)
	unused := quickEntry("Unused", A)
	var recipe uint
	if err := h.Owner.Raw(`INSERT INTO composite_foods (name, user_id) VALUES ('Burrito', ?) RETURNING id`, A.ID).Scan(&recipe).Error; err != nil {
		t.Fatal(err)
	}
	if err := h.Owner.Exec(`INSERT INTO composite_food_items (composite_food_id, food_id, amount, user_id)
		SELECT ?, id, 1, ? FROM foods WHERE id IN ?`, recipe, A.ID, []uint{rice, alices, bobs}).Error; err != nil {
		t.Fatal(err)
	}

	wantWholeRecipe := func(u twousers.User) {
		t.Helper()
		var out struct {
			Recipes []struct {
				Calories float32 `json:"calories"`
				Items    []struct {
					FoodID uint `json:"food_id"`
					Food   struct {
						ID   uint   `json:"ID"`
						Name string `json:"name"`
					} `json:"food"`
				} `json:"items"`
			} `json:"composite_foods"`
			Foods []struct {
				ID uint `json:"ID"`
			} `json:"foods"`
		}
		api.DoFor(u, A, http.MethodGet, "/diet/meals/food/all", nil).Status(t, http.StatusOK).JSON(t, &out)
		if len(out.Recipes) != 1 || len(out.Recipes[0].Items) != 3 {
			t.Fatalf("%s sees recipes %+v, want alice's burrito with 3 items", u.Username, out.Recipes)
		}
		for _, it := range out.Recipes[0].Items {
			if it.Food.ID != it.FoodID || it.Food.Name == "" {
				t.Errorf("%s can't see food %d of the recipe: %+v", u.Username, it.FoodID, it.Food)
			}
		}
		for _, f := range out.Foods {
			if f.ID != rice {
				t.Errorf("%s's food picker offers quick-entry food %d", u.Username, f.ID)
			}
		}
	}
	wantVisible := func(u twousers.User, want ...uint) {
		t.Helper()
		err := h.Run(u, func(ctx context.Context) error {
			var got []uint
			if err := database.From(ctx).Raw(`SELECT id FROM foods WHERE quick_entry ORDER BY id`).Scan(&got).Error; err != nil {
				return err
			}
			if !slices.Equal(got, want) {
				t.Errorf("%s sees quick-entry foods %v, want %v", u.Username, got, want)
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}

	wantVisible(B, bobs)
	h.Share(A, B, sharing.Diet, map[sharing.Node]sharing.Access{sharing.Diet: sharing.Read})
	wantWholeRecipe(A)
	wantWholeRecipe(B)
	wantVisible(A, alices, bobs, unused)
	wantVisible(B, alices, bobs)
	wantVisible(carol)
	wantVisible(h.Admin)
	api.DoFor(carol, A, http.MethodGet, "/diet/meals/food/all", nil).Status(t, http.StatusForbidden)
	api.Do(carol, http.MethodPost, "/diet/meals/composite-food/new",
		map[string]any{"name": "Guess", "items": []any{map[string]any{"food_id": alices, "amount": 1}}}).Status(t, http.StatusBadRequest)

	h.Share(A, B, sharing.Diet, nil)
	wantVisible(B, bobs)
	wantVisible(A, alices, bobs, unused)
}
