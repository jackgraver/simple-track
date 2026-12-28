package diet_test

import (
	"slices"
	"testing"
	"time"

	"be-simpletracker/internal/api/query"
	"be-simpletracker/internal/clock"
	"be-simpletracker/internal/core/diet"
	"be-simpletracker/internal/core/diet/testutil"
	"be-simpletracker/internal/search"
)

func TestMealPlanOn_returnsDayAndTotals(t *testing.T) {
	db := testutil.SetupTestDB(t)
	ctx := testutil.Ctx(db)
	plan := testutil.SeedPlan(t, db, "P")
	day := testutil.SeedDay(t, db, testutil.Today(), plan.ID)
	food := testutil.SeedFood(t, db, "Rice", testutil.DefaultMacros())
	meal := testutil.SeedMeal(t, db, "Lunch", food.ID, 1)
	testutil.SeedDayLog(t, db, day.ID, meal.ID)

	gotDay, tot, err := diet.MealPlanOn(ctx, testutil.Today())
	if err != nil {
		t.Fatal(err)
	}
	if gotDay.ID == 0 || tot.Calories != 100 {
		t.Fatalf("day %+v totals %+v", gotDay, tot)
	}
}

func TestGoalsToday_pastMidnightIsStillTheDayBefore(t *testing.T) {
	db := testutil.SetupTestDB(t)
	ctx := testutil.Ctx(db)
	t.Cleanup(clock.Reset)
	for hour, want := range map[int]string{2: "2026-01-15", 5: "2026-01-16"} {
		clock.Set(time.Date(2026, 1, 16, hour, 0, 0, 0, time.Local))
		if err := db.Unscoped().Where("1 = 1").Delete(&diet.DietDay{}).Error; err != nil {
			t.Fatal(err)
		}
		if _, err := diet.GoalsToday(ctx); err != nil {
			t.Fatal(err)
		}
		days, err := diet.AllMealDays(ctx)
		if err != nil || len(days) != 1 || days[0].Date.String() != want {
			t.Errorf("at %d:00 opened %+v, %v, want %s", hour, days, err, want)
		}
	}
}

func firstOfMonth() clock.Day {
	today := testutil.Today()
	return today.AddDays(1 - today.Time().Day())
}

func TestMealPlanWeek_andMonth(t *testing.T) {
	db := testutil.SetupTestDB(t)
	ctx := testutil.Ctx(db)
	plan := testutil.SeedPlan(t, db, "P")
	testutil.SeedDay(t, db, testutil.Today(), plan.ID)
	week, err := diet.MealPlanWeek(ctx)
	if err != nil || len(week) == 0 {
		t.Fatalf("week %+v err %v", week, err)
	}
	days, err := diet.MealPlanMonth(ctx, firstOfMonth())
	if err != nil || len(days) != 1 {
		t.Fatalf("month days=%d err=%v", len(days), err)
	}
}

func TestMonthPlannedSummary(t *testing.T) {
	db := testutil.SetupTestDB(t)
	ctx := testutil.Ctx(db)
	plan := testutil.SeedPlan(t, db, "P")
	day := testutil.SeedDay(t, db, testutil.Today(), plan.ID)
	food := testutil.SeedFood(t, db, "Carrot", testutil.DefaultMacros())
	meal := testutil.SeedMeal(t, db, "Side", food.ID, 1)
	testutil.SeedPlannedMeal(t, db, day.ID, meal.ID, 0, false)
	eaten := testutil.SeedMeal(t, db, "Eaten", food.ID, 1)
	testutil.SeedPlannedMeal(t, db, day.ID, eaten.ID, 1, true)
	unlogged, all, err := diet.MonthPlannedSummary(ctx, firstOfMonth())
	if err != nil || len(unlogged) == 0 || len(all) != len(unlogged) {
		t.Fatalf("unlogged %+v all %+v err %v", unlogged, all, err)
	}
	i := testutil.Today().Time().Day() - 1
	if unlogged[i] != 1 || all[i] != 2 {
		t.Fatalf("today: unlogged %d all %d, want 1 and 2", unlogged[i], all[i])
	}
}

