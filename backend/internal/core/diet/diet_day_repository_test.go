package diet_test

import (
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"be-simpletracker/internal/api/query"
	"be-simpletracker/internal/core/diet"
	"be-simpletracker/internal/core/diet/testutil"
	"be-simpletracker/internal/userday"

	"gorm.io/gorm"
)

func TestDayMealPlanToday_createsDayWithDefaultPlan(t *testing.T) {
	ctx := testutil.Ctx(testutil.SetupTestDB(t))
	day, err := diet.DayMealPlanToday(ctx, 0)
	if err != nil {
		t.Fatal(err)
	}
	if day.ID == 0 || day.Plan.ID == 0 {
		t.Fatalf("day %+v", day)
	}
}

func TestDayByID_andCalculateTotals(t *testing.T) {
	db := testutil.SetupTestDB(t)
	ctx := testutil.Ctx(db)
	plan := testutil.SeedPlan(t, db, "Bulk")
	day := testutil.SeedDay(t, db, testutil.Today(), plan.ID)
	food := testutil.SeedFood(t, db, "Steak", diet.Food{
		ServingType: "g", ServingAmount: 100,
		Calories: 250, Protein: 26, Fiber: 0, Carbs: 0, Fat: 15,
	})
	meal := testutil.SeedMeal(t, db, "Dinner", food.ID, 2)
	testutil.SeedDayLog(t, db, day.ID, meal.ID)

	loaded, err := diet.DayByID(ctx, int(day.ID))
	if err != nil {
		t.Fatal(err)
	}
	if len(loaded.Logs) != 1 {
		t.Fatalf("logs %+v", loaded.Logs)
	}
	tot := diet.CalculateTotals(ctx, day.ID)
	if tot.Calories != 500 || tot.Protein != 52 {
		t.Fatalf("totals %+v", tot)
	}
}

