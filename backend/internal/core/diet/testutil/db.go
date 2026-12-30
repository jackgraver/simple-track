package testutil

import (
	"context"
	"testing"

	"be-simpletracker/internal/clock"
	"be-simpletracker/internal/core/diet"
	progressmodels "be-simpletracker/internal/core/progress/models"
	"be-simpletracker/internal/database"
	"be-simpletracker/internal/userday"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

// UserID is the account every seed row here belongs to, and the one Ctx acts as.
const UserID uint = 1

var owner = database.Owner{UserID: UserID}

// Ctx is a request-shaped context for the test user on db (SQLite module tests).
func Ctx(db *gorm.DB) context.Context {
	return database.WithIdentity(database.WithDB(context.Background(), db), database.Identity{UserID: UserID})
}

// CtxAs is Ctx for another user.
func CtxAs(db *gorm.DB, uid uint) context.Context {
	return database.WithIdentity(database.WithDB(context.Background(), db), database.Identity{UserID: uid})
}

func SetupTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(
		&diet.Plan{},
		&diet.DietDay{},
		&diet.Meal{},
		&diet.MealItem{},
		&diet.SavedMeal{},
		&diet.SavedMealItem{},
		&diet.PlannedMeal{},
		&diet.DayLog{},
		&diet.Food{},
		&diet.FoodTag{},
		&diet.CompositeFood{},
		&diet.CompositeFoodItem{},
		&progressmodels.Settings{},
	); err != nil {
		t.Fatal(err)
	}
	// The food name uniques of migration 0065: partial indexes gorm tags can't express.
	for _, stmt := range []string{
		"CREATE UNIQUE INDEX uq_foods_global_name ON foods (name) WHERE is_global AND deleted_at IS NULL",
		"CREATE UNIQUE INDEX uq_foods_private_name ON foods (created_by, name) WHERE NOT is_global AND deleted_at IS NULL",
	} {
		if err := db.Exec(stmt).Error; err != nil {
			t.Fatal(err)
		}
	}
	return db
}

func SeedPlan(t *testing.T, db *gorm.DB, name string) diet.Plan {
	t.Helper()
	p := diet.Plan{
		Owner:    owner,
		Name:     name,
		Calories: 2000,
		Protein:  150,
		Fiber:    30,
		Carbs:    200,
		Fat:      65,
	}
	if err := db.Create(&p).Error; err != nil {
		t.Fatal(err)
	}
	return p
}

func SeedFood(t *testing.T, db *gorm.DB, name string, macros diet.Food) diet.Food {
	t.Helper()
	f := macros
	f.CreatedBy = UserID
	f.Name = name
	f.ServingType = "g"
	f.ServingAmount = 100
	if err := db.Create(&f).Error; err != nil {
		t.Fatal(err)
	}
	return f
}

func SeedDay(t *testing.T, db *gorm.DB, date clock.Day, planID uint) diet.DietDay {
	t.Helper()
	d := diet.DietDay{
		Owner:  owner,
		Date:   date,
		PlanID: planID,
	}
	if err := db.Create(&d).Error; err != nil {
		t.Fatal(err)
	}
	return d
}

func SeedMeal(t *testing.T, db *gorm.DB, name string, foodID uint, amount float32) diet.Meal {
	t.Helper()
	m := diet.Meal{
		Owner: owner,
		Name:  name,
		Items: []diet.MealItem{{
			Owner:  owner,
			FoodID: foodID,
			Amount: amount,
		}},
	}
	if err := db.Create(&m).Error; err != nil {
		t.Fatal(err)
	}
	return m
}

func SeedSavedMeal(t *testing.T, db *gorm.DB, name string, foodID uint) diet.SavedMeal {
	t.Helper()
	sm := diet.SavedMeal{
		Owner: owner,
		Name:  name,
		Items: []diet.SavedMealItem{{
			Owner:  owner,
			FoodID: foodID,
			Amount: 1,
		}},
	}
	if err := db.Create(&sm).Error; err != nil {
		t.Fatal(err)
	}
	return sm
}

func SeedDayLog(t *testing.T, db *gorm.DB, dayID, mealID uint) diet.DayLog {
	t.Helper()
	dl := diet.DayLog{Owner: owner, DayID: dayID, MealID: mealID}
	if err := db.Create(&dl).Error; err != nil {
		t.Fatal(err)
	}
	return dl
}

func SeedPlannedMeal(t *testing.T, db *gorm.DB, dayID, mealID uint, order int, logged bool) diet.PlannedMeal {
	t.Helper()
	pm := diet.PlannedMeal{
		Owner:        owner,
		DayID:        dayID,
		MealID:       mealID,
		Logged:       logged,
		DisplayOrder: order,
	}
	if err := db.Create(&pm).Error; err != nil {
		t.Fatal(err)
	}
	return pm
}

// Day is offset days before today for a user with no saved zone.
func Day(offset int) clock.Day { return userday.ServerToday().AddDays(-offset) }

func Today() clock.Day { return Day(0) }

func DefaultMacros() diet.Food {
	return diet.Food{
		Calories: 100,
		Protein:  10,
		Fiber:    2,
		Carbs:    12,
		Fat:      3,
	}
}

// SeedPlannedFromSaved is an unlogged planned meal that came from a saved meal.
func SeedPlannedFromSaved(t *testing.T, db *gorm.DB, dayID, mealID, savedMealID uint) diet.PlannedMeal {
	t.Helper()
	pm := diet.PlannedMeal{Owner: owner, DayID: dayID, MealID: mealID, SavedMealID: &savedMealID}
	if err := db.Create(&pm).Error; err != nil {
		t.Fatal(err)
	}
	return pm
}
