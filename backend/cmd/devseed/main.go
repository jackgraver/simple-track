// Command devseed fills an empty dev database with sample data so every page
// is reachable (workout plans + exercises -> logging, foods, diet days, ...).
//
// It makes one cheap check: if any exercise already exists the DB is treated as
// seeded and nothing is touched, so it is safe to run on every `dev start`.
// Refuses to run when APP_ENV is production.
//
// With -large it adds two years of history on top (large.go), for performance work.
//
// Usage: go run ./cmd/devseed [-large]   (from backend/)
package main

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"time"

	"be-simpletracker/internal/clock"
	progressm "be-simpletracker/internal/core/progress/models"

	authm "be-simpletracker/internal/core/auth/models"
	dietm "be-simpletracker/internal/core/diet"
	"be-simpletracker/internal/core/diet/grocery"
	"be-simpletracker/internal/core/diet/restaurants"
	"be-simpletracker/internal/core/diet/water"
	mediam "be-simpletracker/internal/core/media"
	"be-simpletracker/internal/core/media/mediatype"
	moneym "be-simpletracker/internal/core/money"
	"be-simpletracker/internal/core/timetrack"
	workm "be-simpletracker/internal/core/workout/models"
	"be-simpletracker/internal/core/workout/profile"
	"be-simpletracker/internal/core/workout/steps"
	"be-simpletracker/internal/core/workout/weight"
	"be-simpletracker/internal/database"
	"be-simpletracker/internal/env"
	"be-simpletracker/internal/features"
	"be-simpletracker/internal/sharing"
	"be-simpletracker/internal/userday"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func main() {
	large := flag.Bool("large", false, "add two years of history (skips if already present)")
	flag.Parse()
	if err := run(*large); err != nil {
		fmt.Fprintf(os.Stderr, "devseed: %v\n", err)
		os.Exit(1)
	}
}

func run(large bool) error {
	if err := env.Load(); err != nil {
		return err
	}
	if env.IsProduction() {
		return errors.New("refusing to run with APP_ENV=production")
	}
	if large {
		if err := requireLocalDatabase(); err != nil {
			return err
		}
	}
	db, err := database.ConnectOwner()
	if err != nil {
		return err
	}
	if large {
		return runLarge(db)
	}

	var n int64
	if err := db.Model(&workm.Exercise{}).Count(&n).Error; err != nil {
		return err
	}
	if n > 0 {
		fmt.Println("devseed: data already present, skipping")
		return nil
	}

	// Owned rows belong to the dev login (devuser creates it; `dev start` runs devuser first).
	owner, err := devOwner(db)
	if err != nil {
		return err
	}
	if err := db.Transaction(func(tx *gorm.DB) error { return seed(tx, owner) }); err != nil {
		return err
	}
	fmt.Println("devseed: sample data created")
	return nil
}

func today() time.Time { return userday.ServerToday().Midnight() }

// devOwner is the ID of the dev login (DEV_AUTH_USER, default "dev"), which owns every seeded
// owned row. devseed runs on the owner role with no request identity, so it sets user_id itself
// (database.Owner's create hook accepts a preset owner only when there is no identity).
func devOwner(db *gorm.DB) (uint, error) {
	username := env.StringOr("DEV_AUTH_USER", "dev")
	var user authm.User
	if err := db.Where("username = ?", username).First(&user).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return 0, fmt.Errorf("user %q not found: run devuser first (dev start does)", username)
		}
		return 0, err
	}
	return user.ID, nil
}

// seed creates the sample data. owner is the dev login: owned tables set user_id to it (lanes
// converting a table pass it to that module's seed function).
func seed(tx *gorm.DB, owner uint) error {
	tracking := func(tx *gorm.DB) error { return seedTracking(tx, owner) }
	media := func(tx *gorm.DB) error { return seedMedia(tx, owner) }
	money := func(tx *gorm.DB) error { return seedMoney(tx, owner) }
	gym := func(tx *gorm.DB) error { return seedGym(tx, owner) }
	diet := func(tx *gorm.DB) error { return seedDiet(tx, owner) }
	prog := func(tx *gorm.DB) error { return seedProgress(tx, owner) }
	timeBlocks := func(tx *gorm.DB) error { return seedTime(tx, owner) }
	share := func(tx *gorm.DB) error { return seedSharing(tx, owner) }
	for _, f := range []func(*gorm.DB) error{gym, diet, tracking, media, money, prog, timeBlocks, share} {
		if err := f(tx); err != nil {
			return err
		}
	}
	return nil
}

