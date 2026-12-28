package database_test

import (
	"reflect"
	"testing"

	"be-simpletracker/internal/database/pgtest"
)

// Days saved at midnight UTC move to midnight in Edmonton on the same date, and the empty row of a
// duplicated day goes. When both rows hold data the migration stops.
func TestRepairUTCMidnightDays(t *testing.T) {
	before := migrationVersion(t, "repair_utc_midnight_days") - 1
	dsn := pgtest.NewDatabase(t, "repair_utc_days")
	if err := migrateTo(t, dsn, before); err != nil {
		t.Fatal(err)
	}
	db := pgtest.Open(t, dsn)
	// User 2's Jan 5 must not count as the other half of user 1's.
	if err := db.Exec(`INSERT INTO users (id, username, password, email, is_admin, created_at) VALUES
			(1, 'owner', 'x', 'o@x', true, now()), (2, 'other', 'x', 'p@x', false, now());
		INSERT INTO exercises (id, name, created_by) VALUES (1, 'Squat', 1);
		INSERT INTO workout_logs (id, date, user_id) VALUES
			(10, '2026-01-05 00:00:00+00', 1), (11, '2026-01-05 07:00:00+00', 1),
			(12, '2026-01-06 00:00:00+00', 1),
			(13, '2026-07-01 00:00:00+00', 1), (14, '2026-07-01 06:00:00+00', 1),
			(15, '2026-07-02 00:00:00+00', 1), (16, '2026-07-02 06:00:00+00', 1),
			(20, '2026-01-05 07:00:00+00', 2);
		INSERT INTO workout_log_blocks (user_id, workout_log_id, position, type) VALUES (1, 11, 0, 'lifts');
		INSERT INTO logged_exercises (workout_log_id, exercise_id, user_id) VALUES (10, 1, 1), (14, 1, 1);
		INSERT INTO plans (id, name, calories, protein, fiber, carbs, fat, user_id) VALUES (900, 'P', 1, 1, 1, 1, 1, 1);
		INSERT INTO meals (id, name, user_id) VALUES (900, 'M', 1);
		INSERT INTO days (id, date, plan_id, user_id) VALUES
			(30, '2026-05-04 00:00:00+00', 900, 1),
			(31, '2026-05-05 00:00:00+00', 900, 1), (32, '2026-05-05 06:00:00+00', 900, 1);
		INSERT INTO day_logs (day_id, meal_id, user_id) VALUES (30, 900, 1), (32, 900, 1);`).Error; err != nil {
		t.Fatal(err)
	}

	// Both rows of July 2 hold data: nothing may change.
	if err := db.Exec(`INSERT INTO logged_exercises (workout_log_id, exercise_id, user_id) VALUES (15, 1, 1), (16, 1, 1)`).Error; err != nil {
		t.Fatal(err)
	}
	if err := migrateTo(t, dsn, before+1); err == nil {
		t.Fatal("migrated a day whose two rows both hold data")
	}
	if err := db.Exec(`DELETE FROM logged_exercises WHERE workout_log_id = 15`).Error; err != nil {
		t.Fatal(err)
	}
	if err := migrateTo(t, dsn, before+1); err != nil {
		t.Fatal(err)
	}

	rows := func(q string) []string {
		t.Helper()
		var got []string
		if err := db.Raw(q).Scan(&got).Error; err != nil {
			t.Fatal(err)
		}
		return got
	}
	const stored = `id || ' ' || to_char(date AT TIME ZONE 'America/Edmonton', 'YYYY-MM-DD HH24:MI')`
	if got, want := rows(`SELECT `+stored+` FROM workout_logs WHERE deleted_at IS NULL ORDER BY id`), []string{
		"10 2026-01-05 00:00", "12 2026-01-06 00:00", "14 2026-07-01 00:00", "16 2026-07-02 00:00", "20 2026-01-05 00:00",
	}; !reflect.DeepEqual(got, want) {
		t.Errorf("workout logs = %v, want %v", got, want)
	}
	if got, want := rows(`SELECT `+stored+` FROM days ORDER BY id`), []string{
		"30 2026-05-04 00:00", "32 2026-05-05 00:00",
	}; !reflect.DeepEqual(got, want) {
		t.Errorf("diet days = %v, want %v", got, want)
	}
}
