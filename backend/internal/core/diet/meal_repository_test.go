package diet_test

import (
	"strings"
	"testing"

	"be-simpletracker/internal/core/diet"
	"be-simpletracker/internal/core/diet/testutil"
	"be-simpletracker/internal/search"
)

func TestMealCreateAndMealByID(t *testing.T) {
	db := testutil.SetupTestDB(t)
	ctx := testutil.Ctx(db)
	food := testutil.SeedFood(t, db, "Yogurt", testutil.DefaultMacros())
	id, err := diet.MealCreate(ctx, &diet.Meal{
		Name:  "Breakfast",
		Items: []diet.MealItem{{FoodID: food.ID, Amount: 1}},
	})
	if err != nil {
		t.Fatal(err)
	}
	meal, err := diet.MealByID(ctx, id)
	if err != nil || meal.Name != "Breakfast" {
		t.Fatalf("meal %+v err %v", meal, err)
	}
}

func TestMealsAll_excludesIDs(t *testing.T) {
	db := testutil.SetupTestDB(t)
	ctx := testutil.Ctx(db)
	food := testutil.SeedFood(t, db, "Milk", testutil.DefaultMacros())
	a := testutil.SeedMeal(t, db, "A", food.ID, 1)
	testutil.SeedMeal(t, db, "B", food.ID, 1)
	meals, err := diet.MealsAll(ctx, []uint{a.ID})
	if err != nil || len(meals) != 1 || meals[0].Name != "B" {
		t.Fatalf("meals %+v err %v", meals, err)
	}
}

func TestSavedMealCRUD(t *testing.T) {
	db := testutil.SetupTestDB(t)
	ctx := testutil.Ctx(db)
	food := testutil.SeedFood(t, db, "Cheese", testutil.DefaultMacros())
	id, err := diet.SavedMealCreate(ctx, &diet.SavedMeal{
		Name:  "Snack Plate",
		Items: []diet.SavedMealItem{{FoodID: food.ID, Amount: 1}},
	})
	if err != nil {
		t.Fatal(err)
	}
	sm, err := diet.SavedMealByID(ctx, id)
	if err != nil || sm.Name != "Snack Plate" {
		t.Fatalf("sm %+v err %v", sm, err)
	}
	all, err := diet.SavedMealsSearch(ctx, search.Query{})
	if err != nil || len(all) != 1 {
		t.Fatalf("all %+v err %v", all, err)
	}
	if err := diet.SavedMealReplace(ctx, id, &diet.SavedMeal{
		Name:  "Updated Plate",
		Items: []diet.SavedMealItem{{FoodID: food.ID, Amount: 2}},
	}); err != nil {
		t.Fatal(err)
	}
	updated, err := diet.SavedMealByID(ctx, id)
	if err != nil || updated.Name != "Updated Plate" {
		t.Fatalf("updated %+v", updated)
	}
	if err := diet.SavedMealDelete(ctx, id); err != nil {
		t.Fatal(err)
	}
}

func TestDeleteSavedMeal_clearsUnloggedPlanned(t *testing.T) {
	db := testutil.SetupTestDB(t)
	ctx := testutil.Ctx(db)
	plan := testutil.SeedPlan(t, db, "P")
	day := testutil.SeedDay(t, db, testutil.Today(), plan.ID)
	food := testutil.SeedFood(t, db, "Ham", testutil.DefaultMacros())
	sm := testutil.SeedSavedMeal(t, db, "Ham Wrap", food.ID)
	meal := testutil.SeedMeal(t, db, "Wrap", food.ID, 1)
	testutil.SeedPlannedFromSaved(t, db, day.ID, meal.ID, sm.ID)
	if err := diet.DeleteSavedMeal(ctx, sm.ID); err != nil {
		t.Fatal(err)
	}
	count, err := diet.CountUnloggedPlannedBySavedMealID(ctx, sm.ID)
	if err != nil || count != 0 {
		t.Fatalf("count %d err %v", count, err)
	}
	var remaining diet.SavedMeal
	if err := db.First(&remaining, sm.ID).Error; err == nil {
		t.Fatal("saved meal should be deleted")
	}
}