func seedGym(tx *gorm.DB, owner uint) error {
	type ex struct {
		name       string
		lt         workm.ExerciseLoadType
		unilateral bool
	}
	defs := []ex{
		{"Barbell Bench Press", workm.ExerciseLoadTypePlateLoadedWithBar, false},
		{"Overhead Press", workm.ExerciseLoadTypePlateLoadedWithBar, false},
		{"Incline Dumbbell Press", workm.ExerciseLoadTypeFreeWeights, false},
		{"Triceps Pushdown", workm.ExerciseLoadTypeWeightStack, false},
		{"Barbell Row", workm.ExerciseLoadTypePlateLoadedWithBar, false},
		{"Lat Pulldown", workm.ExerciseLoadTypeWeightStack, false},
		{name: "Dumbbell Curl", lt: workm.ExerciseLoadTypeFreeWeights, unilateral: true},
		{"Face Pull", workm.ExerciseLoadTypeWeightStack, false},
		{"Back Squat", workm.ExerciseLoadTypePlateLoadedWithBar, false},
		{"Romanian Deadlift", workm.ExerciseLoadTypePlateLoadedWithBar, false},
		{"Leg Press", workm.ExerciseLoadTypePlateLoadedWithoutBar, false},
		{"Leg Curl", workm.ExerciseLoadTypeWeightStack, false},
	}
	exs := make([]workm.Exercise, len(defs))
	for i, d := range defs {
		exs[i] = workm.Exercise{Creator: database.Creator{CreatedBy: owner}, Name: d.name, LoadType: d.lt, Unilateral: d.unilateral, RepRollover: 12, Cues: "Controlled tempo, full range of motion."}
	}
	if err := tx.Create(&exs).Error; err != nil {
		return err
	}

	// The dev login's own machine settings on one shared exercise (exercise_settings).
	if err := tx.Create(&workm.ExerciseSetting{Owner: database.Owner{UserID: owner}, ExerciseID: exs[5].ID,
		MachineSettings: []workm.MachineSetting{{Label: "Seat", Value: "4"}, {Label: "Pad", Value: "2"}}}).Error; err != nil {
		return err
	}

	prog := workm.WorkoutProgram{Owner: database.Owner{UserID: owner}, Name: "Push Pull Legs", IsActive: true}
	if err := tx.Create(&prog).Error; err != nil {
		return err
	}
	// One active program, as ActivateWorkoutProgram keeps it (the baseline seeds an active "Default").
	if err := tx.Model(&workm.WorkoutProgram{}).Where("id != ?", prog.ID).Update("is_active", false).Error; err != nil {
		return err
	}

	type pl struct {
		name    string
		day     int // time.Weekday
		idx     []int
		cardio  string
		minutes int
	}
	plans := []pl{
		{"Push", 1, []int{0, 1, 2, 3}, "", 0},
		{"Pull", 3, []int{4, 5, 6, 7}, "Bike", 15},
		{"Legs", 5, []int{8, 9, 10, 11}, "", 0},
	}
	created := make([]workm.WorkoutPlan, len(plans))
	createdBlocks := make([][]workm.WorkoutPlanBlock, len(plans))
	for i, p := range plans {
		day := p.day
		wp := workm.WorkoutPlan{
			Owner: database.Owner{UserID: owner},
			Name:  p.name, WorkoutProgramID: &prog.ID, DayOfWeek: &day,
		}
		if err := tx.Create(&wp).Error; err != nil {
			return err
		}
		created[i] = wp
		blocks := []workm.WorkoutPlanBlock{
			{Type: workm.BlockTypeMobility, MobilityItems: []string{"Arm circles", "Cat-cow"}},
			{Type: workm.BlockTypeLifts},
		}
		if p.cardio != "" {
			cardio, minutes := p.cardio, p.minutes
			blocks = append(blocks, workm.WorkoutPlanBlock{Type: workm.BlockTypeCardio, CardioType: &cardio, CardioMinutes: &minutes})
		}
		blocks = append(blocks, workm.WorkoutPlanBlock{Type: workm.BlockTypeMobility, MobilityItems: []string{"Hamstring stretch", "Doorway chest stretch"}})
		var liftsID uint
		for pos := range blocks {
			blocks[pos].Owner = database.Owner{UserID: owner}
			blocks[pos].WorkoutPlanID = wp.ID
			blocks[pos].Position = pos
			if err := tx.Create(&blocks[pos]).Error; err != nil {
				return err
			}
			if blocks[pos].Type == workm.BlockTypeLifts {
				liftsID = blocks[pos].ID
			}
		}
		createdBlocks[i] = blocks
		if err := tx.Create(&workm.WorkoutPlanDay{Owner: database.Owner{UserID: owner}, WorkoutPlanID: wp.ID, DayOfWeek: p.day}).Error; err != nil {
			return err
		}
		for order, ei := range p.idx {
			if err := tx.Create(&workm.WorkoutPlanExercise{Owner: database.Owner{UserID: owner}, WorkoutPlanID: wp.ID, BlockID: &liftsID, ExerciseID: exs[ei].ID, DisplayOrder: order}).Error; err != nil {
				return err
			}
		}
	}

	// Past sessions on each plan's scheduled weekday over the last six weeks (today excluded), with
	// weights rising session by session; the goal lifts (bench, overhead press) climb over weeks
	// towards their goals, with the press levelling off. One session is skipped so the UI shows a missed day.
	byWeekday := map[time.Weekday]int{}
	for i, p := range plans {
		byWeekday[time.Weekday(p.day)] = i
	}
	const daysBack = 42
	skipped := false
	session := 0
	for back := daysBack; back >= 1; back-- {
		date := today().AddDate(0, 0, -back)
		pi, ok := byWeekday[date.Weekday()]
		if !ok {
			continue
		}
		if !skipped && back > 7 && back <= 14 {
			skipped = true
			continue
		}
		session++
		p := plans[pi]
		wp := created[pi]
		log := workm.WorkoutLog{Owner: database.Owner{UserID: owner}, Date: clock.DayOf(date), WorkoutPlanID: &wp.ID}
		if err := tx.Create(&log).Error; err != nil {
			return err
		}
		at := date.Add(17*time.Hour + 30*time.Minute + time.Duration(session%4*20)*time.Minute)
		start := at
		logBlock := map[workm.BlockType]*uint{}
		for pos, pb := range createdBlocks[pi] {
			planBlockID, done := pb.ID, start
			lb := workm.WorkoutLogBlock{Owner: database.Owner{UserID: owner}, WorkoutLogID: log.ID, PlanBlockID: &planBlockID,
				Position: pos, Type: pb.Type, Label: pb.Label, MobilityItems: pb.MobilityItems, DoneAt: &done}
			if pb.Type == workm.BlockTypeMobility {
				lb.MobilityChecked = pb.MobilityItems
			}
			if err := tx.Create(&lb).Error; err != nil {
				return err
			}
			if logBlock[pb.Type] == nil {
				logBlock[pb.Type] = &lb.ID
			}
		}
		at = at.Add(8 * time.Minute)
		for n, ei := range p.idx {
			le := workm.LoggedExercise{Owner: database.Owner{UserID: owner}, WorkoutLogID: log.ID, LogBlockID: logBlock[workm.BlockTypeLifts], ExerciseID: exs[ei].ID}
			if err := tx.Create(&le).Error; err != nil {
				return err
			}
			if n > 0 {
				at = at.Add(time.Duration(180+((session+ei)%5)*30) * time.Second)
			}
			base := float32(45 + ei*10 + session*2)
			weeksAgo := (back - 1) / 7
			switch ei {
			case 0:
				base = float32(175 + 5*(5-weeksAgo))
			case 1:
				base = float32(min(105+5*(5-weeksAgo), 115))
			}
			for s := 0; s < 3; s++ {
				if s > 0 {
					at = at.Add(time.Duration(120+((session*3+ei+s)%7)*15) * time.Second)
				}
				reps := uint(10 - s)
				if ei < 2 {
					reps = 5 - uint(s/2)
				}
				set := workm.LoggedSet{Owner: database.Owner{UserID: owner}, LoggedExerciseID: le.ID, Reps: reps, Weight: base, WeightSetup: ""}
				set.CreatedAt = at
				if err := tx.Create(&set).Error; err != nil {
					return err
				}
			}
		}
		if p.cardio != "" {
			at = at.Add(time.Duration(3+p.minutes) * time.Minute)
			c := workm.Cardio{Owner: database.Owner{UserID: owner}, WorkoutLogID: log.ID, LogBlockID: logBlock[workm.BlockTypeCardio], Minutes: p.minutes, Type: p.cardio}
			c.CreatedAt = at
			if err := tx.Create(&c).Error; err != nil {
				return err
			}
		}
	}
	return nil
}