func TestGoalsToday_returnsPlanForToday(t *testing.T) {
	db := testutil.SetupTestDB(t)
	ctx := testutil.Ctx(db)
	plan := testutil.SeedPlan(t, db, "Maintain")
	testutil.SeedDay(t, db, testutil.Today(), plan.ID)
	got, err := diet.GoalsToday(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if got.Name != "Maintain" {
		t.Fatalf("got %+v", got)
	}
}

func TestFindDayByDate_createsIfMissing(t *testing.T) {
	ctx := testutil.Ctx(testutil.SetupTestDB(t))
	day, err := diet.FindDayByDate(ctx, testutil.Today())
	if err != nil || day == nil || day.ID == 0 {
		t.Fatalf("day %+v err %v", day, err)
	}
}

func TestDaysByDateRange_andDayByIDGeneric(t *testing.T) {
	db := testutil.SetupTestDB(t)
	ctx := testutil.Ctx(db)
	plan := testutil.SeedPlan(t, db, "P")
	today := testutil.Today()
	testutil.SeedDay(t, db, today, plan.ID)
	testutil.SeedDay(t, db, today.AddDate(0, 0, -1), plan.ID)
	days, err := diet.DaysByDateRange(ctx, today.AddDate(0, 0, -2), today)
	if err != nil || len(days) < 2 {
		t.Fatalf("days %+v err %v", days, err)
	}
	var firstID uint
	if err := db.Model(&diet.DietDay{}).Order("id ASC").Limit(1).Pluck("id", &firstID).Error; err != nil {
		t.Fatal(err)
	}
	generic, err := diet.DayByIDGeneric(ctx, firstID)
	if err != nil || generic.ID != firstID {
		t.Fatalf("generic %+v err %v", generic, err)
	}
}

func TestCountPlannedMealsPerCalendarDay(t *testing.T) {
	db := testutil.SetupTestDB(t)
	ctx := testutil.Ctx(db)
	plan := testutil.SeedPlan(t, db, "P")
	today := testutil.Today()
	day := testutil.SeedDay(t, db, today, plan.ID)
	food := testutil.SeedFood(t, db, "Apple", testutil.DefaultMacros())
	m1 := testutil.SeedMeal(t, db, "Lunch", food.ID, 1)
	m2 := testutil.SeedMeal(t, db, "Snack", food.ID, 1)
	testutil.SeedPlannedMeal(t, db, day.ID, m1.ID, 0, false)
	testutil.SeedPlannedMeal(t, db, day.ID, m2.ID, 1, true)
	start := time.Date(today.Year(), today.Month(), today.Day(), 0, 0, 0, 0, today.Location())
	end := start
	unlogged, all, err := diet.CountPlannedMealsPerCalendarDay(ctx, start, end)
	if err != nil {
		t.Fatal(err)
	}
	k := start.Format("2006-01-02")
	if unlogged[k] != 1 || all[k] != 2 {
		t.Fatalf("unlogged %+v all %+v", unlogged, all)
	}
}

func TestSetPlannedMealSkipped(t *testing.T) {
	db := testutil.SetupTestDB(t)
	ctx := testutil.Ctx(db)
	plan := testutil.SeedPlan(t, db, "P")
	today := testutil.Today()
	day := testutil.SeedDay(t, db, today, plan.ID)
	food := testutil.SeedFood(t, db, "Apple", testutil.DefaultMacros())
	lunch := testutil.SeedPlannedMeal(t, db, day.ID, testutil.SeedMeal(t, db, "Lunch", food.ID, 1).ID, 0, false)
	testutil.SeedPlannedMeal(t, db, day.ID, testutil.SeedMeal(t, db, "Snack", food.ID, 1).ID, 1, false)

	if err := diet.SetPlannedMealSkipped(ctx, 0, lunch.ID, true); err != nil {
		t.Fatal(err)
	}
	got, err := diet.DayMealPlanToday(ctx, 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(got.PlannedMeals) != 2 || !got.PlannedMeals[0].Skipped || got.PlannedMeals[1].Skipped {
		t.Fatalf("planned %+v", got.PlannedMeals)
	}
	start := time.Date(today.Year(), today.Month(), today.Day(), 0, 0, 0, 0, today.Location())
	unlogged, all, err := diet.CountPlannedMealsPerCalendarDay(ctx, start, start)
	if err != nil {
		t.Fatal(err)
	}
	if k := start.Format("2006-01-02"); unlogged[k] != 1 || all[k] != 2 {
		t.Fatalf("unlogged %+v all %+v", unlogged, all)
	}

	if err := diet.SetPlannedMealSkipped(ctx, 0, lunch.ID, false); err != nil {
		t.Fatal(err)
	}
	got, err = diet.DayMealPlanToday(ctx, 0)
	if err != nil {
		t.Fatal(err)
	}
	if got.PlannedMeals[0].Skipped {
		t.Fatal("still skipped after unskip")
	}

	if err := diet.SetPlannedMealSkipped(ctx, 0, lunch.ID, true); err != nil {
		t.Fatal(err)
	}
	if err := diet.LogPlannedMeal(ctx, day.ID, lunch.MealID); err != nil {
		t.Fatal(err)
	}
	var after diet.PlannedMeal
	if err := db.First(&after, lunch.ID).Error; err != nil {
		t.Fatal(err)
	}
	if !after.Logged || after.Skipped {
		t.Fatalf("logging a skipped meal should clear skipped: %+v", after)
	}
}

func TestAllMealDays(t *testing.T) {
	db := testutil.SetupTestDB(t)
	ctx := testutil.Ctx(db)
	plan := testutil.SeedPlan(t, db, "P")
	testutil.SeedDay(t, db, testutil.Today(), plan.ID)
	days, err := diet.AllMealDays(ctx)
	if err != nil || len(days) != 1 {
		t.Fatalf("days %+v err %v", days, err)
	}
}

func TestCreateDayMeal_andDayLogExists(t *testing.T) {
	db := testutil.SetupTestDB(t)
	ctx := testutil.Ctx(db)
	plan := testutil.SeedPlan(t, db, "P")
	day := testutil.SeedDay(t, db, testutil.Today(), plan.ID)
	food := testutil.SeedFood(t, db, "Banana", testutil.DefaultMacros())
	meal := testutil.SeedMeal(t, db, "B", food.ID, 1)
	if err := diet.CreateDayMeal(ctx, &diet.DayLog{DayID: day.ID, MealID: meal.ID}); err != nil {
		t.Fatal(err)
	}
	ok, err := diet.DayLogExists(ctx, day.ID, meal.ID)
	if err != nil || !ok {
		t.Fatalf("exists %v err %v", ok, err)
	}
}

func TestDeleteLoggedMeal_andUpdateDayLogMeal(t *testing.T) {
	db := testutil.SetupTestDB(t)
	ctx := testutil.Ctx(db)
	plan := testutil.SeedPlan(t, db, "P")
	day := testutil.SeedDay(t, db, testutil.Today(), plan.ID)
	food := testutil.SeedFood(t, db, "Tofu", testutil.DefaultMacros())
	oldMeal := testutil.SeedMeal(t, db, "Old", food.ID, 1)
	newMeal := testutil.SeedMeal(t, db, "New", food.ID, 1)
	testutil.SeedDayLog(t, db, day.ID, oldMeal.ID)
	if err := diet.UpdateDayLogMeal(ctx, day.ID, oldMeal.ID, newMeal.ID); err != nil {
		t.Fatal(err)
	}
	ok, _ := diet.DayLogExists(ctx, day.ID, newMeal.ID)
	if !ok {
		t.Fatal("expected new meal logged")
	}
	if err := diet.DeleteLoggedMeal(ctx, day.ID, newMeal.ID); err != nil {
		t.Fatal(err)
	}
	ok, _ = diet.DayLogExists(ctx, day.ID, newMeal.ID)
	if ok {
		t.Fatal("expected deleted")
	}
}

func TestLogEditedPlannedMeal_linksAndUnlogRestores(t *testing.T) {
	db := testutil.SetupTestDB(t)
	ctx := testutil.Ctx(db)
	plan := testutil.SeedPlan(t, db, "P")
	day := testutil.SeedDay(t, db, testutil.Today(), plan.ID)
	food := testutil.SeedFood(t, db, "Pasta", testutil.DefaultMacros())
	meal := testutil.SeedMeal(t, db, "Dinner", food.ID, 1)
	edited := testutil.SeedMeal(t, db, "Dinner", food.ID, 2)
	pm := testutil.SeedPlannedMeal(t, db, day.ID, meal.ID, 0, false)

	if err := diet.LogEditedPlannedMeal(ctx, day.ID, meal.ID, edited.ID); err != nil {
		t.Fatal(err)
	}
	var reloaded diet.PlannedMeal
	if err := db.First(&reloaded, pm.ID).Error; err != nil || !reloaded.Logged {
		t.Fatalf("planned meal should be logged: %+v", reloaded)
	}
	var log diet.DayLog
	db.Where("day_id = ? AND meal_id = ?", day.ID, edited.ID).First(&log)
	if log.PlannedMealID == nil || *log.PlannedMealID != pm.ID {
		t.Fatalf("log should point at planned meal %d: %+v", pm.ID, log.PlannedMealID)
	}

	if err := diet.DeleteLoggedMeal(ctx, day.ID, edited.ID); err != nil {
		t.Fatal(err)
	}
	var back diet.PlannedMeal
	db.First(&back, pm.ID)
	if back.Logged {
		t.Fatal("un-logging a changed copy should put the planned meal back")
	}

	if err := diet.LogEditedPlannedMeal(ctx, day.ID, meal.ID+999, edited.ID); !errors.Is(err, gorm.ErrRecordNotFound) {
		t.Fatalf("want ErrRecordNotFound, got %v", err)
	}
	ok, _ := diet.DayLogExists(ctx, day.ID, edited.ID)
	if ok {
		t.Fatal("a refused log must not leave a day log")
	}
}

func TestLogPlannedMeal_linksLog(t *testing.T) {
	db := testutil.SetupTestDB(t)
	ctx := testutil.Ctx(db)
	plan := testutil.SeedPlan(t, db, "P")
	day := testutil.SeedDay(t, db, testutil.Today(), plan.ID)
	food := testutil.SeedFood(t, db, "Pasta", testutil.DefaultMacros())
	meal := testutil.SeedMeal(t, db, "Dinner", food.ID, 1)
	pm := testutil.SeedPlannedMeal(t, db, day.ID, meal.ID, 0, false)
	if err := diet.LogPlannedMeal(ctx, day.ID, meal.ID); err != nil {
		t.Fatal(err)
	}
	d, err := diet.DayByID(ctx, int(day.ID))
	if err != nil {
		t.Fatal(err)
	}
	if len(d.Logs) != 1 || d.Logs[0].PlannedMealID == nil || *d.Logs[0].PlannedMealID != pm.ID {
		t.Fatalf("day logs %+v", d.Logs)
	}
}

func TestQuickLogMeal_createsLog(t *testing.T) {
	ctx := testutil.Ctx(testutil.SetupTestDB(t))
	dayID, err := diet.QuickLogMeal(ctx, diet.QuickLogParams{
		DisplayName: "Protein Shake",
		FoodRowName: "Protein Shake [ql-99]",
		Calories:    200,
		Protein:     30,
	})
	if err != nil || dayID == 0 {
		t.Fatalf("dayID %d err %v", dayID, err)
	}
	tot := diet.CalculateTotals(ctx, dayID)
	if tot.Calories != 200 {
		t.Fatalf("totals %+v", tot)
	}
}

func TestQuickLogMeal_replaceExistingLog(t *testing.T) {
	db := testutil.SetupTestDB(t)
	ctx := testutil.Ctx(db)
	plan := testutil.SeedPlan(t, db, "P")
	day := testutil.SeedDay(t, db, testutil.Today(), plan.ID)
	food := testutil.SeedFood(t, db, "Bar", testutil.DefaultMacros())
	oldMeal := testutil.SeedMeal(t, db, "Old Bar", food.ID, 1)
	testutil.SeedDayLog(t, db, day.ID, oldMeal.ID)
	_, err := diet.QuickLogMeal(ctx, diet.QuickLogParams{
		DisplayName:   "New Bar",
		FoodRowName:   "New Bar [ql-1]",
		Calories:      150,
		ReplaceMealID: oldMeal.ID,
		Offset:        0,
	})
	if err != nil {
		t.Fatal(err)
	}
	ok, _ := diet.DayLogExists(ctx, day.ID, oldMeal.ID)
	if ok {
		t.Fatal("old meal should be replaced")
	}
}

func TestQuickLogMeal_replaceInvalid(t *testing.T) {
	db := testutil.SetupTestDB(t)
	ctx := testutil.Ctx(db)
	_, err := diet.QuickLogMeal(ctx, diet.QuickLogParams{
		DisplayName:   "X",
		FoodRowName:   "X [ql-1]",
		ReplaceMealID: 9999,
	})
	if err == nil || !strings.Contains(err.Error(), "replace_meal_id") {
		t.Fatalf("expected replace error, got %v", err)
	}
	// The edit is one DB transaction: the failed replace leaves no new food, meal or log behind.
	for _, m := range []any{&diet.Food{}, &diet.Meal{}, &diet.DayLog{}} {
		var n int64
		db.Unscoped().Model(m).Count(&n)
		if n != 0 {
			t.Fatalf("%T rows after failed replace = %d, want 0", m, n)
		}
	}
}

// A failed replace keeps the original log: the edit cannot lose the meal.
func TestQuickLogMeal_replaceFailureKeepsOriginal(t *testing.T) {
	db := testutil.SetupTestDB(t)
	ctx := testutil.Ctx(db)
	plan := testutil.SeedPlan(t, db, "P")
	day := testutil.SeedDay(t, db, testutil.Today(), plan.ID)
	food := testutil.SeedFood(t, db, "Bar", testutil.DefaultMacros())
	oldMeal := testutil.SeedMeal(t, db, "Old Bar", food.ID, 1)
	testutil.SeedDayLog(t, db, day.ID, oldMeal.ID)
	// Wrong day (tomorrow): the replace target is not logged there, so the whole call rolls back.
	if _, err := diet.QuickLogMeal(ctx, diet.QuickLogParams{
		DisplayName:   "New Bar",
		FoodRowName:   "New Bar [ql-2]",
		ReplaceMealID: oldMeal.ID,
		Offset:        1,
	}); err == nil {
		t.Fatal("expected replace error")
	}
	if ok, _ := diet.DayLogExists(ctx, day.ID, oldMeal.ID); !ok {
		t.Fatal("original log should survive a failed replace")
	}
	var meals int64
	db.Model(&diet.Meal{}).Count(&meals)
	if meals != 1 {
		t.Fatalf("meals = %d, want 1 (no duplicate)", meals)
	}
}

func TestEditLoggedMeal(t *testing.T) {
	db := testutil.SetupTestDB(t)
	ctx := testutil.Ctx(db)
	plan := testutil.SeedPlan(t, db, "P")
	day := testutil.SeedDay(t, db, testutil.Today(), plan.ID)
	food := testutil.SeedFood(t, db, "Fish", testutil.DefaultMacros())
	oldMeal := testutil.SeedMeal(t, db, "Old Fish", food.ID, 1)
	testutil.SeedDayLog(t, db, day.ID, oldMeal.ID)
	newMeal := &diet.Meal{
		Name: "New Fish",
		Items: []diet.MealItem{{
			FoodID: food.ID,
			Amount: 2,
		}},
	}
	if err := diet.EditLoggedMeal(ctx, day.ID, oldMeal.ID, newMeal); err != nil {
		t.Fatal(err)
	}
	ok, _ := diet.DayLogExists(ctx, day.ID, oldMeal.ID)
	if ok {
		t.Fatal("old meal should be unlinked")
	}
	var live, items int64
	db.Model(&diet.Meal{}).Where("id = ?", oldMeal.ID).Count(&live)
	db.Model(&diet.MealItem{}).Where("meal_id = ?", oldMeal.ID).Count(&items)
	if live != 0 || items != 0 {
		t.Fatalf("old meal left behind: meals=%d items=%d", live, items)
	}
}

func TestEditLoggedMeal_keepsMealAPlannedMealUses(t *testing.T) {
	db := testutil.SetupTestDB(t)
	ctx := testutil.Ctx(db)
	plan := testutil.SeedPlan(t, db, "P")
	day := testutil.SeedDay(t, db, testutil.Today(), plan.ID)
	food := testutil.SeedFood(t, db, "Fish", testutil.DefaultMacros())
	oldMeal := testutil.SeedMeal(t, db, "Planned Fish", food.ID, 1)
	testutil.SeedPlannedMeal(t, db, day.ID, oldMeal.ID, 0, true)
	testutil.SeedDayLog(t, db, day.ID, oldMeal.ID)
	newMeal := &diet.Meal{Name: "New Fish", Items: []diet.MealItem{{FoodID: food.ID, Amount: 2}}}
	if err := diet.EditLoggedMeal(ctx, day.ID, oldMeal.ID, newMeal); err != nil {
		t.Fatal(err)
	}
	var live int64
	db.Model(&diet.Meal{}).Where("id = ?", oldMeal.ID).Count(&live)
	if live != 1 {
		t.Fatal("a meal a planned meal points at must stay")
	}
}

func TestPlansGetAll(t *testing.T) {
	db := testutil.SetupTestDB(t)
	ctx := testutil.Ctx(db)
	testutil.SeedPlan(t, db, "A")
	testutil.SeedPlan(t, db, "B")
	all, err := diet.PlansGetAll(ctx, query.Params{})
	if err != nil || len(all.Data) != 2 {
		t.Fatalf("all %+v err %v", all, err)
	}
	paged, err := diet.PlansGetAll(ctx, query.Params{Page: 1, PageSize: 1})
	if err != nil || paged.Pagination == nil || len(paged.Data) != 1 {
		t.Fatalf("paged %+v err %v", paged, err)
	}
	// Default order is newest first; the count ignores the page.
	if paged.Data[0].Name != "B" || paged.Pagination.Total != 2 || paged.Pagination.TotalPages != 2 || !paged.Pagination.HasNext {
		t.Fatalf("paged %+v pagination %+v", paged.Data, paged.Pagination)
	}
	filtered, err := diet.PlansGetAll(ctx, query.Params{Filters: map[string]string{"name": "A"}})
	if err != nil || len(filtered.Data) != 1 || filtered.Data[0].Name != "A" {
		t.Fatalf("filtered %+v err %v", filtered, err)
	}
}

func TestDayByIDGeneric_notFound(t *testing.T) {
	ctx := testutil.Ctx(testutil.SetupTestDB(t))
	_, err := diet.DayByIDGeneric(ctx, 9999)
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestCopyPlannedMeals_appendsInOrderWithOwnMeals(t *testing.T) {
	db := testutil.SetupTestDB(t)
	ctx := testutil.Ctx(db)
	plan := testutil.SeedPlan(t, db, "P")
	src := testutil.SeedDay(t, db, userday.ServerMidnight(0), plan.ID)
	dst := testutil.SeedDay(t, db, userday.ServerMidnight(-1), plan.ID)
	food := testutil.SeedFood(t, db, "Oats", diet.Food{ServingAmount: 1, Calories: 100})
	a := testutil.SeedMeal(t, db, "A", food.ID, 1)
	b := testutil.SeedMeal(t, db, "B", food.ID, 2)
	testutil.SeedPlannedMeal(t, db, src.ID, b.ID, 1, false)
	testutil.SeedPlannedMeal(t, db, src.ID, a.ID, 0, false)
	logged := testutil.SeedMeal(t, db, "Eaten", food.ID, 1)
	testutil.SeedPlannedMeal(t, db, src.ID, logged.ID, 2, true)
	existing := testutil.SeedMeal(t, db, "Existing", food.ID, 1)
	testutil.SeedPlannedMeal(t, db, dst.ID, existing.ID, 0, false)

	n, err := diet.CopyPlannedMeals(ctx, 0, []int{-1, 0, -1})
	if err != nil || n != 3 {
		t.Fatalf("n %d err %v", n, err)
	}
	var got []diet.PlannedMeal
	db.Where("day_id = ?", dst.ID).Order("display_order").Preload("Meal.Items").Find(&got)
	names := []string{}
	for _, p := range got {
		names = append(names, p.Meal.Name)
		if p.Meal.Name != "Existing" && (p.MealID == a.ID || p.MealID == b.ID) {
			t.Fatalf("copy shares the source meal row")
		}
	}
	if strings.Join(names, ",") != "Existing,A,B,Eaten" {
		t.Fatalf("got %v", names)
	}
	if got[2].Meal.Items[0].Amount != 2 {
		t.Fatalf("items not copied: %+v", got[2].Meal.Items)
	}
	if got[3].Logged || got[3].MealID == logged.ID {
		t.Fatalf("logged meal copied as logged or sharing its row: %+v", got[3])
	}
	var srcCount int64
	db.Model(&diet.PlannedMeal{}).Where("day_id = ?", src.ID).Count(&srcCount)
	if srcCount != 3 {
		t.Fatalf("source changed: %d", srcCount)
	}
}

func TestLogPlannedMeal_pastDayIdempotent(t *testing.T) {
	db := testutil.SetupTestDB(t)
	ctx := testutil.Ctx(db)
	plan := testutil.SeedPlan(t, db, "P")
	yesterday := testutil.SeedDay(t, db, testutil.Today().AddDate(0, 0, -1), plan.ID)
	food := testutil.SeedFood(t, db, "Rice", testutil.DefaultMacros())
	meal := testutil.SeedMeal(t, db, "Lunch", food.ID, 1)
	testutil.SeedPlannedMeal(t, db, yesterday.ID, meal.ID, 0, false)

	for i := 0; i < 2; i++ { // second call is a replay
		if err := diet.LogPlannedMeal(ctx, yesterday.ID, meal.ID); err != nil {
			t.Fatalf("call %d: %v", i, err)
		}
	}
	var n int64
	db.Model(&diet.DayLog{}).Where("day_id = ? AND meal_id = ?", yesterday.ID, meal.ID).Count(&n)
	if n != 1 {
		t.Fatalf("want 1 day log, got %d", n)
	}
	var pm diet.PlannedMeal
	db.Where("day_id = ?", yesterday.ID).First(&pm)
	if !pm.Logged {
		t.Fatal("planned meal should be marked logged")
	}
	if err := diet.LogPlannedMeal(ctx, yesterday.ID, meal.ID+999); !errors.Is(err, gorm.ErrRecordNotFound) {
		t.Fatalf("want ErrRecordNotFound, got %v", err)
	}
}

func TestDeleteLoggedMeal_idempotent(t *testing.T) {
	db := testutil.SetupTestDB(t)
	ctx := testutil.Ctx(db)
	plan := testutil.SeedPlan(t, db, "P")
	day := testutil.SeedDay(t, db, testutil.Today(), plan.ID)
	food := testutil.SeedFood(t, db, "Egg", testutil.DefaultMacros())
	meal := testutil.SeedMeal(t, db, "Eggs", food.ID, 1)
	testutil.SeedDayLog(t, db, day.ID, meal.ID)
	for i := 0; i < 2; i++ {
		if err := diet.DeleteLoggedMeal(ctx, day.ID, meal.ID); err != nil {
			t.Fatalf("call %d: %v", i, err)
		}
	}
}

func TestQuickLogMeal_clientIDIdempotent(t *testing.T) {
	db := testutil.SetupTestDB(t)
	ctx := testutil.Ctx(db)
	plan := testutil.SeedPlan(t, db, "P")
	testutil.SeedDay(t, db, testutil.Today(), plan.ID)
	cid := "11111111-1111-4111-8111-111111111111"
	for i := 0; i < 2; i++ {
		if _, err := diet.QuickLogMeal(ctx, diet.QuickLogParams{
			DisplayName: "Bar", FoodRowName: fmt.Sprintf("Bar [ql-%d]", i), Calories: 200, ClientID: cid,
		}); err != nil {
			t.Fatal(err)
		}
	}
	var n int64
	db.Model(&diet.DayLog{}).Count(&n)
	if n != 1 {
		t.Fatalf("want 1 day log after replay, got %d", n)
	}
}

// A replay of from-saved after its planned meal was deleted is still a replay (the unique index
// on client_id covers soft-deleted rows).
func TestAddPlannedMealFromSavedMeal_replayAfterDelete(t *testing.T) {
	db := testutil.SetupTestDB(t)
	ctx := testutil.Ctx(db)
	plan := testutil.SeedPlan(t, db, "P")
	testutil.SeedDay(t, db, testutil.Today(), plan.ID)
	food := testutil.SeedFood(t, db, "Oats", testutil.DefaultMacros())
	saved := testutil.SeedSavedMeal(t, db, "Breakfast", food.ID)
	cid := "44444444-4444-4444-8444-444444444444"
	add := func() error {
		meal := diet.Meal{Name: saved.Name, Items: []diet.MealItem{{FoodID: food.ID, Amount: 1}}}
		return diet.AddPlannedMealFromSavedMeal(ctx, 0, saved.ID, &meal, cid)
	}
	if err := add(); err != nil {
		t.Fatal(err)
	}
	if err := db.Where("client_id = ?", cid).Delete(&diet.PlannedMeal{}).Error; err != nil {
		t.Fatal(err)
	}
	if err := add(); err != nil {
		t.Fatal(err)
	}
	var n int64
	db.Unscoped().Model(&diet.PlannedMeal{}).Where("client_id = ?", cid).Count(&n)
	if n != 1 {
		t.Fatalf("replay after delete created a new planned meal: %d rows", n)
	}
}

func TestUpdatePlannedMealItems(t *testing.T) {
	db := testutil.SetupTestDB(t)
	ctx := testutil.Ctx(db)
	plan := testutil.SeedPlan(t, db, "P")
	day := testutil.SeedDay(t, db, testutil.Today(), plan.ID)
	other := testutil.SeedDay(t, db, testutil.Today().AddDate(0, 0, 1), plan.ID)
	rice := testutil.SeedFood(t, db, "Rice", testutil.DefaultMacros())
	egg := testutil.SeedFood(t, db, "Egg", testutil.DefaultMacros())
	saved := testutil.SeedSavedMeal(t, db, "Lunch", rice.ID)
	meal := testutil.SeedMeal(t, db, "Lunch", rice.ID, 1)
	pm := testutil.SeedPlannedFromSaved(t, db, day.ID, meal.ID, saved.ID)
	otherMeal := testutil.SeedMeal(t, db, "Lunch", rice.ID, 1)
	otherPM := testutil.SeedPlannedFromSaved(t, db, other.ID, otherMeal.ID, saved.ID)

	got, err := diet.UpdatePlannedMealItems(ctx, pm.ID, "", []diet.MealItem{
		{FoodID: rice.ID, Amount: 2}, {FoodID: egg.ID, Amount: 3},
	})
	if err != nil {
		t.Fatal(err)
	}
	if got.MealID == meal.ID {
		t.Fatal("planned meal should point at a new meal row")
	}
	updated, err := diet.MealByID(ctx, got.MealID)
	if err != nil {
		t.Fatal(err)
	}
	if updated.Name != "Lunch" || len(updated.Items) != 2 || updated.Items[0].Amount != 2 {
		t.Fatalf("updated meal %+v", updated)
	}
	var live int64
	db.Model(&diet.Meal{}).Where("id = ?", meal.ID).Count(&live)
	if live != 0 {
		t.Fatal("the old meal row should be gone")
	}

	var o diet.PlannedMeal
	db.First(&o, otherPM.ID)
	if o.MealID != otherMeal.ID {
		t.Fatal("another day's planned meal changed")
	}
	sm, err := diet.SavedMealByID(ctx, saved.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(sm.Items) != 1 {
		t.Fatalf("saved meal changed: %+v", sm.Items)
	}

	if _, err := diet.UpdatePlannedMealItems(ctx, pm.ID, "Big lunch", []diet.MealItem{{FoodID: rice.ID, Amount: 1}}); err != nil {
		t.Fatal(err)
	}
	var again diet.PlannedMeal
	db.First(&again, pm.ID)
	renamed, _ := diet.MealByID(ctx, again.MealID)
	if renamed.Name != "Big lunch" {
		t.Fatalf("name %q", renamed.Name)
	}
}

func TestUpdatePlannedMealItems_refused(t *testing.T) {
	db := testutil.SetupTestDB(t)
	ctx := testutil.Ctx(db)
	plan := testutil.SeedPlan(t, db, "P")
	day := testutil.SeedDay(t, db, testutil.Today(), plan.ID)
	rice := testutil.SeedFood(t, db, "Rice", testutil.DefaultMacros())
	meal := testutil.SeedMeal(t, db, "Lunch", rice.ID, 1)
	logged := testutil.SeedPlannedMeal(t, db, day.ID, meal.ID, 0, true)
	items := []diet.MealItem{{FoodID: rice.ID, Amount: 2}}

	if _, err := diet.UpdatePlannedMealItems(ctx, logged.ID, "", items); !errors.Is(err, diet.ErrPlannedMealLogged) {
		t.Fatalf("logged: want ErrPlannedMealLogged, got %v", err)
	}
	if _, err := diet.UpdatePlannedMealItems(ctx, logged.ID+999, "", items); !errors.Is(err, gorm.ErrRecordNotFound) {
		t.Fatalf("missing: want ErrRecordNotFound, got %v", err)
	}
	if _, err := diet.UpdatePlannedMealItems(ctx, logged.ID, "", []diet.MealItem{{FoodID: 999999, Amount: 1}}); err == nil {
		t.Fatal("unknown food should fail")
	}
}
