package diet_test

import (
	"errors"
	"strings"
	"testing"

	"be-simpletracker/internal/clock"
	"be-simpletracker/internal/core/diet"
	"be-simpletracker/internal/core/diet/testutil"
	"be-simpletracker/internal/search"

	"gorm.io/gorm"
)

type copyFixture struct {
	db   *gorm.DB
	plan diet.Plan
	food diet.Food
}

func newCopyFixture(t *testing.T) copyFixture {
	db := testutil.SetupTestDB(t)
	return copyFixture{
		db:   db,
		plan: testutil.SeedPlan(t, db, "P"),
		food: testutil.SeedFood(t, db, "Oats", diet.Food{Calories: 100}),
	}
}

// day seeds the day at offset with unlogged planned meals named in order.
func (f copyFixture) day(t *testing.T, offset int, names ...string) diet.DietDay {
	t.Helper()
	d := testutil.SeedDay(t, f.db, clock.ZerodTime(offset), f.plan.ID)
	for i, n := range names {
		m := testutil.SeedMeal(t, f.db, n, f.food.ID, 1)
		testutil.SeedPlannedMeal(t, f.db, d.ID, m.ID, i, false)
	}
	return d
}

func (f copyFixture) names(t *testing.T, dayID uint) string {
	t.Helper()
	var got []diet.PlannedMeal
	if err := f.db.Where("day_id = ? AND logged = ?", dayID, false).Order("display_order, id").Preload("Meal").Find(&got).Error; err != nil {
		t.Fatal(err)
	}
	out := []string{}
	for _, p := range got {
		out = append(out, p.Meal.Name)
	}
	return strings.Join(out, ",")
}

func (f copyFixture) dayAt(t *testing.T, offset int) diet.DietDay {
	t.Helper()
	var d diet.DietDay
	start := clock.ZerodTime(offset)
	if err := f.db.Where("date >= ? AND date < ?", start, start.AddDate(0, 0, 1)).First(&d).Error; err != nil {
		t.Fatal(err)
	}
	return d
}

func TestCopyPlannedPairs_skipKeepsPlannedDays(t *testing.T) {
	f := newCopyFixture(t)
	ctx := testutil.Ctx(f.db)
	f.day(t, 7, "A", "B")
	f.day(t, 6, "C")
	kept := f.day(t, -1, "Mine")

	res, err := diet.CopyPlannedPairs(ctx, []diet.CopyPair{{From: 7, To: 0}, {From: 6, To: -1}, {From: 5, To: -2}}, diet.CopySkip)
	if err != nil {
		t.Fatal(err)
	}
	if got := f.names(t, f.dayAt(t, 0).ID); got != "A,B" {
		t.Fatalf("target = %q", got)
	}
	if got := f.names(t, kept.ID); got != "Mine" {
		t.Fatalf("skip touched a planned day: %q", got)
	}
	if res.FilledDays != 1 || res.SkippedDays != 1 || len(res.CreatedIDs) != 2 || len(res.ReplacedIDs) != 0 {
		t.Fatalf("result %+v", res)
	}
}

func TestCopyPlannedPairs_replaceAndUndo(t *testing.T) {
	f := newCopyFixture(t)
	ctx := testutil.Ctx(f.db)
	f.day(t, 7, "A", "B")
	target := f.day(t, 0, "Old")

	res, err := diet.CopyPlannedPairs(ctx, []diet.CopyPair{{From: 7, To: 0}}, diet.CopyReplace)
	if err != nil {
		t.Fatal(err)
	}
	if got := f.names(t, target.ID); got != "A,B" {
		t.Fatalf("after replace = %q", got)
	}
	if len(res.ReplacedIDs) != 1 {
		t.Fatalf("replaced %v", res.ReplacedIDs)
	}

	if err := diet.UndoPlannedCopy(ctx, res.CreatedIDs, res.ReplacedIDs); err != nil {
		t.Fatal(err)
	}
	if got := f.names(t, target.ID); got != "Old" {
		t.Fatalf("after undo = %q", got)
	}
}

// logged seeds a logged planned meal on day d at display order i.
func (f copyFixture) logged(t *testing.T, d diet.DietDay, name string, i int) diet.PlannedMeal {
	t.Helper()
	m := testutil.SeedMeal(t, f.db, name, f.food.ID, 1)
	return testutil.SeedPlannedMeal(t, f.db, d.ID, m.ID, i, true)
}