func seedDiet(tx *gorm.DB, ownerID uint) error {
	own := database.Owner{UserID: ownerID}
	added := database.Creator{CreatedBy: ownerID}
	type fd struct {
		name, serving          string
		amt, cal, p, f, c, fat float32
	}
	defs := []fd{
		{"Chicken Breast", "g", 100, 165, 31, 0, 0, 3.6},
		{"White Rice (cooked)", "g", 100, 130, 2.7, 0.4, 28, 0.3},
		{"Egg", "each", 1, 72, 6.3, 0, 0.4, 4.8},
		{"Oats", "g", 40, 150, 5, 4, 27, 3},
		{"Banana", "each", 1, 105, 1.3, 3.1, 27, 0.4},
		{"Greek Yogurt", "g", 170, 100, 17, 0, 6, 0.7},
		{"Broccoli", "g", 100, 34, 2.8, 2.6, 7, 0.4},
		{"Olive Oil", "tbsp", 1, 119, 0, 0, 0, 13.5},
		{"Salmon", "g", 100, 208, 20, 0, 0, 13},
		{"Whey Protein", "scoop", 1, 120, 24, 0, 3, 1.5},
		{"Whole Wheat Toast", "slice", 1, 80, 4, 2, 14, 1},
		{"Peanut Butter", "tbsp", 1, 95, 3.5, 1, 3.5, 8},
		{"Pasta (cooked)", "g", 100, 158, 5.8, 1.8, 31, 0.9},
		{"Ground Beef 90%", "g", 100, 176, 20, 0, 0, 10},
		{"Flour Tortilla", "each", 1, 140, 4, 1, 24, 3.5},
		{"Cheddar", "g", 28, 113, 7, 0, 0.4, 9.3},
		{"Apple", "each", 1, 95, 0.5, 4.4, 25, 0.3},
		{"Milk 2%", "cup", 1, 122, 8, 0, 12, 4.8},
		{"Black Beans", "g", 100, 132, 8.9, 8.7, 24, 0.5},
		{"Mixed Greens", "g", 85, 20, 1.5, 2, 3.5, 0.2},
	}
	// Item Amount below is a number of servings (ServingAmount units each), not grams.
	foods := make([]dietm.Food, len(defs))
	for i, d := range defs {
		foods[i] = dietm.Food{Creator: added, IsGlobal: true, Name: d.name, ServingType: d.serving, ServingAmount: d.amt, Calories: d.cal, Protein: d.p, Fiber: d.f, Carbs: d.c, Fat: d.fat}
	}
	g := func(v float32) *float32 { return &v }
	// The other foods stay unknown, so the day totals show as partial.
	fats := map[string]dietm.FatBreakdown{
		"Chicken Breast": {SaturatedFat: g(1), TransFat: g(0), MonoFat: g(1.2), PolyFat: g(0.8)},
		"Egg":            {SaturatedFat: g(1.6), TransFat: g(0), MonoFat: g(1.8), PolyFat: g(1)},
		"Oats":           {SaturatedFat: g(0.5), TransFat: g(0), MonoFat: g(1), PolyFat: g(1)},
		"Olive Oil":      {SaturatedFat: g(1.9), TransFat: g(0), MonoFat: g(9.9), PolyFat: g(1.4)},
		"Salmon":         {SaturatedFat: g(3.1), TransFat: g(0), MonoFat: g(3.8), PolyFat: g(3.9)},
		"Cheddar":        {SaturatedFat: g(5.3), TransFat: g(0.3)},
	}
	for i := range foods {
		foods[i].FatBreakdown = fats[foods[i].Name]
	}
	if err := tx.Create(&foods).Error; err != nil {
		return err
	}

	const oats, toast, yogurt, whey = 3, 10, 5, 9
	var tags []dietm.FoodTag
	for name, tagged := range map[string][]int{"breakfast": {oats, toast, yogurt}, "cereal": {oats}, "post workout": {whey, yogurt}} {
		for _, i := range tagged {
			tags = append(tags, dietm.FoodTag{Owner: own, FoodID: foods[i].ID, Name: name})
		}
	}
	if err := tx.Create(&tags).Error; err != nil {
		return err
	}

	cf := dietm.CompositeFood{Owner: own, Name: "Protein Oats", Items: []dietm.CompositeFoodItem{
		{Owner: own, FoodID: foods[3].ID, Amount: 1}, {Owner: own, FoodID: foods[9].ID, Amount: 1}, {Owner: own, FoodID: foods[4].ID, Amount: 1},
	}}
	if err := tx.Create(&cf).Error; err != nil {
		return err
	}

	type part struct {
		food int
		amt  float64
	}
	savedDefs := []struct {
		name  string
		parts []part
	}{
		{"Chicken & Rice", []part{{0, 2}, {1, 2.5}, {6, 1}}},
		{"Breakfast", []part{{2, 3}, {4, 1}}},
		{"Protein Oats", []part{{3, 2}, {9, 1}, {4, 1}}},
		{"Yogurt Bowl", []part{{5, 1}, {4, 1}, {3, 0.5}}},
		{"Eggs on Toast", []part{{2, 3}, {10, 2}}},
		{"PB Toast", []part{{10, 2}, {11, 2}}},
		{"Shake", []part{{9, 2}, {17, 1.5}, {4, 1}}},
		{"Salmon & Greens", []part{{8, 1.5}, {19, 1}, {7, 1}, {1, 1.5}}},
		{"Beef Pasta", []part{{13, 2}, {12, 2.5}, {6, 1}}},
		{"Burrito", []part{{14, 2}, {13, 1.2}, {18, 1}, {15, 1}}},
		{"Chicken Salad", []part{{0, 1.5}, {19, 1.5}, {7, 1}}},
		{"Apple & PB", []part{{16, 1}, {11, 2}}},
		{"Greek Yogurt", []part{{5, 1}}},
		{"Rice & Beans", []part{{1, 2}, {18, 1.5}, {6, 1}}},
	}
	saved := make([]dietm.SavedMeal, len(savedDefs))
	for i, d := range savedDefs {
		items := make([]dietm.SavedMealItem, len(d.parts))
		for j, pt := range d.parts {
			items[j] = dietm.SavedMealItem{Owner: own, FoodID: foods[pt.food].ID, Amount: pt.amt}
		}
		saved[i] = dietm.SavedMeal{Owner: own, Name: d.name, Items: items}
	}
	if err := tx.Create(&saved).Error; err != nil {
		return err
	}
	planSaved := func(dayID uint, order int, sm dietm.SavedMeal, logged bool) error {
		items := make([]dietm.MealItem, len(sm.Items))
		for j, it := range sm.Items {
			items[j] = dietm.MealItem{Owner: own, FoodID: it.FoodID, Amount: float32(it.Amount)}
		}
		meal := dietm.Meal{Owner: own, Name: sm.Name, Items: items}
		if err := tx.Create(&meal).Error; err != nil {
			return err
		}
		id := sm.ID
		if err := tx.Create(&dietm.PlannedMeal{Owner: own, DayID: dayID, MealID: meal.ID, SavedMealID: &id, Logged: logged, DisplayOrder: order}).Error; err != nil {
			return err
		}
		if !logged {
			return nil
		}
		return tx.Create(&dietm.DayLog{Owner: own, DayID: dayID, MealID: meal.ID}).Error
	}
	// A few weekly patterns (indexes into saved), so the planner's Frequent/Recent tabs have history
	// and the coming week is partly planned.
	rotations := [][]int{
		{2, 0, 6, 7},
		{4, 10, 11, 8},
		{3, 9, 6, 13},
		{1, 0, 12, 7},
	}

	from := userday.ServerToday().AddDays(-30)
	plan := dietm.Plan{Owner: own, Name: "Maintenance", Calories: 2500, Protein: 180, Fiber: 35, Carbs: 280, Fat: 70, EffectiveFrom: &from}
	if err := tx.Create(&plan).Error; err != nil {
		return err
	}

	// Two weeks ago through four days ahead. The older week logs ad-hoc meals; last week was
	// planned from saved meals and logged; today logs lunch and plans dinner, tomorrow plans
	// dinner, and the days after are planned from saved meals.
	for i := -14; i <= 4; i++ {
		day := dietm.DietDay{Owner: own, Date: userday.ServerToday().AddDays(i), PlanID: plan.ID}
		if err := tx.Create(&day).Error; err != nil {
			return err
		}
		if i < -7 || i == 0 {
			meal := dietm.Meal{Owner: own, Name: "Lunch", Items: []dietm.MealItem{
				{Owner: own, FoodID: foods[0].ID, Amount: 2}, {Owner: own, FoodID: foods[1].ID, Amount: 2.5}, {Owner: own, FoodID: foods[7].ID, Amount: 1},
			}}
			if err := tx.Create(&meal).Error; err != nil {
				return err
			}
			if err := tx.Create(&dietm.DayLog{Owner: own, DayID: day.ID, MealID: meal.ID}).Error; err != nil {
				return err
			}
			if i%7 != -5 {
				dinner := dietm.Meal{Owner: own, Name: "Dinner", Items: []dietm.MealItem{
					{Owner: own, FoodID: foods[8].ID, Amount: 3}, {Owner: own, FoodID: foods[1].ID, Amount: 5}, {Owner: own, FoodID: foods[3].ID, Amount: 2},
				}}
				if err := tx.Create(&dinner).Error; err != nil {
					return err
				}
				if err := tx.Create(&dietm.DayLog{Owner: own, DayID: day.ID, MealID: dinner.ID}).Error; err != nil {
					return err
				}
			}
		}
		if i >= -7 && i < 0 || i >= 2 {
			for order, idx := range rotations[(i%len(rotations)+len(rotations))%len(rotations)] {
				if err := planSaved(day.ID, order, saved[idx], i < 0); err != nil {
					return err
				}
			}
		}
		if i >= 0 && i <= 1 {
			meal := dietm.Meal{Owner: own, Name: "Dinner", Items: []dietm.MealItem{{Owner: own, FoodID: foods[8].ID, Amount: 1.8}, {Owner: own, FoodID: foods[6].ID, Amount: 1.5}}}
			if err := tx.Create(&meal).Error; err != nil {
				return err
			}
			if err := tx.Create(&dietm.PlannedMeal{Owner: own, DayID: day.ID, MealID: meal.ID}).Error; err != nil {
				return err
			}
		}
	}
	return nil
}

