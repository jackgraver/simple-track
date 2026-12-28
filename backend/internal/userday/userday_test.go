package userday_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"be-simpletracker/internal/clock"
	"be-simpletracker/internal/core/progress/models"
	"be-simpletracker/internal/core/workout/testutil"
	"be-simpletracker/internal/database"
	"be-simpletracker/internal/userday"
)

func setClock(t *testing.T, at string) {
	t.Helper()
	now, err := time.Parse(time.RFC3339, at)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(clock.Reset)
	clock.Set(now)
}

func TestTodayUsesTheSavedZoneAndDayStart(t *testing.T) {
	db := testutil.SetupTestDB(t)
	ctx := testutil.Ctx(db)
	if err := db.Create(&models.Settings{WeekStartsOn: 1, Timezone: "Asia/Tokyo"}).Error; err != nil {
		t.Fatal(err)
	}
	for at, want := range map[string]string{
		"2026-01-15T18:59:00Z": "2026-01-15", // 03:59 on the 16th in Tokyo
		"2026-01-15T19:01:00Z": "2026-01-16", // 04:01
	} {
		setClock(t, at)
		got, err := userday.Today(ctx)
		if err != nil || got.String() != want {
			t.Errorf("Today at %s = %v, %v, want %s", at, got, err, want)
		}
	}
}

func TestDayFollowsTheSignedInUserNotTheOwner(t *testing.T) {
	db := testutil.SetupTestDB(t)
	if err := db.Create(&models.Settings{WeekStartsOn: 1, Timezone: "Asia/Tokyo"}).Error; err != nil {
		t.Fatal(err)
	}
	viewer := database.WithIdentity(database.WithDB(context.Background(), db),
		database.Identity{UserID: 2, OwnerID: testutil.Identity.UserID})
	if loc, err := userday.Zone(viewer); err != nil || loc != time.Local {
		t.Errorf("viewer's zone = %v, %v, want the server's", loc, err)
	}
	if _, err := userday.Zone(database.WithDB(context.Background(), db)); !errors.Is(err, database.ErrNoIdentity) {
		t.Errorf("no user: %v, want ErrNoIdentity", err)
	}
}
