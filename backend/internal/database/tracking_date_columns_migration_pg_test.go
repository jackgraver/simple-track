package database_test

import (
	"reflect"
	"strings"
	"testing"

	"be-simpletracker/internal/database/pgtest"
)

// Weight, step and water days stored at midnight in Edmonton keep their day, in winter (UTC-7) and
// summer (UTC-6), and go back to the same instant. A row at any other time stops the migration.
func TestTrackingDateColumns(t *testing.T) {
	version := migrationVersion(t, "tracking_date_columns")
	dsn := pgtest.NewDatabase(t, "tracking_date_columns")
	if err := migrateTo(t, dsn, version-1); err != nil {
		t.Fatal(err)
	}
	db := pgtest.Open(t, dsn)
	exec := func(q string) {
		t.Helper()
		if err := db.Exec(q).Error; err != nil {
			t.Fatal(err)
		}
	}
	rows := func(q string) []string {
		t.Helper()
		var got []string
		if err := db.Raw(q).Scan(&got).Error; err != nil {
			t.Fatal(err)
		}
		return got
	}
	tables := []string{"body_weight_logs", "step_logs", "water_logs"}
	types := func() []string {
		return rows(`SELECT data_type FROM information_schema.columns WHERE table_schema = 'public' AND column_name = 'date'
			AND table_name IN ('body_weight_logs', 'step_logs', 'water_logs')`)
	}
	indexes := func() []string {
		return rows(`SELECT indexdef FROM pg_indexes WHERE tablename IN ('body_weight_logs', 'step_logs', 'water_logs') ORDER BY 1`)
	}

	exec(`INSERT INTO users (id, username, password, email, is_admin, created_at) VALUES
		(1, 'owner', 'x', 'o@x', true, now()), (2, 'other', 'x', 'p@x', false, now())`)
	// Both sides of the spring clock change, a soft-deleted row, and the same day for another user.
	const days = ` (1, '2026-01-15 07:00:00+00', 1, NULL), (1, '2026-03-08 07:00:00+00', 1, NULL),
		(1, '2026-03-09 06:00:00+00', 1, now()), (1, '2026-07-01 06:00:00+00', 1, NULL), (2, '2026-07-01 06:00:00+00', 1, NULL)`
	exec(`INSERT INTO body_weight_logs (user_id, date, weight_lbs, deleted_at) VALUES` + days)
	exec(`INSERT INTO step_logs (user_id, date, steps, deleted_at) VALUES` + days)
	exec(`INSERT INTO water_logs (user_id, date, amount_oz, deleted_at) VALUES` + days + `, (1, '2026-07-01 06:00:00+00', 1, NULL)`)
	stored := func(tbl string) []string {
		return rows(`SELECT user_id || ' ' || to_char(date::timestamptz AT TIME ZONE 'UTC', 'YYYY-MM-DD HH24:MI') FROM ` + tbl + ` ORDER BY id`)
	}
	before, indexesBefore := map[string][]string{}, indexes()
	for _, tbl := range tables {
		before[tbl] = stored(tbl)
	}

	// Midnight UTC is the evening before in Edmonton.
	for _, tbl := range tables {
		exec(`UPDATE ` + tbl + ` SET date = '2026-01-15 00:00:00+00' WHERE date = '2026-01-15 07:00:00+00'`)
		if err := migrateTo(t, dsn, version); err == nil || !strings.Contains(err.Error(), tbl) {
			t.Fatalf("%s with a row at midnight UTC: err = %v, want a refusal naming the table", tbl, err)
		}
		if got := types(); !reflect.DeepEqual(got, []string{"timestamp with time zone", "timestamp with time zone", "timestamp with time zone"}) {
			t.Fatalf("column types after a refusal: %v", got)
		}
		exec(`UPDATE ` + tbl + ` SET date = '2026-01-15 07:00:00+00' WHERE date = '2026-01-15 00:00:00+00'`)
	}

	if err := migrateTo(t, dsn, version); err != nil {
		t.Fatal(err)
	}
	if got := types(); !reflect.DeepEqual(got, []string{"date", "date", "date"}) {
		t.Fatalf("column types = %v", got)
	}
	if got := indexes(); !reflect.DeepEqual(got, indexesBefore) {
		t.Errorf("indexes = %v, want %v", got, indexesBefore)
	}
	want := []string{"1 2026-01-15", "1 2026-03-08", "1 2026-03-09", "1 2026-07-01", "2 2026-07-01"}
	for _, tbl := range tables {
		w := want
		if tbl == "water_logs" {
			w = append(append([]string{}, want...), "1 2026-07-01")
		}
		if got := rows(`SELECT user_id || ' ' || date::text FROM ` + tbl + ` ORDER BY id`); !reflect.DeepEqual(got, w) {
			t.Errorf("%s = %v, want %v", tbl, got, w)
		}
	}
	if err := db.Exec(`INSERT INTO step_logs (user_id, date, steps) VALUES (1, '2026-07-01', 1)`).Error; err == nil {
		t.Error("a second step count for the same user and day was accepted")
	}

	if err := migrateDown(t, dsn, 1); err != nil {
		t.Fatal(err)
	}
	for _, tbl := range tables {
		if got := stored(tbl); !reflect.DeepEqual(got, before[tbl]) {
			t.Errorf("%s after down = %v, want %v", tbl, got, before[tbl])
		}
	}
}
