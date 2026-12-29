package migrate

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"
)

// Renumber moves a migration that isn't on main yet to version `to`, together with this branch's
// later ones, after another migration landed on its number. old is its version or, when that is
// ambiguous, its file name. landed holds the file names on main (see LandedFiles).
//
// Rows of db that recorded the old numbers are relabelled, and landed migrations that are now
// below an applied one are applied, because Up refuses those. A nil db only renames the files.
// When the files already have their new numbers (renamed by hand, or by a run that then failed), only
// the database is updated.
//
// For dev databases only; the caller checks that db is one.
func Renumber(ctx context.Context, db *sql.DB, dir string, landed map[string]bool, old string, to int, logf func(format string, args ...any)) error {
	files, err := parseAll(os.DirFS(dir))
	if err != nil {
		return err
	}
	plan, err := planRenumber(files, landed, old, to)
	if err != nil {
		return err
	}
	if db == nil {
		return plan.renameFiles(dir, logf)
	}
	m := &Migrator{db: db, migrations: plan.result, logf: logf}
	return m.locked(ctx, func(conn *sql.Conn) error {
		s, err := m.state(ctx, conn)
		if err != nil {
			return err
		}
		relabels, highest, err := plan.relabels(s.Applied)
		if err != nil {
			return err
		}
		if err := plan.renameFiles(dir, logf); err != nil {
			return err
		}
		if err := m.relabel(ctx, conn, relabels); err != nil {
			return err
		}
		return m.applySkipped(ctx, conn, highest)
	})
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

// UnmergedLanded returns the landed migrations that dir doesn't have, in order. A new migration
// in dir will collide with them.
func UnmergedLanded(dir string, landed map[string]bool) []string {
	var missing []string
	for name := range landed {
		if !fileRe.MatchString(name) {
			continue
		}
		if _, err := os.Stat(filepath.Join(dir, name)); os.IsNotExist(err) {
			missing = append(missing, name)
		}
	}
	slices.Sort(missing)
	return missing
}

type move struct {
	Migration // with its new version
	from      int
}

func (mv move) oldFilename() string {
	return Migration{Version: mv.from, Name: mv.Name}.Filename()
}

// recordedBy reports whether a is the row of this migration, whichever number it has. The checksum
// covers a file that was also given another name, the name one that was edited after it ran.
func (mv move) recordedBy(a Applied) bool {
	return a.Name == mv.Name || a.Checksum == mv.Checksum
}

type renumberPlan struct {
	result  []Migration // every migration, as numbered afterwards
	moves   []move
	renamed bool // the files already have their new numbers
}

func planRenumber(files []Migration, landed map[string]bool, old string, to int) (renumberPlan, error) {
	from, err := strconv.Atoi(old)
	if match := fileRe.FindStringSubmatch(old); match != nil {
		from, err = strconv.Atoi(match[1])
	} else {
		old = ""
	}
	if err != nil || from < 1 {
		return renumberPlan{}, fmt.Errorf("the migration to renumber must be a version or a file name like 0001_snake_case_name.sql")
	}
	if to < 1 || to == from {
		return renumberPlan{}, fmt.Errorf("can't renumber %04d to %04d", from, to)
	}
	if landed[old] {
		return renumberPlan{}, fmt.Errorf("%s is on origin/main; renumber the migration that isn't", old)
	}

	var ours []string
	var atTarget bool
	for _, f := range files {
		if f.Version == from && !landed[f.Filename()] && (old == "" || f.Filename() == old) {
			ours = append(ours, f.Filename())
		}
		atTarget = atTarget || f.Version == to
	}
	if len(ours) > 1 {
		return renumberPlan{}, fmt.Errorf("more than one %04d isn't on origin/main (%s): run `git fetch origin`, or give the file name instead of the number",
			from, strings.Join(ours, ", "))
	}
	plan := renumberPlan{renamed: len(ours) == 0}
	if plan.renamed && !atTarget {
		return renumberPlan{}, fmt.Errorf("no migration %04d that isn't on origin/main, and no %04d it could already have been renamed to", from, to)
	}

	offset := to - from
	for _, f := range files {
		switch {
		case plan.renamed && f.Version >= to && f.Version > offset:
			plan.moves = append(plan.moves, move{f, f.Version - offset})
		case !plan.renamed && (f.Filename() == ours[0] || f.Version > from && !landed[f.Filename()]):
			mv := move{f, f.Version}
			mv.Version += offset
			f = mv.Migration
			plan.moves = append(plan.moves, mv)
		}
		plan.result = append(plan.result, f)
	}
	if err := sortAndCheck(plan.result); err != nil {
		return renumberPlan{}, fmt.Errorf("can't renumber %04d to %04d: %w (merge origin/main first, then use the number after its last migration)", from, to, err)
	}
	return plan, nil
}

// renameFiles starts at the end that moves into free numbers, so no rename can overwrite a file.
func (p renumberPlan) renameFiles(dir string, logf func(string, ...any)) error {
	if p.renamed {
		return nil
	}
	moves := slices.Clone(p.moves)
	slices.SortFunc(moves, func(a, b move) int {
		if a.Version > a.from {
			return b.Version - a.Version
		}
		return a.Version - b.Version
	})
	for _, mv := range moves {
		if err := os.Rename(filepath.Join(dir, mv.oldFilename()), filepath.Join(dir, mv.Filename())); err != nil {
			return err
		}
		logf("migrate: renamed %s to %s", mv.oldFilename(), mv.Filename())
	}
	return nil
}

// relabels returns the moves whose old number is recorded in the database, and the highest new
// version that is applied once they are relabelled (0 when none is).
func (p renumberPlan) relabels(applied []Applied) (relabels []move, highest int, err error) {
	rows := map[int]Applied{}
	for _, a := range applied {
		rows[a.Version] = a
	}
	leaving := map[int]bool{}
	for _, mv := range p.moves {
		if row, ok := rows[mv.from]; ok && mv.recordedBy(row) {
			relabels = append(relabels, mv)
			leaving[mv.from] = true
			highest = max(highest, mv.Version)
		} else if row, ok := rows[mv.Version]; ok && mv.recordedBy(row) {
			highest = max(highest, mv.Version)
		}
	}
	for _, mv := range relabels {
		if row, ok := rows[mv.Version]; ok && !leaving[mv.Version] {
			return nil, 0, fmt.Errorf("can't relabel %s: the database already has %04d_%s applied", mv.oldFilename(), row.Version, row.Name)
		}
	}
	return relabels, highest, nil
}

// relabel keeps each row's checksum and applied_at, so a file edited since it ran is still detected.
func (m *Migrator) relabel(ctx context.Context, conn *sql.Conn, moves []move) error {
	tx, err := conn.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	// Through negative versions, because a new number can still be another moving row's old one.
	for _, mv := range moves {
		if _, err := tx.ExecContext(ctx, `UPDATE schema_migrations SET version = $1, name = $2 WHERE version = $3`,
			-mv.Version, mv.Name, mv.from); err != nil {
			return fmt.Errorf("relabel %s: %w", mv.oldFilename(), err)
		}
	}
	if _, err := tx.ExecContext(ctx, `UPDATE schema_migrations SET version = -version WHERE version < 0`); err != nil {
		return fmt.Errorf("relabel: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	for _, mv := range moves {
		m.logf("migrate: relabelled applied %04d as %s", mv.from, mv.Filename())
	}
	return nil
}

// applySkipped applies the pending migrations below version `below`.
func (m *Migrator) applySkipped(ctx context.Context, conn *sql.Conn, below int) error {
	s, err := m.state(ctx, conn)
	if err != nil {
		return err
	}
	for _, p := range s.Pending {
		if p.Version >= below {
			break
		}
		start := time.Now()
		if err := m.run(ctx, conn, p, p.Up, true); err != nil {
			return fmt.Errorf("%w\nThe renumbering itself is done, but this one doesn't apply on top of yours: roll yours back with `migrate down` (until %04d is the next pending one), then `migrate up`", err, p.Version)
		}
		m.logf("migrate: applied %s (%s)", p.Filename(), time.Since(start).Round(time.Millisecond))
	}
	return nil
}
