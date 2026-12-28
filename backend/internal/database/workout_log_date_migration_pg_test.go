package database_test

import (
	"context"
	"database/sql"
	"reflect"
	"strings"
	"testing"

	"be-simpletracker/internal/database/pgtest"
	"be-simpletracker/internal/migrate"
	"be-simpletracker/migrations"
)

func TestWorkoutLogDateColumn(t *testing.T) {
	version := migrationVersion(t, "workout_log_date_column")
	dsn := pgtest.NewDatabase(t, "workout_log_date")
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
	// 13 and 14 are soft-deleted: at midnight UTC, and at Edmonton midnight on a live row's day.
	exec(`INSERT INTO users (id, username, password, email, is_admin, created_at) VALUES
			(1, 'owner', 'x', 'o@x', true, now()), (2, 'other', 'x', 'p@x', false, now());
		INSERT INTO workout_logs (id, date, user_id, deleted_at) VALUES
			(10, '2026-01-05 07:00:00+00', 1, NULL), (11, '2026-07-01 06:00:00+00', 1, NULL),
			(13, '2026-01-06 00:00:00+00', 1, now()), (14, '2026-07-01 06:00:00+00', 1, now()),
			(20, '2026-01-05 07:00:00+00', 2, NULL),
			(99, '2026-07-02 07:00:00+00', 1, NULL);`)

	if err := migrateTo(t, dsn, version); err == nil || !strings.Contains(err.Error(), "1 live rows are not at midnight") {
		t.Fatalf("migrating a live row an hour off midnight: %v, want it refused", err)
	}
	const columnType = `SELECT data_type FROM information_schema.columns WHERE table_name = 'workout_logs' AND column_name = 'date'`
	if got := rows(columnType); got[0] != "timestamp with time zone" {
		t.Fatalf("column is %v after the refusal, want it unchanged", got)
	}
	exec(`DELETE FROM workout_logs WHERE id = 99`)
	if err := migrateTo(t, dsn, version); err != nil {
		t.Fatal(err)
	}
	if got := rows(columnType); got[0] != "date" {
		t.Fatalf("column is %v, want date", got)
	}
	if got, want := rows(`SELECT id || ' ' || to_char(date, 'YYYY-MM-DD') FROM workout_logs ORDER BY id`), []string{
		"10 2026-01-05", "11 2026-07-01", "13 2026-01-06", "14 2026-07-01", "20 2026-01-05",
	}; !reflect.DeepEqual(got, want) {
		t.Errorf("days = %v, want %v", got, want)
	}
	if err := db.Exec(`INSERT INTO workout_logs (date, user_id) VALUES ('2026-07-01', 1)`).Error; err == nil {
		t.Error("a second live log on the same day was accepted")
	}

	conn, err := sql.Open("pgx", dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	m, err := migrate.New(conn, migrations.FS, nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := m.Down(context.Background(), 1); err != nil {
		t.Fatalf("down: %v", err)
	}
	if got, want := rows(`SELECT id || ' ' || to_char(date AT TIME ZONE 'UTC', 'YYYY-MM-DD HH24:MI') FROM workout_logs ORDER BY id`), []string{
		"10 2026-01-05 07:00", "11 2026-07-01 06:00", "13 2026-01-06 07:00", "14 2026-07-01 06:00", "20 2026-01-05 07:00",
	}; !reflect.DeepEqual(got, want) {
		t.Errorf("after down = %v, want %v", got, want)
	}
	if err := migrateTo(t, dsn, version); err != nil {
		t.Fatalf("up again: %v", err)
	}
}
