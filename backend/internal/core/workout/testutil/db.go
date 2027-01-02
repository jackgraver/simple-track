package testutil

import (
	"be-simpletracker/internal/core/workout/models"
	"be-simpletracker/internal/database"
	"be-simpletracker/internal/database/pgtest"
	"context"
	"testing"

	"gorm.io/gorm"
)

// Identity is the user module tests act as: the admin, user 1, like the dev login.
var Identity = database.Identity{UserID: 1, IsAdmin: true}

// Ctx is a request-like context for db acting as Identity. There is no request
// transaction, so the identity is set by hand.
func Ctx(db *gorm.DB) context.Context {
	return database.WithIdentity(database.WithDB(context.Background(), db), Identity)
}

// SetupTestDB returns a migrated database seen by Identity (pgtest.UserDB), with an active program.
// Its statements already carry Identity, so rows created straight through it are stamped for
// user 1 (the Owner and Creator hooks).
func SetupTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	db := pgtest.UserDB(t, Identity.IsAdmin).WithContext(database.WithIdentity(context.Background(), Identity))
	if err := db.Create(&models.WorkoutProgram{Name: "Test Program", IsActive: true}).Error; err != nil {
		t.Fatal(err)
	}
	return db
}
