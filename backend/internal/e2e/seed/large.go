package seed

import (
	"fmt"
	"math"
	"time"

	"be-simpletracker/internal/clock"
	authm "be-simpletracker/internal/core/auth/models"
	dietm "be-simpletracker/internal/core/diet"
	"be-simpletracker/internal/core/diet/grocery"
	mediam "be-simpletracker/internal/core/media"
	"be-simpletracker/internal/core/media/mediatype"
	moneym "be-simpletracker/internal/core/money"
	workm "be-simpletracker/internal/core/workout/models"
	"be-simpletracker/internal/core/workout/steps"
	"be-simpletracker/internal/core/workout/weight"
	"be-simpletracker/internal/database"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// Profiles are extra data layered on the base seed, for scale and edge-case tests (TASKS C3).
// Apply one after Reset (POST /__e2e/seed/<profile>, or `e2eseed -profile <name>`).
var Profiles = map[string]func(*gorm.DB) error{
	"large": Large,
}

// LargeDays is how far back the large profile's history goes from EpochDay.
const LargeDays = 730

// devUser is the seeded login's ID. The seed runs on the owner role with no request identity, so
// owned rows get their user_id from here (database.Owner's create hook accepts a preset owner then).
func devUser(tx *gorm.DB) (database.Owner, error) {
	var u authm.User
	if err := tx.Where("username = ?", Username).First(&u).Error; err != nil {
		return database.Owner{}, fmt.Errorf("seeded user %q: %w", Username, err)
	}
	return database.Owner{UserID: u.ID}, nil
}

// Large adds two years of history in every module, plus awkward values the UI must survive:
// unicode and very long names, fractional weights, zero and very large numbers.
// Deterministic: no randomness, everything derived from the day index.
func Large(db *gorm.DB) error {
	return db.Transaction(func(tx *gorm.DB) error {
		for _, f := range []func(*gorm.DB) error{largeGym, largeDiet, largeTracking, largeMedia, largeMoney, largeGrocery} {
			if err := f(tx); err != nil {
				return err
			}
		}
		return nil
	})
}

func day(back int) time.Time { return EpochDay().AddDate(0, 0, -back) }

const batch = 500

func largeGym(tx *gorm.DB) error {
	o, err := devUser(tx)
	if err != nil {
		return err
	}
	var plans []workm.WorkoutPlan
	if err := tx.Order("id").Find(&plans).Error; err != nil {
		return err
	}
	var pes []workm.WorkoutPlanExercise
	if err := tx.Order("workout_plan_id, display_order").Find(&pes).Error; err != nil {
		return err
	}
	byPlan := map[uint][]uint{}
	liftsBlock := map[uint]*uint{}
	for _, pe := range pes {
		byPlan[pe.WorkoutPlanID] = append(byPlan[pe.WorkoutPlanID], pe.ExerciseID)
		liftsBlock[pe.WorkoutPlanID] = pe.BlockID
	}
	byWeekday := map[time.Weekday]workm.WorkoutPlan{}
	for _, p := range plans {
		if p.DayOfWeek != nil {
			byWeekday[time.Weekday(*p.DayOfWeek)] = p
		}
	}

	// Every scheduled day before today, except every 9th session (missed days).
	var logs []workm.WorkoutLog
	session := 0
	for back := LargeDays; back >= 1; back-- {
		p, ok := byWeekday[day(back).Weekday()]
		if !ok {
			continue
		}
		session++
		if session%9 == 0 {
			continue
		}
		id := p.ID
		logs = append(logs, workm.WorkoutLog{Owner: o, Date: clock.DayOf(day(back)), WorkoutPlanID: &id})
	}
	if err := tx.CreateInBatches(&logs, batch).Error; err != nil {
		return fmt.Errorf("workout logs: %w", err)
	}

	blocks := make([]workm.WorkoutLogBlock, 0, len(logs))
	for _, l := range logs {
		done := l.Date.Midnight()
		blocks = append(blocks, workm.WorkoutLogBlock{Owner: o, WorkoutLogID: l.ID, PlanBlockID: liftsBlock[*l.WorkoutPlanID],
			Position: 0, Type: workm.BlockTypeLifts, DoneAt: &done})
	}
	if err := tx.CreateInBatches(&blocks, batch).Error; err != nil {
		return fmt.Errorf("workout log blocks: %w", err)
	}

	var les []workm.LoggedExercise
	for i, l := range logs {
		for _, ex := range byPlan[*l.WorkoutPlanID] {
			les = append(les, workm.LoggedExercise{Owner: o, WorkoutLogID: l.ID, LogBlockID: &blocks[i].ID, ExerciseID: ex})
		}
	}
	if err := tx.CreateInBatches(&les, batch).Error; err != nil {
		return fmt.Errorf("logged exercises: %w", err)
	}

	sets := make([]workm.LoggedSet, 0, len(les)*3)
	for i, le := range les {
		// Slow progression in 2.5 lb steps, with a deload every ~3 months.
		base := float32(45+int(le.ExerciseID)*10) + 2.5*float32((i/len(byWeekday))%40)
		for s := 0; s < 3; s++ {
			sets = append(sets, workm.LoggedSet{Owner: o, LoggedExerciseID: le.ID, Reps: uint(10 - s), Weight: base})
		}
	}
	// Edge values on the oldest session: a zero-weight set and a very heavy one.
	if len(sets) >= 2 {
		sets[0].Weight, sets[0].Reps = 0, 25
		sets[1].Weight, sets[1].Reps = 1000, 1
	}
	if err := tx.CreateInBatches(&sets, batch).Error; err != nil {
		return fmt.Errorf("logged sets: %w", err)
	}
	return nil
}

func largeDiet(tx *gorm.DB) error {
	owner, err := devUser(tx)
	if err != nil {
		return err
	}
	added := database.Creator{CreatedBy: owner.UserID}
	odd := []dietm.Food{
		{Creator: added, IsGlobal: true, Name: "Crème fraîche 🥛", ServingType: "g", ServingAmount: 30, Calories: 101, Protein: 0.6, Fat: 10.8},
		{Creator: added, IsGlobal: true, Name: "Extra-long food name that keeps going to check wrapping and truncation in every list", ServingType: "each", ServingAmount: 1, Calories: 250, Protein: 12},
		{Creator: added, IsGlobal: true, Name: "Water (zero calories)", ServingType: "ml", ServingAmount: 250, Calories: 0},
		{Creator: added, IsGlobal: true, Name: "Bulk shake", ServingType: "scoop", ServingAmount: 1, Calories: 1850, Protein: 110, Carbs: 250, Fat: 40},
	}
	if err := tx.Create(&odd).Error; err != nil {
		return err
	}
	var foods []dietm.Food
	if err := tx.Order("id").Limit(8).Find(&foods).Error; err != nil {
		return err
	}
	var plan dietm.Plan
	if err := tx.First(&plan).Error; err != nil {
		return err
	}

	days := make([]dietm.DietDay, 0, LargeDays)
	for back := LargeDays; back >= 1; back-- {
		days = append(days, dietm.DietDay{Owner: owner, Date: clock.DayOf(day(back)), PlanID: plan.ID})
	}
	if err := tx.CreateInBatches(&days, batch).Error; err != nil {
		return fmt.Errorf("diet days: %w", err)
	}
	meals := make([]dietm.Meal, 0, len(days))
	for i := range days {
		a, b := foods[i%len(foods)], foods[(i+3)%len(foods)]
		meals = append(meals, dietm.Meal{Owner: owner, Name: "Lunch", Items: []dietm.MealItem{
			{Owner: owner, FoodID: a.ID, Amount: 1 + float32(i%3)}, {Owner: owner, FoodID: b.ID, Amount: 1.5},
		}})
	}
	if err := tx.CreateInBatches(&meals, batch).Error; err != nil {
		return fmt.Errorf("meals: %w", err)
	}
	logs := make([]dietm.DayLog, len(days))
	for i := range days {
		logs[i] = dietm.DayLog{Owner: owner, DayID: days[i].ID, MealID: meals[i].ID}
	}
	return tx.CreateInBatches(&logs, batch).Error
}

func largeTracking(tx *gorm.DB) error {
	owner, err := devUser(tx)
	if err != nil {
		return err
	}
	ws := make([]weight.BodyWeightLog, 0, LargeDays)
	ss := make([]steps.StepLog, 0, LargeDays)
	for back := LargeDays; back >= 0; back-- {
		// A slow cut, a bulk, and day-to-day noise; deterministic.
		w := 190 - 12*math.Sin(float64(back)/120) + float64(back%5)*0.3
		if back%11 != 0 { // gaps: not every day is weighed
			ws = append(ws, weight.BodyWeightLog{Owner: owner, Date: clock.DayOf(day(back)), WeightLbs: math.Round(w*10) / 10})
		}
		n := 2000 + (back*7919)%14000
		if back%97 == 0 {
			n = 0
		}
		if back%101 == 0 {
			n = 48000
		}
		ss = append(ss, steps.StepLog{Owner: owner, Date: clock.DayOf(day(back)), Steps: n})
	}
	if err := tx.CreateInBatches(&ws, batch).Error; err != nil {
		return err
	}
	return tx.CreateInBatches(&ss, batch).Error
}

func largeMedia(tx *gorm.DB) error {
	// The catalog and the saves belong to the login the specs use.
	var user authm.User
	if err := tx.Where("username = ?", Username).First(&user).Error; err != nil {
		return err
	}
	types := []mediatype.Type{mediatype.Movie, mediatype.TV, mediatype.Book, mediatype.Game, mediatype.Anime, mediatype.Album}
	statuses := []mediam.MediaStatus{mediam.MediaStatusPlanned, mediam.MediaStatusInProgress, mediam.MediaStatusCompleted, mediam.MediaStatusOnHold, mediam.MediaStatusDropped}
	items := make([]mediam.MediaItem, 0, 300)
	saves := make([]mediam.UserMedia, 0, 300)
	for i := 0; i < 300; i++ {
		year := 1950 + i%75
		items = append(items, mediam.MediaItem{
			Creator: database.Creator{CreatedBy: user.ID},
			Type:    types[i%len(types)], Title: fmt.Sprintf("Title %03d", i), Author: fmt.Sprintf("Creator %d", i%40),
			ReleaseYear: &year, Genres: "Drama",
		})
		save := mediam.UserMedia{Owner: database.Owner{UserID: user.ID}, Status: statuses[i%len(statuses)], Favorite: i%17 == 0}
		if save.Status == mediam.MediaStatusCompleted {
			r := float64(1+i%10) / 2
			save.Rating = &r
		}
		saves = append(saves, save)
	}
	items[0].Title = "Amélie: Le Fabuleux Destin d’Amélie Poulain 🎬"
	items[1].Title = "A very long title that goes on and on to check how cards and rows cope with overflow"
	if err := tx.Omit(clause.Associations).CreateInBatches(&items, batch).Error; err != nil {
		return err
	}
	for i := range saves {
		saves[i].MediaItemID = items[i].ID
	}
	return tx.Omit(clause.Associations).CreateInBatches(&saves, batch).Error
}

// seedOwner is the seeded login's ID: the owner of every owned row the profiles add. The seed
// runs on the owner role with no request identity, so rows carry their user_id by hand.
func seedOwner(tx *gorm.DB) (database.Owner, error) {
	var user authm.User
	if err := tx.Select("id").Where("username = ?", Username).First(&user).Error; err != nil {
		return database.Owner{}, fmt.Errorf("seed login %q: %w", Username, err)
	}
	return database.Owner{UserID: user.ID}, nil
}

func largeMoney(tx *gorm.DB) error {
	own, err := seedOwner(tx)
	if err != nil {
		return err
	}
	accts := []moneym.Account{
		{Owner: own, Name: "Everyday Chequing", Kind: moneym.AccountKindChequing, Institution: "Sample Bank", CurrentBalance: 3200},
		{Owner: own, Name: "Savings", Kind: moneym.AccountKindSavings, Institution: "Sample Bank", CurrentBalance: 12000},
		{Owner: own, Name: "Brokerage", Kind: moneym.AccountKindInvestment, Institution: "Sample Brokerage", CurrentBalance: 1_250_000.55},
		{Owner: own, Name: "Overdrawn", Kind: moneym.AccountKindChequing, Institution: "Sample Bank", CurrentBalance: -420.10},
	}
	if err := tx.Create(&accts).Error; err != nil {
		return err
	}
	var bals []moneym.AccountBalance
	var txs []moneym.AccountTransaction
	for _, a := range accts {
		for m := 24; m >= 0; m-- {
			bals = append(bals, moneym.AccountBalance{Owner: own, AccountID: a.ID, Date: EpochDay().AddDate(0, -m, 0), Balance: a.CurrentBalance - float64(m)*137.5})
		}
	}
	for m := 24; m >= 1; m-- {
		txs = append(txs, moneym.AccountTransaction{Owner: own, AccountID: accts[2].ID, Kind: moneym.TransactionDeposit, Amount: 500, Date: EpochDay().AddDate(0, -m, 0), Note: "Monthly contribution"})
	}
	if err := tx.CreateInBatches(&bals, batch).Error; err != nil {
		return err
	}
	return tx.CreateInBatches(&txs, batch).Error
}

func largeGrocery(tx *gorm.DB) error {
	owner, err := devUser(tx)
	if err != nil {
		return err
	}
	items := make([]grocery.GroceryItem, 0, 150)
	for i := 0; i < 150; i++ {
		it := grocery.GroceryItem{Owner: owner, Name: fmt.Sprintf("Item %03d", i)}
		if i%3 != 0 { // most are history (completed), which feeds suggestions
			t := day(i % 60)
			it.CompletedAt = &t
		}
		items = append(items, it)
	}
	items[0].Name = "Jalapeño 🌶️ (fresh, not pickled, the big ones from the corner store)"
	return tx.CreateInBatches(&items, batch).Error
}