func TestMonthPlannedSummary_coversTheWholeMonth(t *testing.T) {
	db := testutil.SetupTestDB(t)
	ctx := testutil.Ctx(db)
	plan := testutil.SeedPlan(t, db, "P")
	food := testutil.SeedFood(t, db, "Carrot", testutil.DefaultMacros())
	for _, d := range []string{"2026-01-31", "2026-02-01", "2026-02-28", "2026-03-01"} {
		date, _ := clock.ParseDay(d)
		day := testutil.SeedDay(t, db, date, plan.ID)
		testutil.SeedPlannedMeal(t, db, day.ID, testutil.SeedMeal(t, db, "Side", food.ID, 1).ID, 0, false)
	}
	feb, _ := clock.ParseDay("2026-02-01")
	unlogged, all, err := diet.MonthPlannedSummary(ctx, feb)
	if err != nil {
		t.Fatal(err)
	}
	want := make([]int, 28)
	want[0], want[27] = 1, 1
	if !slices.Equal(unlogged, want) || !slices.Equal(all, want) {
		t.Fatalf("unlogged %v all %v, want %v", unlogged, all, want)
	}
	days, err := diet.MealPlanMonth(ctx, feb)
	if err != nil || len(days) != 2 {
		t.Fatalf("%d days in February, err %v, want 2", len(days), err)
	}
}

func TestMealPlanDay_andGoalsToday(t *testing.T) {
	db := testutil.SetupTestDB(t)
	ctx := testutil.Ctx(db)
	plan := testutil.SeedPlan(t, db, "Goals")
	day := testutil.SeedDay(t, db, testutil.Today(), plan.ID)
	gotDay, tot, err := diet.MealPlanDay(ctx, day.ID)
	if err != nil || gotDay.ID != day.ID {
		t.Fatalf("day %+v err %v", gotDay, err)
	}
	if tot.Calories != 0 {
		t.Fatalf("expected zero totals, got %+v", tot)
	}
	goals, err := diet.GoalsToday(ctx)
	if err != nil || goals.Name != "Goals" {
		t.Fatalf("goals %+v err %v", goals, err)
	}
}

func TestDayWithTotalsHelpers(t *testing.T) {
	db := testutil.SetupTestDB(t)
	ctx := testutil.Ctx(db)
	plan := testutil.SeedPlan(t, db, "P")
	day := testutil.SeedDay(t, db, testutil.Today(), plan.ID)
	food := testutil.SeedFood(t, db, "Nuts", testutil.DefaultMacros())
	meal := testutil.SeedMeal(t, db, "Snack", food.ID, 1)
	testutil.SeedDayLog(t, db, day.ID, meal.ID)

	byID, err := diet.DayWithTotalsByID(ctx, int(day.ID))
	if err != nil || byID.Totals.Calories != 100 {
		t.Fatalf("byID %+v err %v", byID, err)
	}
	loaded, err := diet.DayByID(ctx, int(day.ID))
	if err != nil {
		t.Fatal(err)
	}
	wrap := diet.DayWithTotalsForDay(ctx, loaded)
	if wrap.Totals.Calories != 100 {
		t.Fatalf("wrap %+v", wrap)
	}
	reloaded, err := diet.ReloadDayWithTotals(ctx, loaded)
	if err != nil || reloaded.Totals.Calories != 100 {
		t.Fatalf("reloaded %+v err %v", reloaded, err)
	}
}

func TestFindMealPlanDayByRowIDOrToday(t *testing.T) {
	db := testutil.SetupTestDB(t)
	ctx := testutil.Ctx(db)
	plan := testutil.SeedPlan(t, db, "P")
	day := testutil.SeedDay(t, db, testutil.Today(), plan.ID)
	byID, err := diet.FindMealPlanDayByRowIDOrToday(ctx, day.ID)
	if err != nil || byID.ID != day.ID {
		t.Fatalf("byID %+v err %v", byID, err)
	}
	today, err := diet.FindMealPlanDayByRowIDOrToday(ctx, 0)
	if err != nil || today.ID == 0 {
		t.Fatalf("today %+v err %v", today, err)
	}
}

