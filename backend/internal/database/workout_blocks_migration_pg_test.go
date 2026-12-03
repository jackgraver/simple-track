package database_test

import (
	"reflect"
	"testing"

	"be-simpletracker/internal/database/pgtest"
	"be-simpletracker/internal/migrate"
	"be-simpletracker/migrations"
)

func TestWorkoutPlanBlocksBackfill(t *testing.T) {
	before := migrationVersion(t, "workout_plan_blocks") - 1
	seed := `INSERT INTO users (id, username, password, email, is_admin, created_at) VALUES
			(1, 'owner', 'x', 'o@x', true, now()), (2, 'other', 'x', 'p@x', false, now());
		INSERT INTO workout_programs (id, name, is_active, user_id) VALUES (1, 'P', true, 1), (2, 'Q', true, 2);
		INSERT INTO exercises (id, name, created_by) VALUES (1, 'Squat', 1), (2, 'Bench', 1);
		INSERT INTO workout_plans (id, name, workout_program_id, user_id, planned_cardio_type, planned_cardio_minutes,
				pre_mobility_items, post_mobility_items) VALUES
			(1, 'full', 1, 1, 'Run', 20, '["hips","ankles"]', '["hamstrings"]'),
			(2, 'cardio only', 1, 1, 'Bike', 0, NULL, NULL),
			(3, 'empty', 1, 1, '', 0, '[]', 'null'),
			(4, 'lifts and stretch', 2, 2, NULL, NULL, NULL, '["calves"]');
		INSERT INTO workout_plan_exercises (workout_plan_id, exercise_id, display_order, user_id) VALUES
			(1, 1, 0, 1), (1, 2, 1, 1), (4, 2, 0, 2);`

	dsn := pgtest.NewDatabase(t, "workout_blocks")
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
		PlanID        uint
		UserID        uint
		Position      int
		Type          string
		MobilityItems *string
		CardioType    *string
		CardioMinutes *int
	}
	var got []block
	if err := db.Raw(`SELECT workout_plan_id AS plan_id, user_id, position, type, mobility_items::text AS mobility_items,
			cardio_type, cardio_minutes
		FROM workout_plan_blocks ORDER BY workout_plan_id, position`).Scan(&got).Error; err != nil {
		t.Fatal(err)
	}
	s := func(v string) *string { return &v }
	i := func(v int) *int { return &v }
	want := []block{
		{1, 1, 0, "mobility", s(`["hips", "ankles"]`), nil, nil},
		{1, 1, 1, "lifts", nil, nil, nil},
		{1, 1, 2, "cardio", nil, s("Run"), i(20)},
		{1, 1, 3, "mobility", s(`["hamstrings"]`), nil, nil},
		{2, 1, 0, "cardio", nil, s("Bike"), nil},
		{4, 2, 0, "lifts", nil, nil, nil},
		{4, 2, 1, "mobility", s(`["calves"]`), nil, nil},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("blocks:\n got %+v\nwant %+v", got, want)
	}

	var unlinked int64
	if err := db.Raw(`SELECT count(*) FROM workout_plan_exercises e
		LEFT JOIN workout_plan_blocks b ON b.id = e.block_id
		WHERE b.id IS NULL OR b.type <> 'lifts' OR b.workout_plan_id <> e.workout_plan_id OR b.user_id <> e.user_id`).
		Scan(&unlinked).Error; err != nil || unlinked != 0 {
		t.Errorf("%d plan exercises not in their plan's lifts block (%v)", unlinked, err)
	}

	if err := db.Exec(`INSERT INTO workout_plan_blocks (user_id, workout_plan_id, position, type) VALUES (1, 4, 2, 'cardio')`).Error; err == nil {
		t.Error("a block on another user's plan was accepted")
	}
	for _, bad := range []string{
		`(1, 3, 0, 'circuit', NULL, NULL, NULL)`,
		`(1, 3, 0, 'lifts', '["hips"]', NULL, NULL)`,
		`(1, 3, 0, 'lifts', NULL, 'Run', NULL)`,
		`(1, 3, 0, 'mobility', '"hips"', NULL, NULL)`,
		`(1, 3, 0, 'mobility', '["hips"]', NULL, 10)`,
		`(1, 3, 0, 'cardio', '["hips"]', 'Run', 10)`,
		`(1, 3, 0, 'cardio', NULL, 'Run', 0)`,
	} {
		if err := db.Exec(`INSERT INTO workout_plan_blocks (user_id, workout_plan_id, position, type, mobility_items, cardio_type, cardio_minutes) VALUES ` + bad).Error; err == nil {
			t.Errorf("block %s was accepted", bad)
		}
	}
	for _, ok := range []string{
		`(1, 3, 0, 'mobility', NULL, NULL, NULL)`,
		`(1, 3, 1, 'mobility', '[]', NULL, NULL)`,
		`(1, 3, 2, 'lifts', NULL, NULL, NULL)`,
		`(1, 3, 3, 'cardio', NULL, NULL, NULL)`,
		`(1, 3, 4, 'cardio', NULL, 'Run', 30)`,
	} {
		if err := db.Exec(`INSERT INTO workout_plan_blocks (user_id, workout_plan_id, position, type, mobility_items, cardio_type, cardio_minutes) VALUES ` + ok).Error; err != nil {
			t.Errorf("block %s was refused: %v", ok, err)
		}
	}

	all, err := migrate.Load(migrations.FS)
	if err != nil {
		t.Fatal(err)
	}
	if err := migrateDown(t, dsn, len(all)-before); err != nil {
		t.Fatalf("down: %v", err)
	}
	if err := migrateTo(t, dsn, 0); err != nil {
		t.Fatalf("up again: %v", err)
	}
}