func TestCopyPlannedPairs_copiesLoggedMealsUnlogged(t *testing.T) {
	f := newCopyFixture(t)
	ctx := testutil.Ctx(f.db)
	src := f.day(t, 7, "B")
	f.logged(t, src, "A", -1)
	f.logged(t, src, "C", 1)
	eatenOnly := testutil.SeedDay(t, f.db, clock.ZerodTime(6), f.plan.ID)
	f.logged(t, eatenOnly, "D", 0)

	res, err := diet.CopyPlannedPairs(ctx, []diet.CopyPair{{From: 7, To: 0}, {From: 6, To: -1}}, diet.CopySkip)
	if err != nil {
		t.Fatal(err)
	}
	if got := f.names(t, f.dayAt(t, 0).ID); got != "A,B,C" {
		t.Fatalf("target = %q", got)
	}
	if got := f.names(t, f.dayAt(t, -1).ID); got != "D" {
		t.Fatalf("fully logged source copied %q", got)
	}
	if res.FilledDays != 2 || len(res.CreatedIDs) != 4 {
		t.Fatalf("result %+v", res)
	}
	var srcLogged int64
	f.db.Model(&diet.PlannedMeal{}).Where("day_id = ? AND logged = ?", src.ID, true).Count(&srcLogged)
	if srcLogged != 2 {
		t.Fatalf("source logged rows = %d, want 2", srcLogged)
	}
}

func TestCopyPlannedPairs_targetLoggedMealsStay(t *testing.T) {
	f := newCopyFixture(t)
	ctx := testutil.Ctx(f.db)
	f.day(t, 7, "A")
	onlyEaten := testutil.SeedDay(t, f.db, clock.ZerodTime(0), f.plan.ID)
	f.logged(t, onlyEaten, "Eaten", 0)
	mixed := f.day(t, -1, "Old")
	f.logged(t, mixed, "Lunch", 1)

	res, err := diet.CopyPlannedPairs(ctx, []diet.CopyPair{{From: 7, To: 0}, {From: 7, To: -1}}, diet.CopyReplace)
	if err != nil {
		t.Fatal(err)
	}
	if got := f.names(t, onlyEaten.ID); got != "A" {
		t.Fatalf("day with only logged meals = %q", got)
	}
	if got := f.names(t, mixed.ID); got != "A" {
		t.Fatalf("replaced day = %q", got)
	}
	if len(res.ReplacedIDs) != 1 {
		t.Fatalf("replaced %v, want only the unlogged Old", res.ReplacedIDs)
	}
	var loggedLeft int64
	f.db.Model(&diet.PlannedMeal{}).Where("day_id IN ? AND logged = ?", []uint{onlyEaten.ID, mixed.ID}, true).Count(&loggedLeft)
	if loggedLeft != 2 {
		t.Fatalf("logged planned meals left = %d, want 2", loggedLeft)
	}
}

func TestCopyPlannedPairs_readsSourcesBeforeWriting(t *testing.T) {
	f := newCopyFixture(t)
	ctx := testutil.Ctx(f.db)
	f.day(t, 2, "A")
	f.day(t, 1, "B")

	if _, err := diet.CopyPlannedPairs(ctx, []diet.CopyPair{{From: 2, To: 1}, {From: 1, To: 0}}, diet.CopyReplace); err != nil {
		t.Fatal(err)
	}
	if got := f.names(t, f.dayAt(t, 0).ID); got != "B" {
		t.Fatalf("chained copy saw a written day: %q", got)
	}
}

func TestCopyPlannedPairs_rejectsBadRequests(t *testing.T) {
	ctx := testutil.Ctx(testutil.SetupTestDB(t))
	tooMany := make([]diet.CopyPair, diet.MaxCopyPairs+1)
	for i := range tooMany {
		tooMany[i] = diet.CopyPair{From: 1000, To: -i}
	}
	cases := map[string]struct {
		pairs []diet.CopyPair
		mode  diet.CopyMode
	}{
		"no pairs":   {nil, diet.CopySkip},
		"bad mode":   {[]diet.CopyPair{{From: 1, To: 0}}, "merge"},
		"onto self":  {[]diet.CopyPair{{From: 1, To: 1}}, diet.CopySkip},
		"dup target": {[]diet.CopyPair{{From: 1, To: 0}, {From: 2, To: 0}}, diet.CopySkip},
		"too many":   {tooMany, diet.CopySkip},
	}
	for name, c := range cases {
		if _, err := diet.CopyPlannedPairs(ctx, c.pairs, c.mode); !errors.Is(err, diet.ErrInvalidRequest) {
			t.Errorf("%s: err = %v", name, err)
		}
	}
}

