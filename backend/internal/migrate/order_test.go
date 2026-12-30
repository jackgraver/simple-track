package migrate

import (
	"archive/tar"
	"bytes"
	"context"
	"database/sql"
	_ "embed"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os/exec"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"be-simpletracker/migrations"
)

//go:embed schema.sql
var schemaSQL string

// Production has main's migrations before it gets this branch's, even if those have older
// timestamps, while a new database runs them all in file order. Both must work and end the same.
func TestLandedThenNew(t *testing.T) {
	base, err := landedMigrations()
	if err != nil {
		skipPG(t, "can't read main's migrations from git: %v", err)
	}
	if err := checkOrder(t, base, migrations.FS); err != nil {
		t.Fatalf("%v\n\nIf this branch's migration depends on one that landed after it was created, fix its SQL if needed "+
			"and give it a new timestamp: ./bin/dev migrate restamp (see AGENTS.md, Database migrations).", err)
	}
}

func checkOrder(t *testing.T, landed, all fs.FS) error {
	t.Helper()
	ctx := context.Background()
	migrated := func(steps ...fs.FS) (*sql.DB, error) {
		db := testDB(t)
		for _, fsys := range steps {
			m, err := New(db, fsys, nil)
			if err != nil {
				return nil, err
			}
			if _, err := m.Up(ctx, 0); err != nil {
				return nil, err
			}
			s, err := m.Status(ctx)
			if err != nil {
				return nil, err
			}
			if len(s.Unknown) > 0 {
				return nil, fmt.Errorf("%s is on main but not here: landed migrations can't be removed or renamed", s.Unknown[0].Filename())
			}
		}
		return db, nil
	}

	prod, err := migrated(landed, all)
	if err != nil {
		return fmt.Errorf("main's migrations first, then this branch's (as in production): %w", err)
	}
	fresh, err := migrated(all)
	if err != nil {
		return fmt.Errorf("all migrations in file order (as in a new database): %w", err)
	}
	prodSchema, freshSchema := schemaOf(t, prod), schemaOf(t, fresh)
	var diff []string
	for _, line := range prodSchema {
		if !slices.Contains(freshSchema, line) {
			diff = append(diff, "only in production's order: "+line)
		}
	}
	for _, line := range freshSchema {
		if !slices.Contains(prodSchema, line) {
			diff = append(diff, "only in file order: "+line)
		}
	}
	if len(diff) > 0 {
		return fmt.Errorf("the schema depends on the order the migrations run in:\n%s", strings.Join(diff, "\n"))
	}
	return nil
}

func schemaOf(t *testing.T, db *sql.DB) []string {
	t.Helper()
	ctx := context.Background()
	conn, err := db.Conn(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	if _, err := conn.ExecContext(ctx, `SET search_path = ''`); err != nil {
		t.Fatal(err)
	}
	rows, err := conn.QueryContext(ctx, schemaSQL)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var lines []string
	for rows.Next() {
		var line string
		if err := rows.Scan(&line); err != nil {
			t.Fatal(err)
		}
		lines = append(lines, line)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	if len(lines) == 0 {
		t.Fatal("the schema query returned nothing")
	}
	return lines
}

// landedMigrations returns the migrations of the last main commit this checkout contains. In a
// j-cicd merge trial that is the main being merged into.
func landedMigrations() (fs.FS, error) {
	base, err := git("merge-base", "HEAD", "origin/main")
	if err != nil {
		return nil, err
	}
	root, err := git("rev-parse", "--show-toplevel")
	if err != nil {
		return nil, err
	}
	archive, err := git("-C", strings.TrimSpace(string(root)), "archive", "--format=tar", strings.TrimSpace(string(base))+":backend/migrations")
	if err != nil {
		return nil, err
	}
	files := fstest.MapFS{}
	for r := tar.NewReader(bytes.NewReader(archive)); ; {
		h, err := r.Next()
		if errors.Is(err, io.EOF) {
			return files, nil
		}
		if err != nil {
			return nil, err
		}
		data, err := io.ReadAll(r)
		if err != nil {
			return nil, err
		}
		if h.Typeflag == tar.TypeReg {
			files[h.Name] = &fstest.MapFile{Data: data}
		}
	}
}

func git(args ...string) ([]byte, error) {
	out, err := exec.Command("git", args...).Output()
	var exit *exec.ExitError
	if errors.As(err, &exit) {
		return nil, fmt.Errorf("git %s: %s", args[0], exit.Stderr)
	}
	return out, err
}

func TestCheckOrder(t *testing.T) {
	const early, late, last = "20261201000000_early.sql", "20261205000000_late.sql", "20261220000000_early.sql"
	sql := func(up string) string { return "-- migrate:up\n" + up + "\n-- migrate:down irreversible\n" }
	foods := sql(`CREATE TABLE foods (id int, fat int);`)
	rename := sql(`ALTER TABLE foods RENAME fat TO total_fat;`)
	function := func(body string) string {
		return sql(`CREATE OR REPLACE FUNCTION f() RETURNS int LANGUAGE sql AS 'SELECT ` + body + `';`)
	}
	for name, tc := range map[string]struct {
		landed, ours map[string]string
		wantErr      string
	}{
		"unrelated":          {map[string]string{late: rename}, map[string]string{early: sql(`CREATE TABLE tags (id int);`)}, ""},
		"two new columns":    {map[string]string{late: sql(`ALTER TABLE foods ADD b int;`)}, map[string]string{early: sql(`ALTER TABLE foods ADD a int;`)}, ""},
		"uses the old name":  {map[string]string{late: rename}, map[string]string{early: sql(`ALTER TABLE foods ALTER fat SET NOT NULL;`)}, "as in production"},
		"uses the new name":  {map[string]string{late: rename}, map[string]string{early: sql(`ALTER TABLE foods ALTER total_fat SET NOT NULL;`)}, "as in a new database"},
		"restamped":          {map[string]string{late: rename}, map[string]string{last: sql(`ALTER TABLE foods ALTER total_fat SET NOT NULL;`)}, ""},
		"last one wins":      {map[string]string{late: function("1")}, map[string]string{early: function("2")}, "depends on the order"},
		"edits a landed one": {map[string]string{late: rename}, map[string]string{late: sql(`ALTER TABLE foods RENAME fat TO fats;`)}, "edited after running"},
	} {
		t.Run(name, func(t *testing.T) {
			landed := map[string]string{"0001_foods.sql": foods}
			for f, content := range tc.landed {
				landed[f] = content
			}
			all := map[string]string{}
			for _, m := range []map[string]string{landed, tc.ours} {
				for f, content := range m {
					all[f] = content
				}
			}
			err := checkOrder(t, files(landed), files(all))
			if tc.wantErr == "" && err != nil || tc.wantErr != "" && (err == nil || !strings.Contains(err.Error(), tc.wantErr)) {
				t.Errorf("error = %v, want %q", err, tc.wantErr)
			}
		})
	}
	t.Run("removes a landed one", func(t *testing.T) {
		err := checkOrder(t, files(map[string]string{"0001_foods.sql": foods, late: rename}), files(map[string]string{"0001_foods.sql": foods}))
		if err == nil || !strings.Contains(err.Error(), "can't be removed") {
			t.Errorf("got %v", err)
		}
	})
}