func seedTracking(tx *gorm.DB, owner uint) error {
	own := database.Owner{UserID: owner}
	presets := []water.DrinkSizePreset{{Owner: own, Name: "Glass", AmountOz: 8}, {Owner: own, Name: "Bottle", AmountOz: 24}}
	if err := tx.Create(&presets).Error; err != nil {
		return err
	}
	goalOz := 80.0
	if err := tx.Create(&water.Settings{Owner: own, GoalOz: &goalOz}).Error; err != nil {
		return err
	}
	for i := 2; i >= 0; i-- {
		for j, p := range presets {
			l := water.WaterLog{Owner: own, Date: userday.ServerToday().AddDays(-i), AmountOz: p.AmountOz, PresetID: &presets[j].ID}
			if err := tx.Omit(clause.Associations).Create(&l).Error; err != nil {
				return err
			}
		}
	}
	if err := tx.Create(&profile.UserProfile{Owner: own, HeightIn: 70, Age: 30, Sex: "male", ActivityLevel: "moderately_active"}).Error; err != nil {
		return err
	}
	if err := seedRestaurants(tx, own); err != nil {
		return err
	}
	done := today().Add(-time.Hour)
	for _, it := range []grocery.GroceryItem{{Owner: own, Name: "Eggs"}, {Owner: own, Name: "Greek yogurt"}, {Owner: own, Name: "Bananas", CompletedAt: &done}} {
		if err := tx.Create(&it).Error; err != nil {
			return err
		}
	}
	for i := 30; i >= 0; i-- {
		d := userday.ServerToday().AddDays(-i)
		if err := tx.Create(&weight.BodyWeightLog{Owner: database.Owner{UserID: owner}, Date: d, WeightLbs: 182 - float64(30-i)*0.1 + float64(i%3)*0.4}).Error; err != nil {
			return err
		}
		if err := tx.Create(&steps.StepLog{Owner: database.Owner{UserID: owner}, Date: d, Steps: 6000 + (i*937)%6000}).Error; err != nil {
			return err
		}
	}
	return nil
}