func TestUndoPlannedCopy_keepsLoggedAndOthersRows(t *testing.T) {
	f := newCopyFixture(t)
	ctx := testutil.Ctx(f.db)
	f.day(t, 7, "A", "B")
	res, err := diet.CopyPlannedPairs(ctx, []diet.CopyPair{{From: 7, To: 0}}, diet.CopySkip)
	if err != nil {
		t.Fatal(err)
	}
	target := f.dayAt(t, 0)
	var first diet.PlannedMeal
	f.db.First(&first, res.CreatedIDs[0])
	if err := diet.LogPlannedMeal(ctx, target.ID, first.MealID); err != nil {
		t.Fatal(err)
	}

	if err := diet.UndoPlannedCopy(testutil.CtxAs(f.db, 2), res.CreatedIDs, nil); err != nil {
		t.Fatal(err)
	}
	if got := f.names(t, target.ID); got != "B" {
		t.Fatalf("another user's undo changed the day: %q", got)
	}

	if err := diet.UndoPlannedCopy(ctx, res.CreatedIDs, nil); err != nil {
		t.Fatal(err)
	}
	if got := f.names(t, target.ID); got != "" {
		t.Fatalf("after undo = %q", got)
	}
	var stillLogged int64
	f.db.Model(&diet.PlannedMeal{}).Where("id = ? AND logged = ?", first.ID, true).Count(&stillLogged)
	if stillLogged != 1 {
		t.Fatal("undo removed a logged meal")
	}
}

func TestDeleteLoggedMeal_returnsPlannedMealToPlanned(t *testing.T) {
	f := newCopyFixture(t)
	ctx := testutil.Ctx(f.db)
	d := f.day(t, 0, "Lunch")
	var pm diet.PlannedMeal
	f.db.Where("day_id = ?", d.ID).First(&pm)
	if err := diet.LogPlannedMeal(ctx, d.ID, pm.MealID); err != nil {
		t.Fatal(err)
	}
	if got := f.names(t, d.ID); got != "" {
		t.Fatalf("still planned after logging: %q", got)
	}
	if err := diet.DeleteLoggedMeal(ctx, d.ID, pm.MealID); err != nil {
		t.Fatal(err)
	}
	if got := f.names(t, d.ID); got != "Lunch" {
		t.Fatalf("after unlog = %q", got)
	}
}

func TestSavedMealsSearch_usage(t *testing.T) {
	f := newCopyFixture(t)
	ctx := testutil.Ctx(f.db)
	often := testutil.SeedSavedMeal(t, f.db, "Often", f.food.ID)
	old := testutil.SeedSavedMeal(t, f.db, "Old", f.food.ID)
	never := testutil.SeedSavedMeal(t, f.db, "Never", f.food.ID)
	for _, off := range []int{0, 1, -3} {
		d := testutil.SeedDay(t, f.db, clock.ZerodTime(off), f.plan.ID)
		m := testutil.SeedMeal(t, f.db, "x", f.food.ID, 1)
		testutil.SeedPlannedFromSaved(t, f.db, d.ID, m.ID, often.ID)
	}
	oldDay := testutil.SeedDay(t, f.db, clock.ZerodTime(200), f.plan.ID)
	m := testutil.SeedMeal(t, f.db, "y", f.food.ID, 1)
	testutil.SeedPlannedFromSaved(t, f.db, oldDay.ID, m.ID, old.ID)

	meals, err := diet.SavedMealsSearch(ctx, search.Query{})
	if err != nil {
		t.Fatal(err)
	}
	by := map[uint]diet.SavedMeal{}
	for _, sm := range meals {
		by[sm.ID] = sm
	}
	if c := by[often.ID]; c.PlannedCount != 3 || c.LastPlannedAt == nil {
		t.Fatalf("often %+v", c)
	}
	if c := by[old.ID]; c.PlannedCount != 0 || c.LastPlannedAt == nil {
		t.Fatalf("old: outside the window but still has a last date: %+v", c)
	}
	if c := by[never.ID]; c.PlannedCount != 0 || c.LastPlannedAt != nil {
		t.Fatalf("never %+v", c)
	}
}
