package facts

import (
	"context"
	"math"
	"testing"
	"time"

	"be-simpletracker/internal/clock"
	dietm "be-simpletracker/internal/core/diet"
	"be-simpletracker/internal/core/progress/engine"
	workm "be-simpletracker/internal/core/workout/models"
	"be-simpletracker/internal/core/workout/steps"
	"be-simpletracker/internal/core/workout/weight"
	"be-simpletracker/internal/database"
	"be-simpletracker/internal/database/twousers"

	"gorm.io/gorm/clause"
)

func localDay(t *testing.T, s string) time.Time {
	t.Helper()
	d, err := clock.ParseDay(s)
	if err != nil {
		t.Fatal(err)
	}
	return time.Date(d.Time().Year(), d.Time().Month(), d.Time().Day(), 0, 0, 0, 0, time.Local)
}

type seeder struct {
	t  *testing.T
	h  *twousers.Harness
	u  twousers.User
	ex map[string]uint
}

func (s seeder) create(row any) {
	s.t.Helper()
	if err := s.h.Owner.Omit(clause.Associations).Create(row).Error; err != nil {
		s.t.Fatal(err)
	}
}

func (s seeder) owner() database.Owner { return database.Owner{UserID: s.u.ID} }

func (s seeder) workout(date string, cardio int, lifts map[string][]workm.LoggedSet) {
	s.t.Helper()
	log := workm.WorkoutLog{Owner: s.owner(), Date: clock.DayOf(localDay(s.t, date))}
	s.create(&log)
	for name, sets := range lifts {
		le := workm.LoggedExercise{Owner: s.owner(), WorkoutLogID: log.ID, ExerciseID: s.ex[name]}
		s.create(&le)
		for _, set := range sets {
			set.Owner, set.LoggedExerciseID = s.owner(), le.ID
			s.create(&set)
		}
	}
	if cardio > 0 {
		s.create(&workm.Cardio{Owner: s.owner(), WorkoutLogID: log.ID, Minutes: cardio, Type: "Bike"})
	}
}

func set(w float32, reps uint) workm.LoggedSet { return workm.LoggedSet{Weight: w, Reps: reps} }

func side(w float32, reps uint, side, id, pair string) workm.LoggedSet {
	return workm.LoggedSet{Weight: w, Reps: reps, Side: &side, ClientID: &id, PairID: &pair}
}

func (s seeder) food(name string, cal, protein float32) uint {
	f := dietm.Food{Creator: database.Creator{CreatedBy: s.h.Admin.ID}, IsGlobal: true, Name: name, ServingType: "g", ServingAmount: 100, Calories: cal, Protein: protein}
	s.create(&f)
	return f.ID
}

func (s seeder) meal(items map[uint]float32) uint {
	m := dietm.Meal{Owner: s.owner(), Name: "Meal"}
	s.create(&m)
	for food, amount := range items {
		s.create(&dietm.MealItem{Owner: s.owner(), MealID: m.ID, FoodID: food, Amount: amount})
	}
	return m.ID
}