func seedProgress(tx *gorm.DB, owner uint) error {
	own := database.Owner{UserID: owner}
	settings := progressm.Settings{Owner: own, WeekStartsOn: int(time.Friday), Timezone: "America/New_York"}
	if err := tx.Create(&settings).Error; err != nil {
		return err
	}
	day := userday.ServerToday()
	target := 175.0
	phase := progressm.Phase{Owner: own, Kind: "cut", StartedOn: day.AddDays(-42), TargetRateLbs: -0.75, TargetWeightLbs: &target}
	if err := tx.Create(&phase).Error; err != nil {
		return err
	}
	goals := []struct {
		exercise string
		weight   float64
		reps     int
	}{{"Barbell Bench Press", 225, 2}, {"Overhead Press", 135, 5}}
	for i, g := range goals {
		var ex workm.Exercise
		if err := tx.Where("name = ?", g.exercise).First(&ex).Error; err != nil {
			return err
		}
		if err := tx.Create(&progressm.LiftGoal{Owner: own, ExerciseID: ex.ID, WeightLbs: g.weight, Reps: g.reps, Position: i}).Error; err != nil {
			return err
		}
	}
	stepsTarget, cardio, sessions := 8000, 60, 4
	if err := tx.Create(&progressm.HabitTarget{Owner: own, EffectiveFrom: phase.StartedOn, StepsPerDay: &stepsTarget, CardioMinutesPerWeek: &cardio, SessionsPerWeek: &sessions}).Error; err != nil {
		return err
	}
	rating := 3
	lastWeek := settings.WeekStart(day).AddDays(-7)
	return tx.Create(&progressm.WeekNote{Owner: own, WeekStart: lastWeek, DietRating: &rating, Note: "Two dinners out"}).Error
}

