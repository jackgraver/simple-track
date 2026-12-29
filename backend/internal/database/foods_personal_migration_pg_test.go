package database_test

import (
	"context"
	"database/sql"
	"reflect"
	"testing"

	"be-simpletracker/internal/database/pgtest"
	"be-simpletracker/internal/migrate"
	"be-simpletracker/migrations"
)

// Every existing food becomes global except quick entries, and the down migration restores the
// single name index.
func TestFoodsPersonalBackfill(t *testing.T) {
	version := migrationVersion(t, "foods_personal")
	seed := `INSERT INTO users (id, username, password, email, is_admin, created_at) VALUES
			(1, 'owner', 'x', 'o@x', true, now()), (2, 'other', 'x', 'p@x', false, now());
		INSERT INTO foods (id, name, serving_type, serving_amount, calories, created_by, quick_entry, deleted_at) VALUES
			(1, 'Eggs', 'each', 1, 72, 1, false, NULL),
			(2, 'Bob''s OJ', 'ml', 250, 110, 2, NULL, NULL),
			(3, 'Snack [ql-1]', 'serving', 1, 300, 2, true, NULL),
			(4, 'Old', 'g', 100, 10, 1, false, now());`

	dsn := pgtest.NewDatabase(t, "foods_personal")
	if err := migrateTo(t, dsn, version-1); err != nil {
		t.Fatal(err)
	}
	db := pgtest.Open(t, dsn)
	if err := db.Exec(seed).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Exec("UPDATE foods SET variant_group_id = 1 WHERE id IN (2, 4)").Error; err != nil {
		t.Fatal(err)
	}
	if err := migrateTo(t, dsn, version); err != nil {
		t.Fatal(err)
	}

	var global []uint
	if err := db.Raw("SELECT id FROM foods WHERE is_global ORDER BY id").Scan(&global).Error; err != nil {
		t.Fatal(err)
	}
	if want := []uint{1, 2, 4}; !reflect.DeepEqual(global, want) {
		t.Fatalf("global foods %v, want %v", global, want)
	}

	var grouped []uint
	if err := db.Raw("SELECT id FROM foods WHERE variant_group_id = 2 ORDER BY id").Scan(&grouped).Error; err != nil {
		t.Fatal(err)
	}
	if want := []uint{2, 4}; !reflect.DeepEqual(grouped, want) {
		t.Fatalf("foods in the group numbered by its first food %v, want %v", grouped, want)
	}

	sqlDB, err := sql.Open("pgx", dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer sqlDB.Close()
	m, err := migrate.New(sqlDB, migrations.FS, nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := m.Down(context.Background(), 1); err != nil {
		t.Fatalf("down: %v", err)
	}
	if err := db.Exec("INSERT INTO foods (name, serving_type, serving_amount, calories, created_by) VALUES ('Eggs', 'g', 1, 1, 2)").Error; err == nil {
		t.Fatal("after the down migration, a duplicate name was accepted")
	}
}
