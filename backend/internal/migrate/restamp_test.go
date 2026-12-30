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

func writeMigrations(t *testing.T, names ...string) string {
	t.Helper()
	dir := t.TempDir()
	addMigrations(t, dir, names...)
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

func upAll(t *testing.T, db *sql.DB, dir string) {
	t.Helper()
	m, err := New(db, os.DirFS(dir), t.Logf)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := m.Up(context.Background(), 0); err != nil {
		t.Fatal(err)
	}
	if err := m.Check(context.Background()); err != nil {
		t.Fatal(err)
	}
}

// namesInOrder returns dir's migrations without their versions.
func namesInOrder(t *testing.T, dir string) []string {
	t.Helper()
	files, err := parseAll(os.DirFS(dir))
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, f := range files {
		names = append(names, f.Name)
	}
	return names
}

func TestRestampKeepsDevData(t *testing.T) {
	const base, theirs = "0001_base.sql", "20261210000000_theirs.sql"
	for name, tc := range map[string]struct {
		before []string // ours, as applied to the dev database
		after  []string // ours, as in the directory when restamp runs
		theirs string
	}{
		"old timestamps":  {[]string{"20261201000000_ours.sql", "20261202000000_ours_too.sql"}, nil, theirs},
		"same number":     {[]string{"0002_ours.sql", "0003_ours_too.sql"}, nil, "0002_theirs.sql"},
		"renamed by hand": {[]string{"0002_ours.sql", "0003_ours_too.sql"}, []string{"0003_ours.sql", "0004_ours_too.sql"}, "0002_theirs.sql"},
	} {
		t.Run(name, func(t *testing.T) {
			db := testDB(t)
			upAll(t, db, writeMigrations(t, append([]string{base}, tc.before...)...))
			if _, err := db.Exec(`INSERT INTO ours VALUES (42)`); err != nil {
				t.Fatal(err)
			}
			if tc.after == nil {
				tc.after = tc.before
			}
			dir := writeMigrations(t, append([]string{base, tc.theirs}, tc.after...)...)
			landed := set(base, tc.theirs)

			for range 2 {
				if err := Restamp(context.Background(), db, dir, landed, "", t.Logf); err != nil {
					t.Fatal(err)
				}
				if got := namesInOrder(t, dir); !slices.Equal(got, []string{"base", "theirs", "ours", "ours_too"}) {
					t.Fatalf("order = %v", got)
				}
				upAll(t, db, dir)
			}
			var id int
			if err := db.QueryRow(`SELECT id FROM ours`).Scan(&id); err != nil || id != 42 {
				t.Errorf("dev data: %d %v", id, err)
			}
		})
	}
}

func TestRestampKeepsDetectingEdits(t *testing.T) {
	ctx := context.Background()
	db := testDB(t)
	dir := writeMigrations(t, "0001_base.sql", "20261201000000_ours.sql")
	upAll(t, db, dir)
	if err := os.WriteFile(filepath.Join(dir, "20261201000000_ours.sql"), []byte(createTable("edited")), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := Restamp(ctx, db, dir, set("0001_base.sql"), "", t.Logf); err != nil {
		t.Fatal(err)
	}
	m, err := New(db, os.DirFS(dir), t.Logf)
	if err != nil {
		t.Fatal(err)
	}
	if err := m.Check(ctx); err == nil || !strings.Contains(err.Error(), "edited after running") {
		t.Errorf("got %v", err)
	}
}

func TestRestampFilesOnly(t *testing.T) {
	files := []string{"0001_base.sql", "20261201000000_x.sql", "20261202000000_y.sql"}
	for name, tc := range map[string]struct {
		arg     string
		landed  []string
		want    []string
		wantErr string
	}{
		"all":          {"", files[:1], []string{"base", "x", "y"}, ""},
		"one":          {"x", files[:1], []string{"base", "y", "x"}, ""},
		"one, by file": {"20261201000000_x.sql", files[:1], []string{"base", "y", "x"}, ""},
		"one on main":  {"x", files[:2], []string{"base", "x", "y"}, "isn't on origin/main"},
		"all on main":  {"", files, []string{"base", "x", "y"}, "must keep their names"},
		"unknown":      {"z", files[:1], []string{"base", "x", "y"}, "no migration"},
	} {
		t.Run(name, func(t *testing.T) {
			dir := writeMigrations(t, files...)
			err := Restamp(context.Background(), nil, dir, set(tc.landed...), tc.arg, t.Logf)
			if tc.wantErr == "" && err != nil || tc.wantErr != "" && (err == nil || !strings.Contains(err.Error(), tc.wantErr)) {
				t.Errorf("error = %v, want %q", err, tc.wantErr)
			}
			if got := namesInOrder(t, dir); !slices.Equal(got, tc.want) {
				t.Errorf("order = %v, want %v", got, tc.want)
			}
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
	addMigrations(t, dir, "0001_base.sql")
	git("add", ".")
	git("commit", "-q", "-m", "base")
	git("update-ref", "refs/remotes/origin/main", "HEAD")
	addMigrations(t, dir, "20261201000000_ours.sql")
	landed, err := LandedFiles(context.Background(), dir)
	if err != nil {
		t.Fatal(err)
	}
	if !maps.Equal(landed, set("0001_base.sql")) {
		t.Errorf("landed = %v", landed)
	}
}