// seedTime plans today and logs its morning, with yesterday logged in full.
func seedTime(tx *gorm.DB, owner uint) error {
	own := database.Owner{UserID: owner}
	ids := map[string]uint{}
	for i, name := range []string{"Work", "Gym", "Projects", "Leisure", "Chores", "Sleep"} {
		c := timetrack.Category{Owner: own, Name: name, Color: (i + 1) % 6}
		if err := tx.Create(&c).Error; err != nil {
			return err
		}
		ids[name] = c.ID
	}
	type span struct {
		category   string
		start, end float64 // hours after midnight
	}
	add := func(day clock.Day, kind timetrack.Kind, spans ...span) error {
		for _, s := range spans {
			b := timetrack.Block{Owner: own, Kind: kind, CategoryID: ids[s.category],
				StartsAt: timetrack.At(day, int(s.start*60)), EndsAt: timetrack.At(day, int(s.end*60))}
			if err := tx.Create(&b).Error; err != nil {
				return err
			}
		}
		return nil
	}
	today := userday.ServerToday()
	yesterday := today.AddDays(-1)
	plan := []span{{"Work", 9, 12}, {"Gym", 12, 13}, {"Work", 13, 17}, {"Projects", 19, 21}}
	return errors.Join(
		add(yesterday, timetrack.Planned, plan...),
		add(yesterday, timetrack.Actual, span{"Work", 9.25, 12}, span{"Gym", 12.25, 13.5}, span{"Work", 13.5, 17}, span{"Leisure", 19, 20}, span{"Projects", 20, 21.5}, span{"Sleep", 23, 31}),
		add(today, timetrack.Planned, plan...),
		add(today, timetrack.Actual, span{"Chores", 7.5, 8}),
	)
}

