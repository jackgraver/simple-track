package migrate

import (
	"context"
	"database/sql"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func createTable(name string) string {
	return "-- migrate:up\nCREATE TABLE " + name + " (id int);\n-- migrate:down\nDROP TABLE " + name + ";\n"
}

func writeMigrations(t *testing.T, tables ...string) string {
	t.Helper()
	dir := t.TempDir()
	addMigrations(t, dir, tables...)
	return dir
}

// addMigrations writes files like 0002_ours.sql that create the table "ours".
func addMigrations(t *testing.T, dir string, names ...string) {
	t.Helper()
	for _, name := range names {
		table := fileRe.FindStringSubmatch(name)[2]
		if err := os.WriteFile(filepath.Join(dir, name), []byte(createTable(table)), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

func set(names ...string) map[string]bool {
	m := map[string]bool{}
	for _, n := range names {
		m[n] = true
	}
	return m
}

func assertFiles(t *testing.T, dir string, want ...string) {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, e := range entries {
		got = append(got, e.Name())
	}
	if !slices.Equal(got, want) {
		t.Errorf("files = %v, want %v", got, want)
	}
}

func assertApplied(t *testing.T, db *sql.DB, want ...string) {
	t.Helper()
	s, err := (&Migrator{db: db}).Status(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, a := range s.Applied {
		got = append(got, Migration{Version: a.Version, Name: a.Name}.Filename())
	}
	if !slices.Equal(got, want) {
		t.Errorf("applied = %v, want %v", got, want)
	}
}

func dirMigrator(t *testing.T, db *sql.DB, dir string) *Migrator {
	t.Helper()
	m, err := New(db, os.DirFS(dir), t.Logf)
	if err != nil {
		t.Fatal(err)
	}
	return m
}

func upAll(t *testing.T, db *sql.DB, dir string) {
	t.Helper()
	if _, err := dirMigrator(t, db, dir).Up(context.Background(), 0); err != nil {
		t.Fatal(err)
	}
}

func TestRenumberAfterCollision(t *testing.T) {
	ctx := context.Background()
	db := testDB(t)
	dir := writeMigrations(t, "0001_base.sql", "0002_ours.sql", "0003_ours_too.sql")
	upAll(t, db, dir)
	if _, err := db.Exec(`INSERT INTO ours VALUES (42)`); err != nil {
		t.Fatal(err)
	}

	addMigrations(t, dir, "0002_theirs.sql")
	landed := set("0001_base.sql", "0002_theirs.sql")
	if err := Renumber(ctx, db, dir, landed, "2", 3, t.Logf); err != nil {
		t.Fatal(err)
	}

	assertFiles(t, dir, "0001_base.sql", "0002_theirs.sql", "0003_ours.sql", "0004_ours_too.sql")
	assertApplied(t, db, "0001_base.sql", "0002_theirs.sql", "0003_ours.sql", "0004_ours_too.sql")
	m := dirMigrator(t, db, dir)
	if done, err := m.Up(ctx, 0); err != nil || len(done) != 0 {
		t.Errorf("up afterwards: %v %v", done, err)
	}
	if err := m.Check(ctx); err != nil {
		t.Error(err)
	}
	var id int
	if err := db.QueryRow(`SELECT id FROM ours`).Scan(&id); err != nil || id != 42 {
		t.Errorf("dev data: %d %v", id, err)
	}
	if err := Renumber(ctx, db, dir, landed, "2", 3, t.Logf); err != nil {
		t.Errorf("second run: %v", err)
	}
	assertApplied(t, db, "0001_base.sql", "0002_theirs.sql", "0003_ours.sql", "0004_ours_too.sql")
}

func TestRenumberFilesAlreadyRenamed(t *testing.T) {
	db := testDB(t)
	upAll(t, db, writeMigrations(t, "0001_base.sql", "0002_ours.sql"))

	files := []string{"0001_base.sql", "0002_theirs.sql", "0003_ours.sql"}
	dir := writeMigrations(t, files...)
	if err := Renumber(context.Background(), db, dir, set(files...), "2", 3, t.Logf); err != nil {
		t.Fatal(err)
	}
	assertFiles(t, dir, files...)
	assertApplied(t, db, files...)
}

func TestRenumberNeverApplied(t *testing.T) {
	db := testDB(t)
	dir := writeMigrations(t, "0001_base.sql")
	upAll(t, db, dir)
	addMigrations(t, dir, "0002_ours.sql", "0002_theirs.sql")
	if err := Renumber(context.Background(), db, dir, set("0001_base.sql", "0002_theirs.sql"), "2", 3, t.Logf); err != nil {
		t.Fatal(err)
	}
	assertFiles(t, dir, "0001_base.sql", "0002_theirs.sql", "0003_ours.sql")
	assertApplied(t, db, "0001_base.sql")
	upAll(t, db, dir)
}

func TestRenumberKeepsDetectingEdits(t *testing.T) {
	ctx := context.Background()
	db := testDB(t)
	dir := writeMigrations(t, "0001_base.sql", "0002_ours.sql")
	upAll(t, db, dir)
	os.WriteFile(filepath.Join(dir, "0002_ours.sql"), []byte(createTable("edited")), 0o644)
	addMigrations(t, dir, "0002_theirs.sql")
	if err := Renumber(ctx, db, dir, set("0001_base.sql", "0002_theirs.sql"), "2", 3, t.Logf); err != nil {
		t.Fatal(err)
	}
	if err := dirMigrator(t, db, dir).Check(ctx); err == nil || !strings.Contains(err.Error(), "0003_ours.sql") {
		t.Errorf("got %v", err)
	}
}

func TestRenumberTakenInDatabase(t *testing.T) {
	db := testDB(t)
	upAll(t, db, writeMigrations(t, "0001_base.sql", "0002_ours.sql", "0003_other.sql"))
	dir := writeMigrations(t, "0001_base.sql", "0002_ours.sql", "0002_theirs.sql")
	err := Renumber(context.Background(), db, dir, set("0001_base.sql", "0002_theirs.sql"), "2", 3, t.Logf)
	if err == nil || !strings.Contains(err.Error(), "already has 0003_other") {
		t.Fatalf("got %v", err)
	}
	assertFiles(t, dir, "0001_base.sql", "0002_ours.sql", "0002_theirs.sql")
	assertApplied(t, db, "0001_base.sql", "0002_ours.sql", "0003_other.sql")
}

func TestRenumberConflictingLandedMigration(t *testing.T) {
	ctx := context.Background()
	db := testDB(t)
	dir := writeMigrations(t, "0001_base.sql", "0002_ours.sql")
	upAll(t, db, dir)
	needsOursAbsent := "-- migrate:up\nCREATE TABLE ours (id int);\nDROP TABLE ours;\n-- migrate:down irreversible\n"
	os.WriteFile(filepath.Join(dir, "0002_theirs.sql"), []byte(needsOursAbsent), 0o644)

	err := Renumber(ctx, db, dir, set("0001_base.sql", "0002_theirs.sql"), "2", 3, t.Logf)
	if err == nil || !strings.Contains(err.Error(), "migrate down") {
		t.Fatalf("got %v", err)
	}
	assertApplied(t, db, "0001_base.sql", "0003_ours.sql")
	if _, err := dirMigrator(t, db, dir).Down(ctx, 1); err != nil {
		t.Fatal(err)
	}
	upAll(t, db, dir)
	assertApplied(t, db, "0001_base.sql", "0002_theirs.sql", "0003_ours.sql")
}

func TestRenumberFilesOnly(t *testing.T) {
	collision := []string{"0001_base.sql", "0002_ours.sql", "0002_theirs.sql"}
	landed := []string{"0001_base.sql", "0002_theirs.sql"}
	for name, tc := range map[string]struct {
		files, landed []string
		old           string
		to            int
		want          []string // unchanged when empty
		wantErr       string
	}{
		"by file name":            {collision, landed, "0002_ours.sql", 3, []string{"0001_base.sql", "0002_theirs.sql", "0003_ours.sql"}, ""},
		"ambiguous":               {collision, landed[:1], "2", 3, nil, "give the file name"},
		"ambiguous, by file name": {collision, landed[:1], "0002_ours.sql", 3, []string{"0001_base.sql", "0002_theirs.sql", "0003_ours.sql"}, ""},
		"on main":                 {collision, landed, "0002_theirs.sql", 3, nil, "is on origin/main"},
		"leaves a gap":            {collision, landed, "2", 4, nil, "without gaps"},
		"main not merged":         {[]string{"0001_base.sql", "0002_ours.sql"}, landed, "2", 3, nil, "merge origin/main first"},
		"taken": {append(slices.Clone(collision), "0003_theirs_too.sql"), append(slices.Clone(landed), "0003_theirs_too.sql"),
			"2", 3, nil, "duplicate migration version 0003"},
		"past several": {append(slices.Clone(collision), "0003_ours_too.sql", "0003_theirs_too.sql"), append(slices.Clone(landed), "0003_theirs_too.sql"),
			"2", 4, []string{"0001_base.sql", "0002_theirs.sql", "0003_theirs_too.sql", "0004_ours.sql", "0005_ours_too.sql"}, ""},
		"no such migration": {collision, landed, "7", 8, nil, "no migration 0007"},
		"same number":       {collision, landed, "2", 2, nil, "can't renumber"},
		"not a version":     {collision, landed, "ours", 3, nil, "must be a version or a file name"},
	} {
		t.Run(name, func(t *testing.T) {
			dir := writeMigrations(t, tc.files...)
			err := Renumber(context.Background(), nil, dir, set(tc.landed...), tc.old, tc.to, t.Logf)
			if tc.wantErr == "" && err != nil || tc.wantErr != "" && (err == nil || !strings.Contains(err.Error(), tc.wantErr)) {
				t.Errorf("error = %v, want %q", err, tc.wantErr)
			}
			want := tc.want
			if want == nil {
				want = slices.Sorted(slices.Values(tc.files))
			}
			assertFiles(t, dir, want...)
		})
	}
}

func TestLandedFiles(t *testing.T) {
	repo := t.TempDir()
	dir := filepath.Join(repo, "migrations")
	if err := os.Mkdir(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	git := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", append([]string{"-C", repo, "-c", "user.name=t", "-c", "user.email=t@localhost", "-c", "commit.gpgsign=false"}, args...)...)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	git("init", "-q")
	if _, err := LandedFiles(context.Background(), dir); err == nil {
		t.Error("no error without origin/main")
	}
	addMigrations(t, dir, "0001_base.sql", "0002_theirs.sql")
	git("add", ".")
	git("commit", "-q", "-m", "base")
	git("update-ref", "refs/remotes/origin/main", "HEAD")
	os.Remove(filepath.Join(dir, "0002_theirs.sql"))
	addMigrations(t, dir, "0002_ours.sql")

	landed, err := LandedFiles(context.Background(), dir)
	if err != nil {
		t.Fatal(err)
	}
	if !maps.Equal(landed, set("0001_base.sql", "0002_theirs.sql")) {
		t.Errorf("landed = %v", landed)
	}
	if got := UnmergedLanded(dir, landed); !slices.Equal(got, []string{"0002_theirs.sql"}) {
		t.Errorf("unmerged = %v", got)
	}
}
