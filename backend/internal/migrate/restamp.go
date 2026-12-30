package migrate

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// Restamp gives the migrations in dir that aren't on main a new timestamp, so they run after
// everything else in dir, and keep their order. name limits it to one of them (its name, with or
// without the version). landed holds the file names on main (see LandedFiles).
//
// Rows of db that recorded them under another version are relabelled, also when the file was renamed
// by hand. A nil db only renames the files.
//
// For dev databases only; the caller checks that db is one.
func Restamp(ctx context.Context, db *sql.DB, dir string, landed map[string]bool, name string, logf func(format string, args ...any)) error {
	files, err := parseAll(os.DirFS(dir))
	if err != nil {
		return err
	}
	var ours []Migration
	for _, f := range files {
		named := name == "" || name == f.Name || name == f.Filename() || name+".sql" == f.Filename()
		if named && !landed[f.Filename()] {
			ours = append(ours, f)
		}
	}
	if len(ours) == 0 {
		if name != "" {
			return fmt.Errorf("no migration %q that isn't on origin/main", name)
		}
		return errors.New("every migration here is on origin/main; those must keep their names")
	}
	if name != "" && len(ours) > 1 {
		return fmt.Errorf("%d migrations are called %q: give the file name", len(ours), name)
	}

	if db == nil {
		_, err := restampFiles(dir, ours, logf)
		return err
	}
	m := &Migrator{db: db, migrations: files, logf: logf}
	return m.locked(ctx, func(conn *sql.Conn) error {
		s, err := m.state(ctx, conn)
		if err != nil {
			return err
		}
		rows := rowsOf(ours, files, s.Applied)
		restamped, err := restampFiles(dir, ours, logf)
		if err != nil {
			return err
		}
		return m.relabel(ctx, conn, rows, restamped)
	})
}

// rowsOf returns the row that recorded each of ours, by index. A row that belongs to another file
// is never one of them, even if it has the same name.
func rowsOf(ours, files []Migration, applied []Applied) map[int]Applied {
	taken := map[string]bool{}
	for _, f := range files {
		taken[f.Filename()] = true
	}
	rows := map[int]Applied{}
	for i, mig := range ours {
		for _, a := range applied {
			if a.Filename() == mig.Filename() {
				rows[i] = a
				break
			}
			if !taken[a.Filename()] && a.recorded(mig) {
				rows[i] = a
				taken[a.Filename()] = true
				break
			}
		}
	}
	return rows
}

func restampFiles(dir string, ours []Migration, logf func(string, ...any)) ([]Migration, error) {
	restamped := make([]Migration, len(ours))
	for i, mig := range ours {
		version, err := nextStamp(dir, time.Now())
		if err != nil {
			return nil, err
		}
		old := mig.Filename()
		mig.Version = version
		if err := os.Rename(filepath.Join(dir, old), filepath.Join(dir, mig.Filename())); err != nil {
			return nil, err
		}
		logf("migrate: renamed %s to %s", old, mig.Filename())
		restamped[i] = mig
	}
	return restamped, nil
}

// relabel keeps each row's checksum and applied_at, so a file edited since it ran is still detected.
func (m *Migrator) relabel(ctx context.Context, conn *sql.Conn, rows map[int]Applied, restamped []Migration) error {
	tx, err := conn.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for i, row := range rows {
		if _, err := tx.ExecContext(ctx, `UPDATE schema_migrations SET version = $1, name = $2 WHERE version = $3`,
			restamped[i].Version, restamped[i].Name, row.Version); err != nil {
			return fmt.Errorf("relabel %s: %w", row.Filename(), err)
		}
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	for i, row := range rows {
		m.logf("migrate: relabelled applied %s as %s", row.Filename(), restamped[i].Filename())
	}
	return nil
}

// LandedFiles returns the names of the files in dir on the local origin/main, without fetching.
func LandedFiles(ctx context.Context, dir string) (map[string]bool, error) {
	out, err := exec.CommandContext(ctx, "git", "-C", dir, "ls-tree", "--name-only", "origin/main").Output()
	if err != nil {
		return nil, fmt.Errorf("list the migrations on origin/main: %w", err)
	}
	landed := map[string]bool{}
	for name := range strings.Lines(string(out)) {
		landed[strings.TrimSpace(name)] = true
	}
	return landed, nil
}
