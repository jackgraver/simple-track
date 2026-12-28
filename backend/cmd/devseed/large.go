package main

import (
	"errors"
	"fmt"
	"math/rand"
	"net"
	"net/url"
	"time"

	"be-simpletracker/internal/clock"
	dietm "be-simpletracker/internal/core/diet"
	"be-simpletracker/internal/core/diet/grocery"
	"be-simpletracker/internal/core/diet/water"
	mediam "be-simpletracker/internal/core/media"
	"be-simpletracker/internal/core/media/mediatype"
	workm "be-simpletracker/internal/core/workout/models"
	"be-simpletracker/internal/core/workout/steps"
	"be-simpletracker/internal/core/workout/weight"
	"be-simpletracker/internal/database"
	"be-simpletracker/internal/userday"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

const (
	largeDays       = 730
	largeProgramAge = 365 // days ago the dev user switched from the old program to the active one
	largeBatch      = 500

	// First day before the history seed() writes, which is unique per (user, date).
	gymStart      = 43
	dietStart     = 15
	trackingStart = 31
	waterStart    = 3
)

// runLarge adds two years of history to the dev login, on top of the small seed (which it creates
// if missing). Apart from audit timestamps, the rows depend only on the date it runs. Finance is left out.
func runLarge(db *gorm.DB) error {
	if err := requireLocalDatabase(); err != nil {
		return err
	}
	owner, err := devOwner(db)
	if err != nil {
		return err
	}
	var logs, exercises int64
	if err := db.Model(&workm.WorkoutLog{}).Where("user_id = ?", owner).Count(&logs).Error; err != nil {
		return err
	}
	if logs > 200 {
		fmt.Println("devseed: large dataset already present, skipping")
		return nil
	}
	if err := db.Model(&workm.Exercise{}).Count(&exercises).Error; err != nil {
		return err
	}
	start := clock.Now()
	if err := db.Transaction(func(tx *gorm.DB) error {
		if exercises == 0 {
			if err := seed(tx, owner); err != nil {
				return err
			}
		}
		return seedLarge(tx, owner)
	}); err != nil {
		return err
	}
	// Fresh statistics, so query plans don't depend on whether autovacuum has come by yet.
	if err := db.Exec("ANALYZE").Error; err != nil {
		return err
	}
	fmt.Printf("devseed: large dataset created in %s\n", clock.Now().Sub(start).Round(time.Millisecond))
	return nil
}

// requireLocalDatabase backs up the APP_ENV check: a production DSN with APP_ENV unset stops here.
func requireLocalDatabase() error {
	dsn, err := database.OwnerDSN()
	if err != nil {
		return err
	}
	u, err := url.Parse(dsn)
	if err != nil {
		return errors.New("-large needs a postgresql:// URL")
	}
	if ip := net.ParseIP(u.Hostname()); u.Hostname() != "localhost" && (ip == nil || !ip.IsLoopback()) {
		return fmt.Errorf("-large only seeds a database on this machine, not %q", u.Hostname())
	}
	return nil
}

type largeSeeder struct {
	tx  *gorm.DB
	rng *rand.Rand
	own database.Owner
}

func seedLarge(tx *gorm.DB, owner uint) error {
	s := &largeSeeder{tx: tx, rng: rand.New(rand.NewSource(42)), own: database.Owner{UserID: owner}}
	for _, f := range []func() error{s.gym, s.diet, s.tracking, s.media} {
		if err := f(); err != nil {
			return err
		}
	}
	return nil
}

// insert creates rows (a pointer to a slice, whose IDs are filled in) without their associations.
func (s *largeSeeder) insert(rows any) error {
	return s.tx.Omit(clause.Associations).CreateInBatches(rows, largeBatch).Error
}

func (s *largeSeeder) uuid() *string {
	b := make([]byte, 16)
	s.rng.Read(b)
	b[6], b[8] = b[6]&0x0f|0x40, b[8]&0x3f|0x80
	id := fmt.Sprintf("%x-%x-%x-%x-%x", b[:4], b[4:6], b[6:8], b[8:10], b[10:])
	return &id
}

// at stamps a row as written on day d at the given hour, as if it had been logged then.
func at(d clock.Day, hour int) gorm.Model {
	t := d.Midnight().Add(time.Duration(hour) * time.Hour)
	return gorm.Model{CreatedAt: t, UpdatedAt: t}
}

func (s *largeSeeder) gym() error {
	names := []string{
		"Incline Barbell Press", "Dumbbell Fly", "Cable Crossover", "Dips", "Lateral Raise", "Rear Delt Fly",
		"Pull-Up", "Seated Cable Row", "T-Bar Row", "Hammer Curl", "Preacher Curl", "Skull Crusher",
		"Front Squat", "Bulgarian Split Squat", "Hip Thrust", "Calf Raise", "Leg Extension", "Hack Squat",
		"Deadlift", "Close-Grip Bench", "Shrug", "Ab Wheel", "Hanging Leg Raise", "Cable Crunch",
		"Machine Chest Press", "Pec Deck", "Arnold Press", "Machine Shoulder Press", "Cable Lateral Raise", "Upright Row",
		"Chest-Supported Row", "Single-Arm Pulldown", "Straight-Arm Pulldown", "Meadows Row", "Cable Curl", "Concentration Curl",
		"Overhead Triceps Extension", "Bench Dip", "Goblet Squat", "Walking Lunge", "Step-Up", "Good Morning",
		"Sumo Deadlift", "Glute Bridge", "Seated Calf Raise", "Hip Abduction", "Hip Adduction", "Back Extension",
	}
	loadTypes := []workm.ExerciseLoadType{
		workm.ExerciseLoadTypePlateLoadedWithBar, workm.ExerciseLoadTypeFreeWeights, workm.ExerciseLoadTypeWeightStack,
	}
	extra := make([]workm.Exercise, len(names))
	for i, n := range names {
		extra[i] = workm.Exercise{Creator: database.Creator{CreatedBy: s.own.UserID}, Name: n,
			LoadType: loadTypes[i%len(loadTypes)], RepRollover: 12, Cues: "Brace first, then move. Pause at the bottom."}
	}
	if err := s.insert(&extra); err != nil {
		return err
	}

	var active []workm.WorkoutPlan
	if err := s.tx.Where("user_id = ?", s.own.UserID).Order("id").Find(&active).Error; err != nil {
		return err
	}
	old, err := s.oldProgram(extra)
	if err != nil {
		return err
	}
	if err := s.fillPlans(active, extra); err != nil {
		return err
	}
	blocks, exercises, err := s.planContents()
	if err != nil {
		return err
	}
	return s.sessions(old, active, blocks, exercises)
}

// oldProgram is the inactive program the first year was trained on.
func (s *largeSeeder) oldProgram(exs []workm.Exercise) ([]workm.WorkoutPlan, error) {
	prog := workm.WorkoutProgram{Owner: s.own, Name: "Upper Lower"}
	if err := s.tx.Create(&prog).Error; err != nil {
		return nil, err
	}
	// IsActive's zero value would take the column default.
	if err := s.tx.Model(&prog).Update("is_active", false).Error; err != nil {
		return nil, err
	}
	cardioType, cardioMinutes := "Bike", 20
	var plans []workm.WorkoutPlan
	for i, name := range []string{"Upper A", "Lower A", "Upper B", "Lower B"} {
		weekday := []int{1, 2, 4, 5}[i]
		p := workm.WorkoutPlan{Owner: s.own, Name: name, WorkoutProgramID: &prog.ID, DayOfWeek: &weekday}
		if err := s.tx.Create(&p).Error; err != nil {
			return nil, err
		}
		if err := s.tx.Create(&workm.WorkoutPlanDay{Owner: s.own, WorkoutPlanID: p.ID, DayOfWeek: weekday}).Error; err != nil {
			return nil, err
		}
		blocks := []workm.WorkoutPlanBlock{
			{Owner: s.own, WorkoutPlanID: p.ID, Position: 0, Type: workm.BlockTypeLifts},
			{Owner: s.own, WorkoutPlanID: p.ID, Position: 1, Type: workm.BlockTypeCardio, CardioType: &cardioType, CardioMinutes: &cardioMinutes},
		}
		for j := range blocks {
			if err := s.tx.Create(&blocks[j]).Error; err != nil {
				return nil, err
			}
		}
		if err := s.addToPlan(p.ID, blocks[0].ID, 0, exs[i*8:(i+1)*8]); err != nil {
			return nil, err
		}
		plans = append(plans, p)
	}
	return plans, nil
}

// fillPlans grows the small seed's four-exercise plans to eight, about what a real session logs.
func (s *largeSeeder) fillPlans(plans []workm.WorkoutPlan, exs []workm.Exercise) error {
	for i, p := range plans {
		var lifts workm.WorkoutPlanBlock
		if err := s.tx.Where("workout_plan_id = ? AND type = ?", p.ID, workm.BlockTypeLifts).First(&lifts).Error; err != nil {
			return err
		}
		if err := s.addToPlan(p.ID, lifts.ID, 4, exs[32+i*4:36+i*4]); err != nil {
			return err
		}
	}
	return nil
}

func (s *largeSeeder) addToPlan(planID, blockID uint, order int, exs []workm.Exercise) error {
	for i, e := range exs {
		if err := s.tx.Omit(clause.Associations).Create(&workm.WorkoutPlanExercise{Owner: s.own, WorkoutPlanID: planID,
			BlockID: &blockID, ExerciseID: e.ID, DisplayOrder: order + i}).Error; err != nil {
			return err
		}
	}
	return nil
}

func (s *largeSeeder) planContents() (map[uint][]workm.WorkoutPlanBlock, map[uint][]workm.Exercise, error) {
	var blocks []workm.WorkoutPlanBlock
	if err := s.tx.Where("user_id = ?", s.own.UserID).Order("workout_plan_id, position").Find(&blocks).Error; err != nil {
		return nil, nil, err
	}
	var links []workm.WorkoutPlanExercise
	if err := s.tx.Where("user_id = ?", s.own.UserID).Order("workout_plan_id, display_order").Find(&links).Error; err != nil {
		return nil, nil, err
	}
	var exs []workm.Exercise
	if err := s.tx.Find(&exs).Error; err != nil {
		return nil, nil, err
	}
	byID := map[uint]workm.Exercise{}
	for _, e := range exs {
		byID[e.ID] = e
	}
	planBlocks, planExercises := map[uint][]workm.WorkoutPlanBlock{}, map[uint][]workm.Exercise{}
	for _, b := range blocks {
		planBlocks[b.WorkoutPlanID] = append(planBlocks[b.WorkoutPlanID], b)
	}
	for _, l := range links {
		planExercises[l.WorkoutPlanID] = append(planExercises[l.WorkoutPlanID], byID[l.ExerciseID])
	}
	return planBlocks, planExercises, nil
}

// sessions logs four lifting days a week, and an empty log on two of the other three (the app
// creates one when the day is opened, which is most of what production's extra logs are).
func (s *largeSeeder) sessions(old, active []workm.WorkoutPlan, planBlocks map[uint][]workm.WorkoutPlanBlock, planExercises map[uint][]workm.Exercise) error {
	var logs []workm.WorkoutLog
	var lifted []bool
	n := 0
	for back := largeDays; back >= gymStart; back-- {
		day := userday.ServerToday().AddDays(-back)
		row := workm.WorkoutLog{Model: at(day, 17), Owner: s.own, Date: day}
		switch back % 7 {
		case 0, 2, 4, 5:
			plans := active
			if back > largeProgramAge {
				plans = old
			}
			row.WorkoutPlanID = &plans[n%len(plans)].ID
			n++
		case 1, 3:
		default:
			continue
		}
		logs = append(logs, row)
		lifted = append(lifted, row.WorkoutPlanID != nil)
	}
	if err := s.insert(&logs); err != nil {
		return err
	}

	var blocks []workm.WorkoutLogBlock
	for i, l := range logs {
		if !lifted[i] {
			continue
		}
		for _, pb := range planBlocks[*l.WorkoutPlanID] {
			planBlockID, done := pb.ID, l.CreatedAt
			blocks = append(blocks, workm.WorkoutLogBlock{CreatedAt: done, UpdatedAt: done, Owner: s.own, WorkoutLogID: l.ID,
				PlanBlockID: &planBlockID, Position: pb.Position, Type: pb.Type, MobilityItems: pb.MobilityItems,
				MobilityChecked: pb.MobilityItems, DoneAt: &done})
		}
	}
	if err := s.insert(&blocks); err != nil {
		return err
	}

	logByID := map[uint]workm.WorkoutLog{}
	for _, l := range logs {
		logByID[l.ID] = l
	}
	var logged []workm.LoggedExercise
	var loggedOf []workm.Exercise
	var cardios []workm.Cardio
	for i := range blocks {
		b := &blocks[i]
		l := logByID[b.WorkoutLogID]
		switch b.Type {
		case workm.BlockTypeCardio:
			cardios = append(cardios, workm.Cardio{Model: l.Model, Owner: s.own, WorkoutLogID: l.ID, LogBlockID: &b.ID, Minutes: 10 + s.rng.Intn(20), Type: "Bike"})
			cardios[len(cardios)-1].ID = 0
		case workm.BlockTypeLifts:
			for _, e := range planExercises[*l.WorkoutPlanID] {
				logged = append(logged, workm.LoggedExercise{Model: at(l.Date, 17), Owner: s.own, WorkoutLogID: l.ID, ExerciseID: e.ID, LogBlockID: &b.ID})
				loggedOf = append(loggedOf, e)
			}
		}
	}
	if err := s.insert(&cardios); err != nil {
		return err
	}
	if err := s.insert(&logged); err != nil {
		return err
	}

	var sets []workm.LoggedSet
	for i, le := range logged {
		e := loggedOf[i]
		weeksIn := (largeDays - userday.ServerToday().DaysSince(logByID[le.WorkoutLogID].Date)) / 7
		weight := float32(45 + int(e.ID%9)*10 + weeksIn/4*5)
		for n := range 2 + s.rng.Intn(2) {
			set := workm.LoggedSet{Model: le.Model, Owner: s.own, LoggedExerciseID: le.ID, ClientID: s.uuid(),
				Reps: uint(12 - n - s.rng.Intn(3)), Weight: weight}
			set.ID = 0
			if e.LoadType == workm.ExerciseLoadTypePlateLoadedWithBar {
				set.PlateSetup = &workm.PlateSetup{Base: 45, Mode: workm.PlateModePerSide, Plates: map[string]int{"45": int(weight-45) / 90, "5": int(weight-45) % 90 / 10}}
			}
			if !e.Unilateral {
				sets = append(sets, set)
				continue
			}
			left, right := workm.SideLeft, workm.SideRight
			set.Side, set.PairID = &left, set.ClientID
			other := set
			other.Side, other.ClientID = &right, s.uuid()
			sets = append(sets, set, other)
		}
	}
	return s.insert(&sets)
}

func (s *largeSeeder) diet() error {
	added := database.Creator{CreatedBy: s.own.UserID}
	extra := make([]dietm.Food, 150)
	for i := range extra {
		extra[i] = dietm.Food{Creator: added, Name: fmt.Sprintf("Sample Food %03d", i), ServingType: "g", ServingAmount: 100,
			Calories: float32(40 + s.rng.Intn(400)), Protein: float32(s.rng.Intn(30)), Fiber: float32(s.rng.Intn(8)),
			Carbs: float32(s.rng.Intn(60)), Fat: float32(s.rng.Intn(25))}
	}
	if err := s.insert(&extra); err != nil {
		return err
	}
	var foods []dietm.Food
	if err := s.tx.Order("id").Find(&foods).Error; err != nil {
		return err
	}

	saved := make([]dietm.SavedMeal, 26)
	for i := range saved {
		saved[i] = dietm.SavedMeal{Owner: s.own, Name: fmt.Sprintf("Sample Meal %02d", i)}
	}
	if err := s.insert(&saved); err != nil {
		return err
	}
	ingredients := map[uint][]dietm.SavedMealItem{}
	var savedItems []dietm.SavedMealItem
	for _, m := range saved {
		for range 3 + s.rng.Intn(3) {
			it := dietm.SavedMealItem{Owner: s.own, SavedMealID: m.ID, FoodID: foods[s.rng.Intn(len(foods))].ID, Amount: float64(1 + s.rng.Intn(3))}
			savedItems = append(savedItems, it)
			ingredients[m.ID] = append(ingredients[m.ID], it)
		}
	}
	if err := s.insert(&savedItems); err != nil {
		return err
	}

	bulkFrom, cutFrom := userday.ServerToday().AddDays(-largeDays), userday.ServerToday().AddDays(-largeProgramAge)
	bulk := dietm.Plan{Owner: s.own, Name: "Bulk", Calories: 3000, Protein: 190, Fiber: 35, Carbs: 350, Fat: 85, EffectiveFrom: &bulkFrom}
	cut := dietm.Plan{Owner: s.own, Name: "Cut", Calories: 2200, Protein: 190, Fiber: 35, Carbs: 220, Fat: 60, EffectiveFrom: &cutFrom}
	for _, p := range []*dietm.Plan{&bulk, &cut} {
		if err := s.tx.Create(p).Error; err != nil {
			return err
		}
	}

	var days []dietm.DietDay
	for back := largeDays; back >= dietStart; back-- {
		day := userday.ServerToday().AddDays(-back)
		planID := bulk.ID
		if back <= largeProgramAge {
			planID = cut.ID
		}
		days = append(days, dietm.DietDay{Model: at(day, 7), Owner: s.own, Date: day, PlanID: planID})
	}
	if err := s.insert(&days); err != nil {
		return err
	}

	// Four meals a day: two planned from saved meals and then logged, two logged directly. A
	// planned meal and its log each have their own copy of the meal, as the app writes them.
	type slot struct {
		day    dietm.DietDay
		saved  *dietm.SavedMeal
		order  int
		isPlan bool
	}
	var slots []slot
	var meals []dietm.Meal
	add := func(sl slot, name string, hour int) {
		slots = append(slots, sl)
		meals = append(meals, dietm.Meal{Model: at(sl.day.Date, hour), Owner: s.own, Name: name})
	}
	for _, d := range days {
		for order := range 2 {
			m := &saved[s.rng.Intn(len(saved))]
			add(slot{day: d, saved: m, order: order, isPlan: true}, m.Name, 7)
			add(slot{day: d, saved: m, order: order}, m.Name, 12+order*6)
		}
		add(slot{day: d}, "Breakfast", 8)
		add(slot{day: d}, "Snack", 15)
	}
	if err := s.insert(&meals); err != nil {
		return err
	}

	var items []dietm.MealItem
	var planned []dietm.PlannedMeal
	for i, sl := range slots {
		m := meals[i]
		if sl.saved != nil {
			for _, it := range ingredients[sl.saved.ID] {
				items = append(items, dietm.MealItem{Model: at(sl.day.Date, 7), Owner: s.own, MealID: m.ID, FoodID: it.FoodID, Amount: float32(it.Amount)})
			}
		} else {
			for range 2 + s.rng.Intn(3) {
				items = append(items, dietm.MealItem{Model: at(sl.day.Date, 7), Owner: s.own, MealID: m.ID, FoodID: foods[s.rng.Intn(len(foods))].ID, Amount: float32(1 + s.rng.Intn(3))})
			}
		}
		if sl.isPlan {
			planned = append(planned, dietm.PlannedMeal{Model: at(sl.day.Date, 7), Owner: s.own, DayID: sl.day.ID, MealID: m.ID,
				SavedMealID: &sl.saved.ID, Logged: true, DisplayOrder: sl.order, ClientID: s.uuid()})
		}
	}
	if err := s.insert(&items); err != nil {
		return err
	}
	if err := s.insert(&planned); err != nil {
		return err
	}

	type planKey struct {
		day   uint
		order int
	}
	plannedID := map[planKey]uint{}
	for _, p := range planned {
		plannedID[planKey{p.DayID, p.DisplayOrder}] = p.ID
	}
	var logs []dietm.DayLog
	for i, sl := range slots {
		if sl.isPlan {
			continue
		}
		l := dietm.DayLog{Model: at(sl.day.Date, 12), Owner: s.own, DayID: sl.day.ID, MealID: meals[i].ID}
		if sl.saved != nil {
			id := plannedID[planKey{sl.day.ID, sl.order}]
			l.PlannedMealID = &id
		}
		logs = append(logs, l)
	}
	return s.insert(&logs)
}

func (s *largeSeeder) tracking() error {
	var weights []weight.BodyWeightLog
	var stepLogs []steps.StepLog
	var waterLogs []water.WaterLog
	var presets []water.DrinkSizePreset
	if err := s.tx.Where("user_id = ?", s.own.UserID).Order("id").Find(&presets).Error; err != nil {
		return err
	}
	between := func(low, high float64) *float64 {
		v := low + s.rng.Float64()*(high-low)
		return &v
	}
	for back := largeDays; back >= waterStart; back-- {
		day := userday.ServerToday().AddDays(-back)
		for range 4 {
			p := presets[s.rng.Intn(len(presets))]
			waterLogs = append(waterLogs, water.WaterLog{Model: at(day, 12), Owner: s.own, Date: day, AmountOz: p.AmountOz, PresetID: &p.ID, ClientID: s.uuid()})
		}
		if back < trackingStart {
			continue
		}
		measured := day.Midnight().Add(7 * time.Hour)
		weights = append(weights, weight.BodyWeightLog{Model: at(day, 7), Owner: s.own, Date: day,
			WeightLbs: 170 + float64(largeDays-back)*0.02 + s.rng.Float64()*3, MeasuredAt: &measured,
			BMI: between(23, 27), BodyFatPct: between(15, 22), BodyFatMassLbs: between(25, 40), MusclePct: between(72, 80),
			MuscleMassLbs: between(130, 145), SkeletalMusclePct: between(48, 54), BonePct: between(3, 4), BoneMassLbs: between(6, 8),
			ProteinPct: between(17, 20), BodyWaterPct: between(55, 60), FatFreeMassLbs: between(140, 150),
			VisceralFat: between(5, 9), BMRKcal: between(1750, 1900), MetabolicAge: between(26, 32)})
		stepLogs = append(stepLogs, steps.StepLog{Model: at(day, 22), Owner: s.own, Date: day, Steps: 3000 + s.rng.Intn(11000)})
	}

	var groceries []grocery.GroceryItem
	for i := range 250 {
		day := userday.ServerToday().AddDays(-largeDays + i*largeDays/250)
		row := at(day, 10)
		done := row.CreatedAt.Add(24 * time.Hour)
		groceries = append(groceries, grocery.GroceryItem{Model: row, Owner: s.own, Name: fmt.Sprintf("Grocery item %02d", s.rng.Intn(60)),
			ClientID: s.uuid(), ListedAt: row.CreatedAt, CompletedAt: &done})
	}
	for _, rows := range []any{&weights, &stepLogs, &waterLogs, &groceries} {
		if err := s.insert(rows); err != nil {
			return err
		}
	}
	return nil
}

func (s *largeSeeder) media() error {
	types := []mediatype.Type{mediatype.Movie, mediatype.TV, mediatype.Book, mediatype.Game, mediatype.Anime, mediatype.Album}
	genres := []string{"Sci-Fi", "Drama", "Comedy", "Thriller", "Fantasy", "Crime", "Horror"}
	items := make([]mediam.MediaItem, 400)
	for i := range items {
		year := 1980 + s.rng.Intn(45)
		items[i] = mediam.MediaItem{Creator: database.Creator{CreatedBy: s.own.UserID}, Type: types[s.rng.Intn(len(types))],
			Title: fmt.Sprintf("Sample Title %03d", i), Author: fmt.Sprintf("Sample Author %02d", s.rng.Intn(80)), ReleaseYear: &year,
			Genres: genres[s.rng.Intn(len(genres))] + ", " + genres[s.rng.Intn(len(genres))],
			Synopsis: "A generated synopsis about as long as the ones a lookup brings back, so list responses weigh what they would in real use. " +
				"Two people meet, something goes wrong, and it takes the rest of the running time to put it right.",
			Source: "sample", ExternalID: fmt.Sprintf("sample/%03d", i)}
	}
	if err := s.insert(&items); err != nil {
		return err
	}

	saves := make([]mediam.UserMedia, len(items))
	priority := 100 // after the small seed's
	for i, it := range items {
		added := userday.ServerToday().AddDays(-1 - s.rng.Intn(largeDays))
		m := mediam.UserMedia{Model: at(added, 20), Owner: s.own, MediaItemID: it.ID, Status: mediam.MediaStatusCompleted}
		switch r := s.rng.Intn(10); {
		case r < 6:
			rating := float64(2+s.rng.Intn(9)) / 2
			finished := m.CreatedAt
			m.Rating, m.FinishedAt, m.TimesConsumed, m.Favorite = &rating, &finished, 1, s.rng.Intn(8) == 0
		case r < 9:
			rank := priority
			m.Status, m.Priority = mediam.MediaStatusPlanned, &rank
			priority++
		default:
			m.Status = mediam.MediaStatuses[1+2*s.rng.Intn(2)]
		}
		saves[i] = m
	}
	if err := s.insert(&saves); err != nil {
		return err
	}

	// Each completed item is compared with the next two of its type.
	byType := map[mediatype.Type][]uint{}
	for i, m := range saves {
		if m.Status == mediam.MediaStatusCompleted {
			byType[items[i].Type] = append(byType[items[i].Type], m.ID)
		}
	}
	var comparisons []mediam.MediaComparison
	for _, t := range types {
		ids := byType[t]
		for i, left := range ids {
			for _, right := range ids[i+1 : min(i+3, len(ids))] {
				outcome := mediam.OutcomeLeft
				if s.rng.Intn(4) == 0 {
					outcome = mediam.OutcomeRight
				}
				comparisons = append(comparisons, mediam.MediaComparison{Owner: s.own, LeftID: left, RightID: right, Outcome: outcome})
			}
		}
	}
	return s.insert(&comparisons)
}