func TestFoodAndCompositeServices(t *testing.T) {
	ctx := testutil.Ctx(testutil.SetupTestDB(t))
	created, err := diet.CreateFood(ctx, &diet.Food{
		Name: "Broccoli", ServingType: "g", ServingAmount: 100, Calories: 34,
	}, nil)
	if err != nil || created.ID == 0 {
		t.Fatalf("food %+v err %v", created, err)
	}
	picker, err := diet.FoodsSearch(ctx, search.Query{})
	if err != nil || len(picker) != 1 {
		t.Fatalf("picker %+v err %v", picker, err)
	}
	cfID, err := diet.CompositeFoodCreate(ctx, &diet.CompositeFood{
		Name: "Mix",
		Items: []diet.CompositeFoodItem{{
			FoodID: created.ID,
			Amount: 1,
		}},
	})
	if err != nil {
		t.Fatal(err)
	}
	cf, err := diet.CompositeFoodByID(ctx, cfID)
	if err != nil || cf.Name != "Mix" {
		t.Fatalf("cf %+v err %v", cf, err)
	}
	composites, err := diet.CompositeFoodsSearch(ctx, search.Query{})
	if err != nil || len(composites) != 1 {
		t.Fatalf("composites %+v err %v", composites, err)
	}
}

func TestMealAndLoggingServices(t *testing.T) {
	db := testutil.SetupTestDB(t)
	ctx := testutil.Ctx(db)
	plan := testutil.SeedPlan(t, db, "P")
	day := testutil.SeedDay(t, db, testutil.Today(), plan.ID)
	food := testutil.SeedFood(t, db, "Potato", testutil.DefaultMacros())
	mealID, err := diet.MealCreate(ctx, &diet.Meal{
		Name:  "Baked",
		Items: []diet.MealItem{{FoodID: food.ID, Amount: 1}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := diet.CreateDayMeal(ctx, &diet.DayLog{DayID: day.ID, MealID: mealID}); err != nil {
		t.Fatal(err)
	}
	ok, err := diet.DayLogExists(ctx, day.ID, mealID)
	if err != nil || !ok {
		t.Fatalf("exists %v err %v", ok, err)
	}
	meal, err := diet.MealByID(ctx, mealID)
	if err != nil || meal.Name != "Baked" {
		t.Fatalf("meal %+v err %v", meal, err)
	}
	meals, err := diet.MealsAll(ctx, nil)
	if err != nil || len(meals) != 1 {
		t.Fatalf("meals %+v err %v", meals, err)
	}
	tot := diet.CalculateTotals(ctx, day.ID)
	if tot.Calories != 100 {
		t.Fatalf("tot %+v", tot)
	}
}

func TestSavedMealServices(t *testing.T) {
	db := testutil.SetupTestDB(t)
	ctx := testutil.Ctx(db)
	plan := testutil.SeedPlan(t, db, "P")
	day := testutil.SeedDay(t, db, testutil.Today(), plan.ID)
	food := testutil.SeedFood(t, db, "Avocado", testutil.DefaultMacros())
	smID, err := diet.SavedMealCreate(ctx, &diet.SavedMeal{
		Name:  "Avocado Toast",
		Items: []diet.SavedMealItem{{FoodID: food.ID, Amount: 1}},
	})
	if err != nil {
		t.Fatal(err)
	}
	meal := testutil.SeedMeal(t, db, "Toast", food.ID, 1)
	testutil.SeedPlannedFromSaved(t, db, day.ID, meal.ID, smID)
	info, err := diet.SavedMealPlannedUsageInfo(ctx, smID)
	if err != nil || info.ReferenceCount != 1 {
		t.Fatalf("info %+v err %v", info, err)
	}
	all, err := diet.SavedMealsSearch(ctx, search.Query{})
	if err != nil || len(all) != 1 {
		t.Fatalf("all %+v err %v", all, err)
	}
	if err := diet.SavedMealReplace(ctx, smID, &diet.SavedMeal{
		Name:  "Updated Toast",
		Items: []diet.SavedMealItem{{FoodID: food.ID, Amount: 2}},
	}); err != nil {
		t.Fatal(err)
	}
	if err := diet.DeleteSavedMeal(ctx, smID); err != nil {
		t.Fatal(err)
	}
}

func TestSavedMealByID(t *testing.T) {
	db := testutil.SetupTestDB(t)
	ctx := testutil.Ctx(db)
	food := testutil.SeedFood(t, db, "Cheddar", testutil.DefaultMacros())
	smID, err := diet.SavedMealCreate(ctx, &diet.SavedMeal{
		Name:  "Cheese Snack",
		Items: []diet.SavedMealItem{{FoodID: food.ID, Amount: 1}},
	})
	if err != nil {
		t.Fatal(err)
	}
	sm, err := diet.SavedMealByID(ctx, smID)
	if err != nil || sm.Name != "Cheese Snack" {
		t.Fatalf("sm %+v err %v", sm, err)
	}
}

func TestPlannedMealServices(t *testing.T) {
	db := testutil.SetupTestDB(t)
	ctx := testutil.Ctx(db)
	plan := testutil.SeedPlan(t, db, "P")
	testutil.SeedDay(t, db, testutil.Today(), plan.ID)
	food := testutil.SeedFood(t, db, "Chicken Breast", testutil.DefaultMacros())
	sm := testutil.SeedSavedMeal(t, db, "Meal Prep", food.ID)
	if err := diet.PlanSavedMeal(ctx, testutil.Today(), sm.ID, ""); err != nil {
		t.Fatal(err)
	}
	day, err := diet.FindDayByDate(ctx, testutil.Today())
	if err != nil {
		t.Fatal(err)
	}
	if len(day.PlannedMeals) == 0 {
		loaded, err := diet.DayByID(ctx, int(day.ID))
		if err != nil {
			t.Fatal(err)
		}
		if len(loaded.PlannedMeals) == 0 {
			t.Fatal("expected planned meal")
		}
		ids := make([]uint, len(loaded.PlannedMeals))
		for i, pm := range loaded.PlannedMeals {
			ids[i] = pm.ID
		}
		if err := diet.ReorderPlannedMeals(ctx, testutil.Today(), ids); err != nil {
			t.Fatal(err)
		}
		if err := diet.DeletePlannedMeal(ctx, testutil.Today(), ids[0]); err != nil {
			t.Fatal(err)
		}
	}
}

func TestLogPlannedMeal_andDeleteLoggedMeal(t *testing.T) {
	db := testutil.SetupTestDB(t)
	ctx := testutil.Ctx(db)
	plan := testutil.SeedPlan(t, db, "P")
	day := testutil.SeedDay(t, db, testutil.Today(), plan.ID)
	food := testutil.SeedFood(t, db, "Cottage Cheese", testutil.DefaultMacros())
	meal := testutil.SeedMeal(t, db, "Snack", food.ID, 1)
	pm := testutil.SeedPlannedMeal(t, db, day.ID, meal.ID, 0, false)
	if err := diet.LogPlannedMeal(ctx, day.ID, meal.ID); err != nil {
		t.Fatal(err)
	}
	if err := diet.DeleteLoggedMeal(ctx, day.ID, meal.ID); err != nil {
		t.Fatal(err)
	}
	var back diet.PlannedMeal
	db.First(&back, pm.ID)
	if back.Logged {
		t.Fatal("planned meal should be back to planned")
	}
}

func TestEditAndQuickLogServices(t *testing.T) {
	db := testutil.SetupTestDB(t)
	ctx := testutil.Ctx(db)
	plan := testutil.SeedPlan(t, db, "P")
	day := testutil.SeedDay(t, db, testutil.Today(), plan.ID)
	food := testutil.SeedFood(t, db, "Protein Bar", testutil.DefaultMacros())
	oldMeal := testutil.SeedMeal(t, db, "Old", food.ID, 1)
	testutil.SeedDayLog(t, db, day.ID, oldMeal.ID)
	if err := diet.EditLoggedMeal(ctx, day.ID, oldMeal.ID, &diet.Meal{
		Name:  "Edited",
		Items: []diet.MealItem{{FoodID: food.ID, Amount: 2}},
	}); err != nil {
		t.Fatal(err)
	}
	result, err := diet.QuickLogDay(ctx, diet.QuickLogParams{
		DisplayName: "Shake",
		FoodRowName: "Shake [ql-42]",
		Calories:    180,
		Protein:     25,
	})
	if err != nil || result.Totals.Calories == 0 {
		t.Fatalf("quick log %+v err %v", result, err)
	}
}

func TestUpdateDayLogMeal(t *testing.T) {
	db := testutil.SetupTestDB(t)
	ctx := testutil.Ctx(db)
	plan := testutil.SeedPlan(t, db, "P")
	day := testutil.SeedDay(t, db, testutil.Today(), plan.ID)
	food := testutil.SeedFood(t, db, "Bread", testutil.DefaultMacros())
	oldMeal := testutil.SeedMeal(t, db, "Old", food.ID, 1)
	newMeal := testutil.SeedMeal(t, db, "New", food.ID, 1)
	testutil.SeedDayLog(t, db, day.ID, oldMeal.ID)
	if err := diet.UpdateDayLogMeal(ctx, day.ID, oldMeal.ID, newMeal.ID); err != nil {
		t.Fatal(err)
	}
	ok, _ := diet.DayLogExists(ctx, day.ID, newMeal.ID)
	if !ok {
		t.Fatal("expected updated log")
	}
}

func TestGetAllPlans_andUpdatePlanMacros(t *testing.T) {
	db := testutil.SetupTestDB(t)
	ctx := testutil.Ctx(db)
	testutil.SeedPlan(t, db, "One")
	testutil.SeedPlan(t, db, "Two")
	all, err := diet.PlansGetAll(ctx, query.Params{})
	if err != nil || len(all.Data) != 2 {
		t.Fatalf("all %+v err %v", all, err)
	}
	updated, err := diet.UpdatePlanMacros(ctx, all.Data[0].ID, diet.PlanMacros{Calories: 2100, Protein: 160, Fiber: 35, Carbs: 180, Fat: 70})
	if err != nil || updated.Calories != 2100 {
		t.Fatalf("updated %+v err %v", updated, err)
	}
}

func TestUpdatePlanMacrosCreatesPlanSnapshotForTodayForward(t *testing.T) {
	db := testutil.SetupTestDB(t)
	ctx := testutil.Ctx(db)
	plan := testutil.SeedPlan(t, db, "P")
	today := testutil.Today()
	yesterday := testutil.SeedDay(t, db, today.AddDays(-1), plan.ID)
	todayDay := testutil.SeedDay(t, db, today, plan.ID)
	tomorrow := testutil.SeedDay(t, db, today.AddDays(1), plan.ID)

	updated, err := diet.UpdatePlanMacros(ctx, plan.ID, diet.PlanMacros{Calories: 2100, Protein: 160, Fiber: 35, Carbs: 180, Fat: 70})
	if err != nil {
		t.Fatal(err)
	}
	if updated.ID == plan.ID {
		t.Fatal("expected a new plan snapshot")
	}
	if updated.EffectiveFrom == nil || *updated.EffectiveFrom != today {
		t.Fatalf("new plan starts %v, want %v", updated.EffectiveFrom, today)
	}

	var oldPlan diet.Plan
	if err := db.First(&oldPlan, plan.ID).Error; err != nil {
		t.Fatal(err)
	}
	if oldPlan.Calories != 2000 {
		t.Fatalf("old plan was mutated: %+v", oldPlan)
	}

	var days []diet.DietDay
	if err := db.Order("date ASC").Find(&days).Error; err != nil {
		t.Fatal(err)
	}
	if days[0].ID != yesterday.ID || days[0].PlanID != plan.ID {
		t.Fatalf("yesterday should keep old plan, got %+v", days[0])
	}
	if days[1].ID != todayDay.ID || days[1].PlanID != updated.ID {
		t.Fatalf("today should use new plan, got %+v", days[1])
	}
	if days[2].ID != tomorrow.ID || days[2].PlanID != updated.ID {
		t.Fatalf("future days should use new plan, got %+v", days[2])
	}
}

func TestUpdatePlanMacrosReplacesTodaysVersion(t *testing.T) {
	db := testutil.SetupTestDB(t)
	ctx := testutil.Ctx(db)
	base := testutil.SeedPlan(t, db, "P")
	today := testutil.Today()
	yesterday := testutil.SeedDay(t, db, today.AddDays(-1), base.ID)

	action, err := diet.SavePlanVersion(ctx, today, diet.PlanMacros{Calories: 1900}, "weight flat")
	if err != nil {
		t.Fatal(err)
	}
	for _, kcal := range []float32{2100, 2200} {
		saved, err := diet.UpdatePlanMacros(ctx, action.ID, diet.PlanMacros{Calories: kcal, Protein: 160})
		if err != nil {
			t.Fatal(err)
		}
		if saved.ID != action.ID || saved.Calories != kcal || saved.Reason != "weight flat" || saved.Name != "P" {
			t.Fatalf("saved %+v, want plan %d at %v kcal with its reason", saved, action.ID, kcal)
		}
	}

	var plans []diet.Plan
	if err := db.Order("id").Find(&plans).Error; err != nil {
		t.Fatal(err)
	}
	if len(plans) != 2 || plans[0].Calories != base.Calories || plans[0].EffectiveFrom != nil || plans[1].Calories != 2200 {
		t.Fatalf("plans %+v, want the untouched undated plan and one version for today", plans)
	}
	past, err := diet.FindDayByDate(ctx, yesterday.Date)
	if err != nil || past.PlanID != base.ID {
		t.Fatalf("yesterday %+v err %v, want plan %d", past, err, base.ID)
	}
}

func TestUpdatePlanMacrosStopsAtALaterVersion(t *testing.T) {
	db := testutil.SetupTestDB(t)
	ctx := testutil.Ctx(db)
	base := testutil.SeedPlan(t, db, "P")
	today := testutil.Today()
	later, err := diet.SavePlanVersion(ctx, today.AddDays(2), diet.PlanMacros{Calories: 2800}, "")
	if err != nil {
		t.Fatal(err)
	}
	testutil.SeedDay(t, db, today.AddDays(1), base.ID)
	testutil.SeedDay(t, db, today.AddDays(2), later.ID)

	saved, err := diet.UpdatePlanMacros(ctx, base.ID, diet.PlanMacros{Calories: 2100})
	if err != nil {
		t.Fatal(err)
	}
	for offset, want := range map[int]uint{1: saved.ID, 2: later.ID, 3: later.ID} {
		day, err := diet.FindDayByDate(ctx, today.AddDays(offset))
		if err != nil || day.PlanID != want {
			t.Errorf("day +%d: %+v err %v, want plan %d", offset, day, err, want)
		}
	}
}

func TestFindMealPlanDayUsesPlanEffectiveForDate(t *testing.T) {
	db := testutil.SetupTestDB(t)
	ctx := testutil.Ctx(db)
	plan := testutil.SeedPlan(t, db, "P")

	updated, err := diet.UpdatePlanMacros(ctx, plan.ID, diet.PlanMacros{Calories: 2100, Protein: 160, Fiber: 35, Carbs: 180, Fat: 70})
	if err != nil {
		t.Fatal(err)
	}

	yesterday, err := diet.FindDayByDate(ctx, testutil.Today().AddDays(-1))
	if err != nil {
		t.Fatal(err)
	}
	if yesterday.PlanID != plan.ID {
		t.Fatalf("missing past day should use old plan, got %d want %d", yesterday.PlanID, plan.ID)
	}

	tomorrow, err := diet.FindDayByDate(ctx, testutil.Today().AddDays(1))
	if err != nil {
		t.Fatal(err)
	}
	if tomorrow.PlanID != updated.ID {
		t.Fatalf("missing future day should use new plan, got %d want %d", tomorrow.PlanID, updated.ID)
	}
}

func TestAllMealDays_andFindMealPlanDay(t *testing.T) {
	db := testutil.SetupTestDB(t)
	ctx := testutil.Ctx(db)
	plan := testutil.SeedPlan(t, db, "P")
	testutil.SeedDay(t, db, testutil.Today(), plan.ID)
	days, err := diet.AllMealDays(ctx)
	if err != nil || len(days) != 1 {
		t.Fatalf("days %+v err %v", days, err)
	}
	day, err := diet.FindDayByDate(ctx, testutil.Today())
	if err != nil || day.ID == 0 {
		t.Fatalf("day %+v err %v", day, err)
	}
}
