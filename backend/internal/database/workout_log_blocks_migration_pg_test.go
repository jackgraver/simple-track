package database_test

import (
	"reflect"
	"testing"

	"be-simpletracker/internal/database/pgtest"
	"be-simpletracker/internal/migrate"
	"be-simpletracker/migrations"
)

func TestWorkoutLogBlocksBackfill(t *testing.T) {
	before := migrationVersion(t, "workout_plan_blocks") - 1
	seed := `INSERT INTO users (id, username, password, email, is_admin, created_at) VALUES
			(1, 'owner', 'x', 'o@x', true, now()), (2, 'other', 'x', 'p@x', false, now());
		INSERT INTO workout_programs (id, name, is_active, user_id) VALUES (1, 'P', true, 1);
		INSERT INTO exercises (id, name, created_by) VALUES (1, 'Squat', 1), (2, 'Bench', 1);
		INSERT INTO workout_plans (id, name, workout_program_id, user_id, planned_cardio_type, planned_cardio_minutes,
				pre_mobility_items, post_mobility_items) VALUES
			(1, 'full', 1, 1, 'Run', 20, '["hips","ankles"]', '["hamstrings"]');
		INSERT INTO workout_plan_exercises (workout_plan_id, exercise_id, display_order, user_id) VALUES (1, 1, 0, 1);
		INSERT INTO workout_logs (id, date, workout_plan_id, user_id, pre_mobility_checked, post_mobility_checked, deleted_at) VALUES
			(10, '2026-04-04 06:00:00+00', 1, 1, '["hips"]', 'null', NULL),
			(11, '2026-04-05 06:00:00+00', NULL, 1, '[]', '["calves"]', NULL),
			(12, (current_date + 1)::timestamp AT TIME ZONE 'America/Edmonton', 1, 1, NULL, NULL, NULL),
			(13, '2026-04-06 06:00:00+00', NULL, 1, NULL, NULL, now()),
			(14, '2026-04-07 06:00:00+00', NULL, 1, NULL, NULL, NULL),
			(20, '2026-04-04 06:00:00+00', NULL, 2, NULL, NULL, NULL);
		INSERT INTO logged_exercises (id, workout_log_id, exercise_id, user_id) VALUES
			(30, 10, 1, 1), (31, 12, 1, 1), (32, 13, 1, 1), (33, 20, 2, 2);
		INSERT INTO logged_sets (logged_exercise_id, reps, weight, user_id) VALUES (30, 5, 100, 1);
		INSERT INTO cardios (id, workout_log_id, minutes, type, user_id) VALUES
			(40, 10, 20, 'Run', 1), (41, 11, 30, 'Bike', 1);`

	dsn := pgtest.NewDatabase(t, "workout_log_blocks")
	if err := migrateTo(t, dsn, before); err != nil {
		t.Fatal(err)
	}
	db := pgtest.Open(t, dsn)
	if err := db.Exec(seed).Error; err != nil {
		t.Fatal(err)
	}
	if err := migrateTo(t, dsn, 0); err != nil {
		t.Fatal(err)
	}

	type block struct {
		LogID           uint
		UserID          uint
		Position        int
		Type            string
		PlanPosition    *int
		MobilityItems   *string
		MobilityChecked *string
		Done            bool
	}
	var got []block
	if err := db.Raw(`SELECT b.workout_log_id AS log_id, b.user_id, b.position, b.type, pb.position AS plan_position,
			b.mobility_items::text AS mobility_items, b.mobility_checked::text AS mobility_checked,
			b.done_at IS NOT NULL AS done
		FROM workout_log_blocks b LEFT JOIN workout_plan_blocks pb ON pb.id = b.plan_block_id
		ORDER BY b.workout_log_id, b.position`).Scan(&got).Error; err != nil {
		t.Fatal(err)
	}
	s := func(v string) *string { return &v }
	i := func(v int) *int { return &v }
	want := []block{
		{10, 1, 0, "mobility", i(0), s(`["hips", "ankles"]`), s(`["hips"]`), true},
		{10, 1, 1, "lifts", i(1), nil, nil, true},
		{10, 1, 2, "cardio", i(2), nil, nil, true},
		{10, 1, 3, "mobility", i(3), s(`["hamstrings"]`), nil, false},
		{11, 1, 0, "cardio", nil, nil, nil, true},
		{11, 1, 1, "mobility", nil, s(`["calves"]`), s(`["calves"]`), true},
		{12, 1, 0, "mobility", i(0), s(`["hips", "ankles"]`), nil, false},
		{12, 1, 1, "lifts", i(1), nil, nil, false},
		{12, 1, 2, "cardio", i(2), nil, nil, false},
		{12, 1, 3, "mobility", i(3), s(`["hamstrings"]`), nil, false},
		{20, 2, 0, "lifts", nil, nil, nil, true},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("blocks:\n got %+v\nwant %+v", got, want)
	}

	var unlinked int64
	if err := db.Raw(`SELECT count(*) FROM (
			SELECT e.workout_log_id, e.log_block_id, 'lifts' AS type FROM logged_exercises e
			JOIN workout_logs w ON w.id = e.workout_log_id WHERE w.deleted_at IS NULL
			UNION ALL
			SELECT c.workout_log_id, c.log_block_id, 'cardio' FROM cardios c
		) r LEFT JOIN workout_log_blocks b ON b.id = r.log_block_id
		WHERE b.id IS NULL OR b.type <> r.type OR b.workout_log_id <> r.workout_log_id`).
		Scan(&unlinked).Error; err != nil || unlinked != 0 {
		t.Errorf("%d logged exercises or cardios not in their log's block (%v)", unlinked, err)
	}

	if err := db.Exec(`INSERT INTO workout_log_blocks (id, user_id, workout_log_id, position, type) VALUES (100, 1, 10, 4, 'cardio');
		INSERT INTO cardios (workout_log_id, log_block_id, minutes, type, user_id) VALUES (10, 100, 10, 'Bike', 1)`).Error; err != nil {
		t.Errorf("second cardio block on one log: %v", err)
	}
	if err := db.Exec(`INSERT INTO cardios (workout_log_id, log_block_id, minutes, type, user_id) VALUES (10, 100, 5, 'Row', 1)`).Error; err == nil {
		t.Error("two cardios in one block were accepted")
	}
	if err := db.Exec(`INSERT INTO workout_log_blocks (user_id, workout_log_id, position, type) VALUES (1, 20, 1, 'cardio')`).Error; err == nil {
		t.Error("a block on another user's log was accepted")
	}
	if err := db.Exec(`INSERT INTO workout_log_blocks (user_id, workout_log_id, position, type) VALUES (1, 14, 0, 'circuit')`).Error; err == nil {
		t.Error("an unknown block type was accepted")
	}

	if err := db.Exec(`INSERT INTO workout_log_blocks (user_id, workout_log_id, position, type, mobility_items) VALUES (1, 14, 0, 'lifts', '["hips"]')`).Error; err == nil {
		t.Error("a lifts block with mobility items was accepted")
	}
	if err := db.Exec(`INSERT INTO workout_log_blocks (user_id, workout_log_id, position, type, mobility_checked) VALUES (1, 14, 0, 'mobility', '"hips"')`).Error; err == nil {
		t.Error("a mobility block with non-array checks was accepted")
	}

	if err := db.Exec(`DELETE FROM workout_plan_blocks WHERE workout_plan_id = 1 AND type = 'cardio'`).Error; err != nil {
		t.Fatal(err)
	}
	var kept int64
	if err := db.Raw(`SELECT count(*) FROM workout_log_blocks WHERE type = 'cardio' AND workout_log_id IN (10, 12) AND plan_block_id IS NULL`).
		Scan(&kept).Error; err != nil || kept != 3 {
		t.Errorf("%d log cardio blocks kept unlinked after the plan block went, want 3 (%v)", kept, err)
	}

	if err := db.Exec(`DELETE FROM cardios WHERE log_block_id = 100`).Error; err != nil {
		t.Fatal(err)
	}
	latest, err := migrate.Load(migrations.FS)
	if err != nil {
		t.Fatal(err)
	}
	if err := migrateDown(t, dsn, len(latest)-migrationVersion(t, "workout_log_blocks")+1); err != nil {
		t.Fatalf("down: %v", err)
	}
	if err := migrateTo(t, dsn, 0); err != nil {
		t.Fatalf("up again: %v", err)
	}
}
