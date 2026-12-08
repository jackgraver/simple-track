package database_test

import (
	"context"
	"errors"
	"testing"

	"be-simpletracker/internal/database"
	"be-simpletracker/internal/database/twousers"
)

func TestRunAs_appliesRLSAndRollsBack(t *testing.T) {
	h := twousers.New(t)
	ctx := context.Background()
	if err := h.Owner.Exec("INSERT INTO progress_settings (user_id, week_starts_on, timezone) VALUES (?, 1, 'UTC'), (?, 1, 'UTC')", h.Alice.ID, h.Bob.ID).Error; err != nil {
		t.Fatal(err)
	}
	var seen []uint
	err := database.RunAs(ctx, h.App, database.Identity{UserID: h.Alice.ID}, func(ctx context.Context) error {
		return database.From(ctx).Raw("SELECT user_id FROM progress_settings").Scan(&seen).Error
	})
	if err != nil || len(seen) != 1 || seen[0] != h.Alice.ID {
		t.Fatalf("seen %v err %v", seen, err)
	}

	boom := errors.New("boom")
	err = database.RunAs(ctx, h.App, database.Identity{UserID: h.Alice.ID}, func(ctx context.Context) error {
		if err := database.From(ctx).Exec("UPDATE progress_settings SET timezone = 'Mars'").Error; err != nil {
			return err
		}
		return boom
	})
	if !errors.Is(err, boom) {
		t.Fatal(err)
	}
	var tz string
	h.Owner.Raw("SELECT timezone FROM progress_settings WHERE user_id = ?", h.Alice.ID).Scan(&tz)
	if tz != "UTC" {
		t.Fatalf("not rolled back: %s", tz)
	}

	ids, err := database.ActiveUserIDs(ctx, h.App)
	if err != nil || len(ids) != 3 {
		t.Fatalf("users %v %v", ids, err)
	}
}