func TestRawSource_loadsTheUsersOwnFacts(t *testing.T) {
	zone, err := time.LoadLocation("America/Toronto")
	if err != nil {
		t.Skip("no tz database")
	}
	prev := time.Local
	time.Local = zone
	t.Cleanup(func() { time.Local = prev })

	h := twousers.New(t)
	ex := map[string]uint{}
	for _, name := range []string{"Bench Press", "Dumbbell Curl", "Row"} {
		e := workm.Exercise{Creator: database.Creator{CreatedBy: h.Admin.ID}, Name: name, LoadType: workm.ExerciseLoadTypeFreeWeights, RepRollover: 12}
		if err := h.Owner.Omit(clause.Associations).Create(&e).Error; err != nil {
			t.Fatal(err)
		}
		ex[name] = e.ID
	}
	alice := seeder{t, h, h.Alice, ex}
	bob := seeder{t, h, h.Bob, ex}

	for _, s := range []seeder{alice, bob} {
		scale := float64(1)
		if s.u.ID == h.Bob.ID {
			scale = 2
		}
		s.create(&weight.BodyWeightLog{Owner: s.owner(), Date: clock.DayOf(localDay(t, "2026-11-23")), WeightLbs: 180.5 * scale})
		s.create(&steps.StepLog{Owner: s.owner(), Date: clock.DayOf(localDay(t, "2026-11-24")), Steps: int(9000 * scale)})
		s.workout("2026-11-24", 0, map[string][]workm.LoggedSet{"Bench Press": {set(135, 5), set(155, 5)}})
	}
	alice.create(&weight.BodyWeightLog{Owner: alice.owner(), Date: clock.DayOf(localDay(t, "2026-11-25")), WeightLbs: 180})
	alice.create(&weight.BodyWeightLog{Owner: alice.owner(), Date: clock.DayOf(localDay(t, "2026-11-26")), WeightLbs: 179})
	// Just outside the window on both sides.
	alice.create(&weight.BodyWeightLog{Owner: alice.owner(), Date: clock.DayOf(localDay(t, "2026-11-22")), WeightLbs: 1})
	alice.create(&weight.BodyWeightLog{Owner: alice.owner(), Date: clock.DayOf(localDay(t, "2026-11-30")), WeightLbs: 1})

	alice.workout("2026-09-10", 0, map[string][]workm.LoggedSet{"Bench Press": {set(100, 5)}})
	alice.workout("2026-12-05", 0, map[string][]workm.LoggedSet{"Bench Press": {set(300, 1)}})
	alice.workout("2026-11-26", 20, nil)
	alice.workout("2026-11-27", 0, nil)
	alice.workout("2026-11-28", 0, map[string][]workm.LoggedSet{"Dumbbell Curl": {
		side(30, 8, "left", "11111111-1111-1111-1111-111111111111", "11111111-1111-1111-1111-111111111111"),
		side(25, 8, "right", "22222222-2222-2222-2222-222222222222", "11111111-1111-1111-1111-111111111111"),
	}})
	alice.workout("2026-11-29", 0, map[string][]workm.LoggedSet{"Row": {set(100, 10)}})
	bob.workout("2026-11-25", 45, map[string][]workm.LoggedSet{"Bench Press": {set(300, 3)}})

	eff := func(d string) *clock.Day { day := clock.DayOf(localDay(t, d)); return &day }
	planA := dietm.Plan{Owner: alice.owner(), Name: "A", Calories: 2500, Protein: 180, EffectiveFrom: eff("2026-11-01")}
	alice.create(&planA)
	alice.create(&dietm.Plan{Owner: alice.owner(), Name: "B", Calories: 2300, Protein: 190, EffectiveFrom: eff("2026-11-26")})
	planBob := dietm.Plan{Owner: bob.owner(), Name: "Bob", Calories: 1000, Protein: 50, EffectiveFrom: eff("2026-01-01")}
	bob.create(&planBob)

	chicken, rice := alice.food("Chicken", 165, 31), alice.food("Rice", 130, 2.5)
	logMeal := func(s seeder, plan uint, date string, meals ...map[uint]float32) {
		day := dietm.DietDay{Owner: s.owner(), Date: clock.DayOf(localDay(t, date)), PlanID: plan}
		s.create(&day)
		for _, items := range meals {
			s.create(&dietm.DayLog{Owner: s.owner(), DayID: day.ID, MealID: s.meal(items)})
		}
	}
	logMeal(alice, planA.ID, "2026-11-23", map[uint]float32{chicken: 2, rice: 3}, map[uint]float32{rice: 1})
	logMeal(alice, planA.ID, "2026-11-24")
	logMeal(alice, planA.ID, "2026-11-27", map[uint]float32{})
	deletedItem := dietm.MealItem{Owner: alice.owner(), MealID: alice.meal(nil), FoodID: chicken, Amount: 5}
	alice.create(&deletedItem)
	day := dietm.DietDay{Owner: alice.owner(), Date: clock.DayOf(localDay(t, "2026-11-28")), PlanID: planA.ID}
	alice.create(&day)
	alice.create(&dietm.DayLog{Owner: alice.owner(), DayID: day.ID, MealID: deletedItem.MealID})
	logMeal(bob, planBob.ID, "2026-11-23", map[uint]float32{chicken: 10})

	alice.workout("2026-11-25", 0, map[string][]workm.LoggedSet{"Bench Press": {set(500, 5)}})
	for _, err := range []error{
		h.Owner.Delete(&deletedItem).Error,
		h.Owner.Where("weight = 500").Delete(&workm.LoggedSet{}).Error,
	} {
		if err != nil {
			t.Fatal(err)
		}
	}

	from, _ := clock.ParseDay("2026-11-23")
	to, _ := clock.ParseDay("2026-11-29")
	loadFor := func(u twousers.User, ids ...uint) engine.Facts {
		t.Helper()
		var f engine.Facts
		if err := h.Run(u, func(ctx context.Context) error {
			var err error
			f, err = NewRawSource().Load(ctx, from, to, ids)
			return err
		}); err != nil {
			t.Fatal(err)
		}
		return f
	}
	got := loadFor(h.Alice, ex["Bench Press"], ex["Dumbbell Curl"])

	if len(got.Days) != 7 || got.Days[0].Date.String() != "2026-11-23" || got.Days[6].Date.String() != "2026-11-29" {
		t.Fatalf("days: %d", len(got.Days))
	}
	d := got.Days
	wantWeight := map[int]float64{0: 180.5, 2: 180, 3: 179}
	for i := range d {
		w, ok := wantWeight[i]
		switch {
		case ok && (d[i].WeightLbs == nil || *d[i].WeightLbs != w):
			t.Errorf("day %d weight = %v, want %v", i, d[i].WeightLbs, w)
		case !ok && d[i].WeightLbs != nil:
			t.Errorf("day %d weight = %v, want none", i, *d[i].WeightLbs)
		}
	}
	if d[1].Steps == nil || *d[1].Steps != 9000 || d[0].Steps != nil {
		t.Errorf("steps: %v %v", d[0].Steps, d[1].Steps)
	}
	if want := []int{0, 1, 0, 1, 0, 1, 1}; !equalInts(sessions(d), want) {
		t.Errorf("sessions = %v, want %v", sessions(d), want)
	}
	if d[3].CardioMinutes != 20 || d[1].CardioMinutes != 0 {
		t.Errorf("cardio: %d %d", d[3].CardioMinutes, d[1].CardioMinutes)
	}
	for i, want := range []float64{2500, 2500, 2500, 2300, 2300, 2300, 2300} {
		if d[i].KcalTarget == nil || *d[i].KcalTarget != want {
			t.Errorf("day %d kcal target = %v, want %v", i, d[i].KcalTarget, want)
		}
	}
	if d[6].ProteinTarget == nil || *d[6].ProteinTarget != 190 || *d[0].ProteinTarget != 180 {
		t.Errorf("protein targets: %v %v", d[0].ProteinTarget, d[6].ProteinTarget)
	}
	if d[0].KcalLogged == nil || math.Abs(*d[0].KcalLogged-(2*165+3*130+130)) > 0.01 ||
		math.Abs(*d[0].ProteinLogged-(2*31+3*2.5+2.5)) > 0.01 {
		t.Errorf("day 0 logged: %v kcal, %v protein", d[0].KcalLogged, d[0].ProteinLogged)
	}
	if d[1].KcalLogged != nil || d[2].KcalLogged != nil {
		t.Errorf("days without a logged meal have no kcal: %v %v", d[1].KcalLogged, d[2].KcalLogged)
	}

	for _, i := range []int{4, 5} {
		if d[i].KcalLogged == nil || *d[i].KcalLogged != 0 {
			t.Errorf("day %d: a logged meal with no (live) items is 0 kcal, got %v", i, d[i].KcalLogged)
		}
	}

	byExercise := map[uint][]engine.LiftSession{}
	for _, l := range got.Lifts {
		byExercise[l.ExerciseID] = append(byExercise[l.ExerciseID], l)
	}
	bench := byExercise[ex["Bench Press"]]
	if len(bench) != 2 || bench[0].Date.String() != "2026-09-10" || bench[1].Date.String() != "2026-11-24" ||
		len(bench[1].Sets) != 2 || bench[1].Sets[1] != (engine.Set{WeightLbs: 155, Reps: 5}) {
		t.Errorf("bench sessions (all history up to the end, not Bob's, not after): %+v", bench)
	}
	curl := byExercise[ex["Dumbbell Curl"]]
	if len(curl) != 1 || len(curl[0].Sets) != 1 || curl[0].Sets[0] != (engine.Set{WeightLbs: 25, Reps: 8}) {
		t.Errorf("unilateral curl reduced to the weaker side: %+v", curl)
	}
	if len(byExercise) != 2 {
		t.Errorf("lifts of other exercises: %+v", byExercise)
	}

	if f := loadFor(h.Alice); len(f.Lifts) != 0 {
		t.Errorf("no goal exercises, got %d lift sessions", len(f.Lifts))
	}

	b := loadFor(h.Bob, ex["Bench Press"])
	if *b.Days[0].WeightLbs != 361 || *b.Days[1].Steps != 18000 || b.Days[2].WeightLbs != nil {
		t.Errorf("Bob's weights/steps: %+v", b.Days[:3])
	}
	if want := []int{0, 1, 1, 0, 0, 0, 0}; !equalInts(sessions(b.Days), want) || b.Days[2].CardioMinutes != 45 {
		t.Errorf("Bob's sessions %v, cardio %d", sessions(b.Days), b.Days[2].CardioMinutes)
	}
	if *b.Days[0].KcalTarget != 1000 || *b.Days[0].KcalLogged != 1650 {
		t.Errorf("Bob's diet: %v %v", b.Days[0].KcalTarget, b.Days[0].KcalLogged)
	}
	if len(b.Lifts) != 2 || b.Lifts[0].Date.String() != "2026-11-24" || b.Lifts[1].Date.String() != "2026-11-25" || b.Lifts[1].Sets[0].WeightLbs != 300 {
		t.Errorf("Bob's lifts: %+v", b.Lifts)
	}
}

func sessions(d []engine.DailyFacts) []int {
	out := make([]int, len(d))
	for i := range d {
		out[i] = d[i].Sessions
	}
	return out
}

func equalInts(a, b []int) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