// seedMedia adds the shared catalog entries and the dev login's saves of them (both created by owner).
func seedMedia(tx *gorm.DB, owner uint) error {
	year := func(y int) *int { return &y }
	rating := func(r float64) *float64 { return &r }
	rank := func(p int) *int { return &p }
	// Real OpenLibrary book covers (an allowed cover host) stand in for every type so the loading
	// state shows in dev. Severance and Hades have none and In Rainbows' 404s, for the fallbacks.
	cover := func(isbn string) string {
		return "https://covers.openlibrary.org/b/isbn/" + isbn + "-L.jpg?default=false"
	}
	type seeded struct {
		item mediam.MediaItem
		save mediam.UserMedia
	}
	rows := []seeded{
		{mediam.MediaItem{Type: mediatype.Movie, Title: "Blade Runner 2049", CoverURL: cover("9780441569595"), Author: "Denis Villeneuve", ReleaseYear: year(2017), Genres: "Sci-Fi"}, mediam.UserMedia{Status: mediam.MediaStatusCompleted, Rating: rating(4.5), Favorite: true, TimesConsumed: 2}},
		{mediam.MediaItem{Type: mediatype.TV, Title: "Severance", Author: "Dan Erickson", ReleaseYear: year(2022), Genres: "Thriller"}, mediam.UserMedia{Status: mediam.MediaStatusInProgress}},
		{mediam.MediaItem{Type: mediatype.Book, Title: "Project Hail Mary", CoverURL: cover("9780593135204"), Author: "Andy Weir", ReleaseYear: year(2021), Genres: "Sci-Fi"}, mediam.UserMedia{Status: mediam.MediaStatusCompleted, Rating: rating(5)}},
		{mediam.MediaItem{Type: mediatype.Game, Title: "Hades", Author: "Supergiant Games", ReleaseYear: year(2020), Genres: "Roguelike"}, mediam.UserMedia{Status: mediam.MediaStatusOnHold}},
		{mediam.MediaItem{Type: mediatype.Anime, Title: "Frieren", CoverURL: cover("9780547928227"), Author: "Madhouse", ReleaseYear: year(2023), Genres: "Fantasy"}, mediam.UserMedia{Status: mediam.MediaStatusPlanned, Priority: rank(1)}},
		{mediam.MediaItem{Type: mediatype.Movie, Title: "Dune: Part Two", CoverURL: cover("9780441172719"), Author: "Denis Villeneuve", ReleaseYear: year(2024), Genres: "Sci-Fi"}, mediam.UserMedia{Status: mediam.MediaStatusPlanned, Priority: rank(2)}},
		{mediam.MediaItem{Type: mediatype.Book, Title: "The Left Hand of Darkness", CoverURL: cover("9780441478125"), Author: "Ursula K. Le Guin", ReleaseYear: year(1969), Genres: "Sci-Fi"}, mediam.UserMedia{Status: mediam.MediaStatusPlanned, Priority: rank(3)}},
		{mediam.MediaItem{Type: mediatype.Game, Title: "Outer Wilds", CoverURL: cover("9780553418026"), Author: "Mobius Digital", ReleaseYear: year(2019), Genres: "Adventure"}, mediam.UserMedia{Status: mediam.MediaStatusPlanned, Priority: rank(4)}},
		{mediam.MediaItem{Type: mediatype.Movie, Title: "Heat", Author: "Michael Mann", ReleaseYear: year(1995), Genres: "Crime"}, mediam.UserMedia{Status: mediam.MediaStatusCompleted, Rating: rating(4.5)}},
		{mediam.MediaItem{Type: mediatype.Movie, Title: "Arrival", Author: "Denis Villeneuve", ReleaseYear: year(2016), Genres: "Sci-Fi"}, mediam.UserMedia{Status: mediam.MediaStatusCompleted, Rating: rating(4)}},
		{mediam.MediaItem{Type: mediatype.Movie, Title: "Mad Max: Fury Road", Author: "George Miller", ReleaseYear: year(2015), Genres: "Action"}, mediam.UserMedia{Status: mediam.MediaStatusCompleted, Rating: rating(4.5)}},
		{mediam.MediaItem{Type: mediatype.Movie, Title: "The Thing", Author: "John Carpenter", ReleaseYear: year(1982), Genres: "Horror"}, mediam.UserMedia{Status: mediam.MediaStatusCompleted, Rating: rating(3.5)}},
		{mediam.MediaItem{Type: mediatype.Movie, Title: "Parasite", Author: "Bong Joon-ho", ReleaseYear: year(2019), Genres: "Thriller"}, mediam.UserMedia{Status: mediam.MediaStatusCompleted}},
		{mediam.MediaItem{Type: mediatype.Movie, Title: "No Country for Old Men", Author: "Joel Coen, Ethan Coen", ReleaseYear: year(2007), Genres: "Crime"}, mediam.UserMedia{Status: mediam.MediaStatusCompleted}},
		{mediam.MediaItem{Type: mediatype.Movie, Title: "Everything Everywhere All at Once", Author: "Daniels", ReleaseYear: year(2022), Genres: "Sci-Fi"}, mediam.UserMedia{Status: mediam.MediaStatusCompleted}},
		{mediam.MediaItem{Type: mediatype.Album, Title: "In Rainbows", CoverURL: cover("0000000000"), Author: "Radiohead", ReleaseYear: year(2007), Genres: "Rock"}, mediam.UserMedia{Status: mediam.MediaStatusDropped}},
	}
	saved := map[string]uint{}
	for _, r := range rows {
		r.item.CreatedBy = owner
		if err := tx.Omit(clause.Associations).Create(&r.item).Error; err != nil {
			return err
		}
		r.save.UserID, r.save.MediaItemID = owner, r.item.ID
		if err := tx.Omit(clause.Associations).Create(&r.save).Error; err != nil {
			return err
		}
		saved[r.item.Title] = r.save.ID
	}
	// A ranked run of movies, Everything Everywhere put under Parasite by hand; Heat stays unranked, to place.
	ranked := []string{"Blade Runner 2049", "Parasite", "Arrival", "No Country for Old Men", "Mad Max: Fury Road", "The Thing"}
	for k := range len(ranked) - 1 {
		for _, below := range ranked[k+1 : min(k+3, len(ranked))] {
			c := mediam.MediaComparison{Owner: database.Owner{UserID: owner}, LeftID: saved[ranked[k]], RightID: saved[below], Outcome: mediam.OutcomeLeft}
			if err := tx.Omit(clause.Associations).Create(&c).Error; err != nil {
				return err
			}
		}
	}
	parasite := saved["Parasite"]
	move := mediam.MediaRankMove{Owner: database.Owner{UserID: owner}, MovedID: saved["Everything Everywhere All at Once"], AboveID: &parasite}
	return tx.Omit(clause.Associations).Create(&move).Error
}

func seedMoney(tx *gorm.DB, owner uint) error {
	own := database.Owner{UserID: owner}
	accts := []moneym.Account{
		{Owner: own, Name: "Everyday Chequing", Kind: moneym.AccountKindChequing, Institution: "Sample Bank", CurrentBalance: 3200},
		{Owner: own, Name: "Savings", Kind: moneym.AccountKindSavings, Institution: "Sample Bank", CurrentBalance: 12000},
		{Owner: own, Name: "Brokerage", Kind: moneym.AccountKindInvestment, Institution: "Sample Brokerage", CurrentBalance: 18500},
	}
	if err := tx.Create(&accts).Error; err != nil {
		return err
	}
	for _, a := range accts {
		for m := 5; m >= 0; m-- {
			b := moneym.AccountBalance{Owner: own, AccountID: a.ID, Date: today().AddDate(0, -m, 0), Balance: a.CurrentBalance - float64(m)*250}
			if err := tx.Create(&b).Error; err != nil {
				return err
			}
		}
	}
	if err := tx.Create(&moneym.AccountTransaction{Owner: own, AccountID: accts[2].ID, Kind: moneym.TransactionDeposit, Amount: 500, Date: today().AddDate(0, -1, 0), Note: "Monthly contribution"}).Error; err != nil {
		return err
	}
	age := 18
	tfsa := moneym.ContributionType{Creator: database.Creator{CreatedBy: owner}, Name: "TFSA", EligibilityAge: &age, WithdrawalsRestoreRoom: true}
	if err := tx.Omit(clause.Associations).Create(&tfsa).Error; err != nil {
		return err
	}
	for _, l := range []moneym.ContributionLimit{{Year: 2024, AnnualLimit: 7000}, {Year: 2025, AnnualLimit: 7000}} {
		l.CreatedBy, l.ContributionTypeID = owner, tfsa.ID
		if err := tx.Create(&l).Error; err != nil {
			return err
		}
	}
	openYear, openRoom := today().Year(), 14000.0
	return tx.Create(&moneym.ContributionRoom{Owner: own, ContributionTypeID: tfsa.ID, OpeningRoomYear: &openYear, OpeningRoom: &openRoom}).Error
}