func TestPlannedMealLifecycle(t *testing.T) {
	db := testutil.SetupTestDB(t)
	ctx := testutil.Ctx(db)
	plan := testutil.SeedPlan(t, db, "P")
	day := testutil.SeedDay(t, db, testutil.Today(), plan.ID)
	food := testutil.SeedFood(t, db, "Salad", testutil.DefaultMacros())
	m1 := testutil.SeedMeal(t, db, "Salad 1", food.ID, 1)
	m2 := testutil.SeedMeal(t, db, "Salad 2", food.ID, 1)
	pm1 := testutil.SeedPlannedMeal(t, db, day.ID, m1.ID, 0, false)
	pm2 := testutil.SeedPlannedMeal(t, db, day.ID, m2.ID, 1, false)
	next, err := diet.NextPlannedMealDisplayOrder(ctx, day.ID)
	if err != nil || next != 2 {
		t.Fatalf("next %d err %v", next, err)
	}
	if err := diet.PlannedMealReorder(ctx, day.ID, []uint{pm2.ID, pm1.ID}); err != nil {
		t.Fatal(err)
	}
	if err := diet.PlannedMealDelete(ctx, pm1.ID, day.ID); err != nil {
		t.Fatal(err)
	}
}

func TestPlannedMealReorder_mismatch(t *testing.T) {
	db := testutil.SetupTestDB(t)
	ctx := testutil.Ctx(db)
	plan := testutil.SeedPlan(t, db, "P")
	day := testutil.SeedDay(t, db, testutil.Today(), plan.ID)
	food := testutil.SeedFood(t, db, "Soup", testutil.DefaultMacros())
	m1 := testutil.SeedMeal(t, db, "Soup A", food.ID, 1)
	m2 := testutil.SeedMeal(t, db, "Soup B", food.ID, 1)
	pm1 := testutil.SeedPlannedMeal(t, db, day.ID, m1.ID, 0, false)
	pm2 := testutil.SeedPlannedMeal(t, db, day.ID, m2.ID, 1, false)
	err := diet.PlannedMealReorder(ctx, day.ID, []uint{pm1.ID, pm1.ID})
	if err == nil || !strings.Contains(err.Error(), "duplicate") {
		t.Fatalf("expected duplicate error, got %v", err)
	}
	err = diet.PlannedMealReorder(ctx, day.ID, []uint{pm1.ID, pm2.ID, pm1.ID})
	if err == nil || !strings.Contains(err.Error(), "mismatch") {
		t.Fatalf("expected mismatch error, got %v", err)
	}
}

func TestAddPlannedMealFromSavedMeal(t *testing.T) {
	db := testutil.SetupTestDB(t)
	ctx := testutil.Ctx(db)
	plan := testutil.SeedPlan(t, db, "P")
	testutil.SeedDay(t, db, testutil.Today(), plan.ID)
	food := testutil.SeedFood(t, db, "Turkey", testutil.DefaultMacros())
	sm := testutil.SeedSavedMeal(t, db, "Turkey Bowl", food.ID)
	meal := &diet.Meal{
		Name: sm.Name,
		Items: []diet.MealItem{{
			FoodID: food.ID,
			Amount: 1,
		}},
	}
	if err := diet.AddPlannedMealFromSavedMeal(ctx, testutil.Today(), sm.ID, meal, ""); err != nil {
		t.Fatal(err)
	}
	count, err := diet.CountUnloggedPlannedBySavedMealID(ctx, sm.ID)
	if err != nil || count != 1 {
		t.Fatalf("count %d err %v", count, err)
	}
}

func TestDeleteUnloggedPlannedBySavedMealID(t *testing.T) {
	db := testutil.SetupTestDB(t)
	ctx := testutil.Ctx(db)
	plan := testutil.SeedPlan(t, db, "P")
	day := testutil.SeedDay(t, db, testutil.Today(), plan.ID)
	food := testutil.SeedFood(t, db, "Bean", testutil.DefaultMacros())
	sm := testutil.SeedSavedMeal(t, db, "Bean Bowl", food.ID)
	meal := testutil.SeedMeal(t, db, "Beans", food.ID, 1)
	testutil.SeedPlannedFromSaved(t, db, day.ID, meal.ID, sm.ID)
	if err := diet.DeleteUnloggedPlannedBySavedMealID(ctx, sm.ID); err != nil {
		t.Fatal(err)
	}
	count, _ := diet.CountUnloggedPlannedBySavedMealID(ctx, sm.ID)
	if count != 0 {
		t.Fatalf("count %d", count)
	}
}

func TestFoodCreate(t *testing.T) {
	ctx := testutil.Ctx(testutil.SetupTestDB(t))
	f := &diet.Food{
		Name: "Direct", ServingType: "g", ServingAmount: 1, Calories: 1,
	}
	if err := diet.FoodCreate(ctx, f); err != nil {
		t.Fatal(err)
	}
}
