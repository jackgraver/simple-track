package database_test

import (
	"slices"
	"testing"

	"be-simpletracker/internal/core/auth/models"
	"be-simpletracker/internal/database/pgtest"
)

func TestProfileColourBackfill(t *testing.T) {
	before := migrationVersion(t, "random_profile_colours") - 1
	dsn := pgtest.NewDatabase(t, "profile_colours")
	if err := migrateTo(t, dsn, before); err != nil {
		t.Fatal(err)
	}
	db := pgtest.Open(t, dsn)
	if err := db.Exec(`INSERT INTO users (username, password, email) SELECT 'u' || i, 'x', 'u' || i || '@x' FROM generate_series(1, 8) i;
		INSERT INTO users (username, password, email, profile_color) VALUES ('chosen', 'x', 'c@x', '#123456')`).Error; err != nil {
		t.Fatal(err)
	}
	if err := migrateTo(t, dsn, 0); err != nil {
		t.Fatal(err)
	}

	var got []string
	if err := db.Raw(`SELECT profile_color FROM users WHERE username <> 'chosen'`).Scan(&got).Error; err != nil {
		t.Fatal(err)
	}
	var want []string
	for _, c := range models.ProfileColours {
		want = append(want, c.Hex)
	}
	slices.Sort(got)
	slices.Sort(want)
	if !slices.Equal(got, want) {
		t.Errorf("backfilled colours: got %v, want each of %v once", got, want)
	}
	var chosen string
	if err := db.Raw(`SELECT profile_color FROM users WHERE username = 'chosen'`).Scan(&chosen).Error; err != nil {
		t.Fatal(err)
	}
	if chosen != "#123456" {
		t.Errorf("chosen colour was overwritten with %s", chosen)
	}
}
