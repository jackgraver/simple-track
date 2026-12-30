package diet_test

import (
	"context"
	"net/http"
	"reflect"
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
		api.DoFor(u, owner, http.MethodGet, "/diet/logs/today?date="+testutil.Today().String(), nil).Status(t, http.StatusOK).JSON(t, &d)
		return d
	}
	quickLog := func(name string) map[string]any {
		return map[string]any{"name": name, "calories": 300, "date": testutil.Today().String()}
	}
	date := testutil.Today().String()

	refused(api.DoFor(B, A, http.MethodGet, "/diet/logs/today?date="+testutil.Today().String(), nil), "diet:read")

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
	refused(api.DoFor(B, A, http.MethodGet, "/diet/logs/today?date="+testutil.Today().String(), nil), "diet:read")
	h.Owner.Exec(`UPDATE users SET feature_overrides = '{}' WHERE id = ?`, A.ID)
	todayOf(B, A)

	// Revoked: refused, and row-level security shows Bob nothing of Alice's.
	h.Owner.Exec(`DELETE FROM access_grants`)
	refused(api.DoFor(B, A, http.MethodGet, "/diet/logs/today?date="+testutil.Today().String(), nil), "diet:read")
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

// A private food in a meal, saved meal or recipe shows to everyone who can see that meal, but
// stays out of the reader's own picker.
func TestDietShared_privateFoods(t *testing.T) {
	h, api := dietAPI(t)
	A, B := h.Alice, h.Bob
	h.Share(A, B, sharing.Diet, map[sharing.Node]sharing.Access{sharing.Diet: sharing.Write})

	logged := food(t, api, A, "Alice's granola", nil)
	cooked := food(t, api, A, "Alice's stock", nil)
	food(t, api, A, "Alice's secret", nil)
	bobs := food(t, api, B, "Bob's bread", nil)
	api.Do(A, http.MethodPost, "/diet/meals/meal/new", map[string]any{"meal": mealBody("Breakfast", logged, nil)}).Status(t, http.StatusCreated)
	api.Do(A, http.MethodPost, "/diet/meals/composite-food/new",
		map[string]any{"name": "Soup", "items": []map[string]any{{"food_id": cooked, "amount": 1}}}).Status(t, http.StatusCreated)

	visible := func(u twousers.User) []string {
		t.Helper()
		var names []string
		if err := h.Run(u, func(ctx context.Context) error {
			return database.From(ctx).Raw("SELECT name FROM foods ORDER BY name").Scan(&names).Error
		}); err != nil {
			t.Fatal(err)
		}
		return names
	}
	if got, want := visible(B), []string{"Alice's granola", "Alice's stock", "Bob's bread"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("bob can read %v, want %v", got, want)
	}
	if foods, _ := foodNames(t, api, B); !reflect.DeepEqual(foods, []string{"Bob's bread"}) {
		t.Fatalf("bob's own picker offers %v", foods)
	}

	// Bob logs his private food in Alice's diet: she can read it there.
	api.DoFor(B, A, http.MethodPost, "/diet/meals/meal/new", map[string]any{"meal": mealBody("Toast", bobs, nil)}).Status(t, http.StatusCreated)
	if got := visible(A); !contains(got, "Bob's bread") {
		t.Fatalf("alice can't read the food bob logged for her: %v", got)
	}
	if foods, _ := foodNames(t, api, A); contains(foods, "Bob's bread") {
		t.Fatalf("alice's picker offers bob's food: %v", foods)
	}
}
