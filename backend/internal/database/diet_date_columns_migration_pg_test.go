package database_test

import (
	"reflect"
	"strings"
	"testing"

	"be-simpletracker/internal/database/pgtest"
)

// Diet days and plan starts stored at midnight in Edmonton keep their day, in winter (UTC-7) and
// summer (UTC-6), and go back to the same instant. A row at any other time stops the migration.
func TestDietDateColumns(t *testing.T) {
	version := migrationVersion(t, "diet_date_columns")
	dsn := pgtest.NewDatabase(t, "diet_date_columns")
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
	types := func() []string {
		return rows(`SELECT data_type FROM information_schema.columns WHERE table_schema = 'public'
			AND (table_name, column_name) IN (('days', 'date'), ('plans', 'effective_from'))`)
	}
	schema := func() []string {
		return rows(`SELECT indexdef FROM pg_indexes WHERE tablename IN ('days', 'plans')
			UNION ALL SELECT concat_ws(' ', tablename, policyname, permissive, roles, cmd, qual, with_check) FROM pg_policies WHERE tablename IN ('days', 'plans')
			ORDER BY 1`)
	}
	stored := func() []string {
		return rows(`SELECT 'day ' || id || ' ' || to_char(date::timestamptz AT TIME ZONE 'UTC', 'YYYY-MM-DD HH24:MI') FROM days
			UNION ALL SELECT 'plan ' || id || ' ' || coalesce(to_char(effective_from::timestamptz AT TIME ZONE 'UTC', 'YYYY-MM-DD HH24:MI'), 'none') FROM plans
			ORDER BY 1`)
	}
	timestamps := []string{"timestamp with time zone", "timestamp with time zone"}

	exec(`INSERT INTO users (id, username, password, email, is_admin, created_at) VALUES
			(1, 'owner', 'x', 'o@x', true, now()), (2, 'other', 'x', 'p@x', false, now());
		INSERT INTO plans (id, name, user_id, effective_from) VALUES
			(1, 'Undated', 1, NULL), (2, 'Winter', 1, '2026-01-15 07:00:00+00'), (3, 'Summer', 1, '2026-07-01 06:00:00+00'), (4, 'Other', 2, NULL);
		INSERT INTO days (id, date, plan_id, user_id, deleted_at) VALUES
			(1, '2026-01-15 07:00:00+00', 2, 1, NULL), (2, '2026-03-08 07:00:00+00', 2, 1, NULL),
			(3, '2026-03-09 06:00:00+00', 2, 1, now()), (4, '2026-07-01 06:00:00+00', 3, 1, NULL),
			(5, '2026-07-01 06:00:00+00', 4, 2, NULL);`)
	before, schemaBefore := stored(), schema()

	// Midnight UTC is the evening before in Edmonton.
	for _, c := range []struct{ table, column, id string }{{"days", "date", "3"}, {"plans", "effective_from", "2"}} {
		set := func(from, to string) {
			t.Helper()
			exec(`UPDATE ` + c.table + ` SET ` + c.column + ` = ` + c.column + ` + interval '` + from + ` hours' - interval '` + to + ` hours' WHERE id = ` + c.id)
		}
		set("0", "6")
		if err := migrateTo(t, dsn, version); err == nil || !strings.Contains(err.Error(), c.table+": 1 rows") {
			t.Fatalf("%s with a row off midnight: err = %v, want a refusal naming the table", c.table, err)
		}
		if got := types(); !reflect.DeepEqual(got, timestamps) {
			t.Fatalf("column types after a refusal: %v", got)
		}
		set("6", "0")
	}

	if err := migrateTo(t, dsn, version); err != nil {
		t.Fatal(err)
	}
	if got := types(); !reflect.DeepEqual(got, []string{"date", "date"}) {
		t.Fatalf("column types = %v", got)
	}
	if got := schema(); !reflect.DeepEqual(got, schemaBefore) {
		t.Errorf("indexes and policies = %v, want %v", got, schemaBefore)
	}
	if got, want := rows(`SELECT id || ' ' || date FROM days ORDER BY id`), []string{
		"1 2026-01-15", "2 2026-03-08", "3 2026-03-09", "4 2026-07-01", "5 2026-07-01",
	}; !reflect.DeepEqual(got, want) {
		t.Errorf("days = %v, want %v", got, want)
	}
	if got, want := rows(`SELECT id || ' ' || coalesce(effective_from::text, 'none') FROM plans ORDER BY id`), []string{
		"1 none", "2 2026-01-15", "3 2026-07-01", "4 none",
	}; !reflect.DeepEqual(got, want) {
		t.Errorf("plan starts = %v, want %v", got, want)
	}
	if err := db.Exec(`INSERT INTO days (date, plan_id, user_id) VALUES ('2026-03-09', 1, 1)`).Error; err == nil {
		t.Error("a second row on a soft-deleted day was accepted")
	}

	if err := migrateDown(t, dsn, 1); err != nil {
		t.Fatal(err)
	}
	if got := types(); !reflect.DeepEqual(got, timestamps) {
		t.Errorf("column types after down = %v", got)
	}
	if got := stored(); !reflect.DeepEqual(got, before) {
		t.Errorf("after down = %v, want %v", got, before)
	}
	if got := schema(); !reflect.DeepEqual(got, schemaBefore) {
		t.Errorf("indexes and policies after down = %v, want %v", got, schemaBefore)
	}
}