func seedRestaurants(tx *gorm.DB, own database.Owner) error {
	rating := func(v float64) *float64 { return &v }
	price := rating
	priority := func(v int) *int { return &v }
	places := []struct {
		r      restaurants.Restaurant
		dishes []restaurants.Dish
	}{
		{r: restaurants.Restaurant{Name: "Sushi Taro", Cuisine: "Japanese", Location: "Downtown", Status: restaurants.StatusTried},
			dishes: []restaurants.Dish{{Name: "Salmon nigiri", Rating: rating(5), Price: price(9.5)}, {Name: "Spicy tuna roll", Rating: rating(4.5), Price: price(14)}, {Name: "Miso soup", Rating: rating(2.5)}}},
		{r: restaurants.Restaurant{Name: "Nonna's Kitchen", Cuisine: "Italian", Location: "Little Italy", Status: restaurants.StatusTried, Notes: "Book ahead on weekends"},
			dishes: []restaurants.Dish{{Name: "Cacio e pepe", Rating: rating(4), Price: price(24)}, {Name: "Tiramisu", Rating: rating(3.5), Notes: "A bit too sweet"}}},
		{r: restaurants.Restaurant{Name: "Taqueria El Sol", Cuisine: "Mexican", Location: "Mission", Status: restaurants.StatusWantToTry, Priority: priority(1)}},
		{r: restaurants.Restaurant{Name: "Pho Saigon", Cuisine: "Vietnamese", Status: restaurants.StatusWantToTry, Priority: priority(2)}},
	}
	for _, p := range places {
		r := p.r
		r.Owner = own
		if err := tx.Omit(clause.Associations).Create(&r).Error; err != nil {
			return err
		}
		for _, d := range p.dishes {
			d.Owner, d.RestaurantID = own, r.ID
			if err := tx.Omit(clause.Associations).Create(&d).Error; err != nil {
				return err
			}
		}
	}
	return nil
}

// seedSharing adds two more accounts (password = username) to share with: alice shares a grocery
// list with the dev login, and sam is invited to it. sam has Finances off (the default) and Media
// off, so grants on those show as waiting for it, both ways.
func seedSharing(tx *gorm.DB, owner uint) error {
	person := func(name, color string, overrides features.Overrides) (uint, error) {
		hash, err := bcrypt.GenerateFromPassword([]byte(name), bcrypt.MinCost)
		if err != nil {
			return 0, err
		}
		u := authm.User{Username: name, Password: string(hash), Email: name + "@localhost", ProfileColor: color,
			TokenVersion: authm.InitialTokenVersion, FeatureOverrides: overrides}
		err = tx.Where(authm.User{Username: name}).FirstOrCreate(&u).Error
		return u.ID, err
	}
	alice, err := person("alice", "#f472b6", features.Overrides{})
	if err != nil {
		return err
	}
	sam, err := person("sam", "#34d399", features.Overrides{features.Media: false})
	if err != nil {
		return err
	}

	now := clock.Now()
	grants := []sharing.Grant{
		{OwnerID: owner, GranteeID: alice, Node: sharing.Diet, Access: sharing.Write},
		{OwnerID: owner, GranteeID: alice, Node: sharing.DietPlans, Access: sharing.Read},
		{OwnerID: owner, GranteeID: alice, Node: sharing.Gym, Access: sharing.Read},
		{OwnerID: owner, GranteeID: sam, Node: sharing.Tracking, Access: sharing.Read},
		{OwnerID: owner, GranteeID: sam, Node: sharing.Finances, Access: sharing.Read},
		{OwnerID: alice, GranteeID: owner, Node: sharing.Diet, Access: sharing.Read},
		{OwnerID: alice, GranteeID: owner, Node: sharing.Gym, Access: sharing.Write},
		{OwnerID: sam, GranteeID: owner, Node: sharing.Media, Access: sharing.Read},
	}
	for i := range grants {
		grants[i].CreatedAt, grants[i].UpdatedAt = now, now
	}
	if err := tx.Create(&grants).Error; err != nil {
		return err
	}

	var list struct{ ID uint }
	if err := tx.Raw(`INSERT INTO grocery_lists (created_by, created_at) VALUES (?, ?) RETURNING id`, owner, now).Scan(&list).Error; err != nil {
		return err
	}
	if err := tx.Exec(`INSERT INTO grocery_list_members (list_id, user_id, status, invited_by, created_at, accepted_at) VALUES
		(?, ?, 'accepted', NULL, ?, ?), (?, ?, 'accepted', ?, ?, ?), (?, ?, 'pending', ?, ?, NULL)`,
		list.ID, owner, now, now, list.ID, alice, owner, now, now, list.ID, sam, alice, now).Error; err != nil {
		return err
	}
	for _, name := range []string{"Oat milk", "Spinach"} {
		if err := tx.Create(&grocery.GroceryItem{Owner: database.Owner{UserID: alice}, Name: name}).Error; err != nil {
			return err
		}
	}
	return nil
}
