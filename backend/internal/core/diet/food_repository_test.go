package diet_test

import (
	"testing"

	"be-simpletracker/internal/core/diet"
	"be-simpletracker/internal/core/diet/testutil"
	"be-simpletracker/internal/search"
)

func TestEnrichFoodVariants_nilSafe(t *testing.T) {
	ctx := testutil.Ctx(testutil.SetupTestDB(t))
	diet.EnrichFoodVariants(ctx, nil)
}

func TestFoodsSearch_excludesQuickEntry(t *testing.T) {
	db := testutil.SetupTestDB(t)
	ctx := testutil.Ctx(db)
	f := testutil.DefaultMacros()
	f.QuickEntry = false
	testutil.SeedFood(t, db, "Chicken", f)
	q := testutil.DefaultMacros()
	q.QuickEntry = true
	testutil.SeedFood(t, db, "Quick Snack [ql-1]", q)

	foods, err := diet.FoodsSearch(ctx, search.Query{}, diet.FoodFilter{})
	if err != nil {
		t.Fatal(err)
	}
	if len(foods) != 1 || foods[0].Name != "Chicken" {
		t.Fatalf("got %+v", foods)
	}
}

func TestFoodCreateWithOptionalRelated_linksVariantGroup(t *testing.T) {
	db := testutil.SetupTestDB(t)
	ctx := testutil.Ctx(db)
	base := testutil.SeedFood(t, db, "Rice White", testutil.DefaultMacros())
	related := base.ID
	newFood := &diet.Food{
		Name:          "Rice Brown",
		ServingType:   "g",
		ServingAmount: 100,
		Calories:      110,
		Protein:       3,
	}
	if err := diet.FoodCreateWithOptionalRelated(ctx, newFood, &related); err != nil {
		t.Fatal(err)
	}
	if newFood.VariantGroupID == nil {
		t.Fatal("expected variant group")
	}
	diet.EnrichFoodVariants(ctx, newFood)
	if len(newFood.Variants) != 1 || newFood.Variants[0].ID != base.ID {
		t.Fatalf("variants %+v", newFood.Variants)
	}
}

func TestFoodCreateWithOptionalRelated_noRelated(t *testing.T) {
	ctx := testutil.Ctx(testutil.SetupTestDB(t))
	f := &diet.Food{
		Name:          "Oats",
		ServingType:   "g",
		ServingAmount: 40,
		Calories:      150,
	}
	if err := diet.FoodCreateWithOptionalRelated(ctx, f, nil); err != nil {
		t.Fatal(err)
	}
	if f.ID == 0 {
		t.Fatal("expected id")
	}
}

func TestFoodsSearch_variantSiblingsAndExclude(t *testing.T) {
	db := testutil.SetupTestDB(t)
	ctx := testutil.Ctx(db)
	a := testutil.SeedFood(t, db, "Bread A", testutil.DefaultMacros())
	gid := uint(7)
	if err := db.Model(&a).Update("variant_group_id", gid).Error; err != nil {
		t.Fatal(err)
	}
	b := testutil.SeedFood(t, db, "Bread B", testutil.DefaultMacros())
	if err := db.Model(&b).Update("variant_group_id", gid).Error; err != nil {
		t.Fatal(err)
	}
	rows, err := diet.FoodsSearch(ctx, search.Query{Exclude: []uint{a.ID}}, diet.FoodFilter{})
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 1 {
		t.Fatalf("got %d rows", len(rows))
	}
	if len(rows[0].Variants) != 1 {
		t.Fatalf("variants %+v", rows[0].Variants)
	}
}

func TestCompositeFoodCreateAndByID(t *testing.T) {
	db := testutil.SetupTestDB(t)
	ctx := testutil.Ctx(db)
	f := testutil.SeedFood(t, db, "Egg", testutil.DefaultMacros())
	cf := &diet.CompositeFood{
		Name: "Scramble",
		Items: []diet.CompositeFoodItem{{
			FoodID: f.ID,
			Amount: 2,
		}},
	}
	id, err := diet.CompositeFoodCreate(ctx, cf)
	if err != nil {
		t.Fatal(err)
	}
	all, err := diet.CompositeFoodsSearch(ctx, search.Query{}, diet.FoodFilter{})
	if err != nil || len(all) != 1 {
		t.Fatalf("all %+v err %v", all, err)
	}
	loaded, err := diet.CompositeFoodByID(ctx, id)
	if err != nil || loaded.Name != "Scramble" {
		t.Fatalf("loaded %+v err %v", loaded, err)
	}
}

func TestUpdatePlanMacros(t *testing.T) {
	db := testutil.SetupTestDB(t)
	ctx := testutil.Ctx(db)
	p := testutil.SeedPlan(t, db, "Cut")
	updated, err := diet.UpdatePlanMacros(ctx, p.ID, diet.PlanMacros{Calories: 1800, Protein: 140, Fiber: 25, Carbs: 150, Fat: 55})
	if err != nil {
		t.Fatal(err)
	}
	if updated.Calories != 1800 || updated.Protein != 140 {
		t.Fatalf("got %+v", updated)
	}
}

func TestUpdatePlanMacros_notFound(t *testing.T) {
	ctx := testutil.Ctx(testutil.SetupTestDB(t))
	_, err := diet.UpdatePlanMacros(ctx, 9999, diet.PlanMacros{Calories: 1, Protein: 1, Fiber: 1, Carbs: 1, Fat: 1})
	if err == nil {
		t.Fatal("expected error")
	}
}
