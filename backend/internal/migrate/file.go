// Package migrate applies versioned SQL migrations to Postgres.
//
// Migrations are files named YYYYMMDDHHMMSS_snake_name.sql, after the UTC time they were created
// (`migrate new`), so branches don't compete for the next number. 0001 to 0067 are from before that
// and sort first. A file looks like:
//
//	-- migrate:no-transaction        (optional, must come before up)
//	-- migrate:up
//	CREATE TABLE ...;
//
//	-- migrate:down                  (or: -- migrate:down irreversible)
//	DROP TABLE ...;
//
// Applied versions are recorded in the schema_migrations table together with a
// checksum of the up section, so an applied migration that is later edited is
// detected instead of silently diverging from the database.
//
// Every migration that isn't recorded is pending, even when later ones are applied: a branch that
// merges late brings an old timestamp, which runs last in production but earlier in a new database.
// TestLandedThenNew fails when that makes a difference. The fix is to give the migration a new
// timestamp (`migrate restamp`).
//
// The old server keeps running for a moment after a migration, so changing a table's columns
// can cause a few one-off 500s ("cached plan must not change result type"). That is accepted:
// docs/ARCHITECTURE.md, "Old code on the new schema".
package migrate

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

// Migration is one parsed migration file.
type Migration struct {
	Version       int    // timestamp as a number (20261229143012), or 1 to 67
	Name          string // snake_case part of the filename
	Up            string
	Down          string
	Irreversible  bool // down section is marked irreversible; rollback is refused
	NoTransaction bool // run outside a transaction (e.g. CREATE INDEX CONCURRENTLY)
	Checksum      string
}

// Filename returns the file name the migration was loaded from.
func (m Migration) Filename() string { return fmt.Sprintf("%04d_%s.sql", m.Version, m.Name) }

var (
	fileRe      = regexp.MustCompile(`^(\d{4}|\d{14})_([a-z0-9]+(?:_[a-z0-9]+)*)\.sql$`)
	directiveRe = regexp.MustCompile(`^--\s*migrate:(\S+)\s*(.*?)\s*$`)
)

const (
	lastNumbered = 67
	stampLayout  = "20060102150405"
)

// Load reads and validates every .sql file at the root of fsys, and returns them by version.
func Load(fsys fs.FS) ([]Migration, error) {
	migrations, err := parseAll(fsys)
	if err != nil {
		return nil, err
	}
	for i, m := range migrations {
		if i > 0 && m.Version == migrations[i-1].Version {
			return nil, fmt.Errorf("duplicate migration version %04d: %s and %s (give the one that isn't on main a new timestamp with `migrate restamp`)",
				m.Version, migrations[i-1].Filename(), m.Filename())
		}
		if !m.numbered() {
			continue
		}
		if m.Version > lastNumbered {
			return nil, fmt.Errorf("%s: numbered migrations ended at %04d; use a timestamp (`migrate new`, or `migrate restamp` for an existing file)", m.Filename(), lastNumbered)
		}
		if want := i + 1; m.Version != want {
			return nil, fmt.Errorf("numbered migrations must not have gaps: expected %04d, found %s", want, m.Filename())
		}
	}
	return migrations, nil
}

func (m Migration) numbered() bool { return m.Version <= 9999 }

func parseAll(fsys fs.FS) ([]Migration, error) {
	entries, err := fs.ReadDir(fsys, ".")
	if err != nil {
		return nil, fmt.Errorf("read migrations: %w", err)
	}
	var migrations []Migration
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".sql") {
			continue
		}
		content, err := fs.ReadFile(fsys, e.Name())
		if err != nil {
			return nil, fmt.Errorf("read %s: %w", e.Name(), err)
		}
		m, err := Parse(e.Name(), string(content))
		if err != nil {
			return nil, err
		}
		migrations = append(migrations, m)
	}
	sort.Slice(migrations, func(i, j int) bool { return migrations[i].Version < migrations[j].Version })
	return migrations, nil
}

// Parse parses a single migration file.
func Parse(filename, content string) (Migration, error) {
	fail := func(format string, args ...any) (Migration, error) {
		return Migration{}, fmt.Errorf("%s: %s", filename, fmt.Sprintf(format, args...))
	}
	match := fileRe.FindStringSubmatch(filename)
	if match == nil {
		return fail("file name must look like 20261229143012_snake_case_name.sql (create it with `migrate new`)")
	}
	version, _ := strconv.Atoi(match[1])
	if version == 0 {
		return fail("versions start at 0001")
	}
	if len(match[1]) == len(stampLayout) {
		if _, err := time.Parse(stampLayout, match[1]); err != nil {
			return fail("%s is not a YYYYMMDDHHMMSS time", match[1])
		}
	}
	m := Migration{Version: version, Name: match[2]}

	// Normalise line endings so a checkout with CRLF doesn't change checksums.
	content = strings.ReplaceAll(content, "\r\n", "\n")

	const (
		header = iota
		up
		down
	)
	section := header
	var upLines, downLines []string
	for i, line := range strings.Split(content, "\n") {
		d := directiveRe.FindStringSubmatch(strings.TrimSpace(line))
		if d == nil {
			switch section {
			case header:
				if isSQL(line) {
					return fail("line %d: SQL before '-- migrate:up'", i+1)
				}
			case up:
				upLines = append(upLines, line)
			case down:
				downLines = append(downLines, line)
			}
			continue
		}
		name, arg := d[1], d[2]
		switch {
		case name == "no-transaction" && arg == "":
			if section != header {
				return fail("line %d: '-- migrate:no-transaction' must come before '-- migrate:up'", i+1)
			}
			m.NoTransaction = true
		case name == "up" && arg == "":
			if section != header {
				return fail("line %d: duplicate or misplaced '-- migrate:up'", i+1)
			}
			section = up
		case name == "down" && (arg == "" || arg == "irreversible"):
			if section != up {
				return fail("line %d: '-- migrate:down' must come once, after '-- migrate:up'", i+1)
			}
			section = down
			m.Irreversible = arg == "irreversible"
		default:
			return fail("line %d: unknown directive %q (expected up, down, down irreversible or no-transaction)", i+1, strings.TrimSpace(line))
		}
	}

	if section == header {
		return fail("missing '-- migrate:up'")
	}
	if section == up {
		return fail("missing '-- migrate:down' (use '-- migrate:down irreversible' if it can't be undone)")
	}
	m.Up = strings.TrimSpace(strings.Join(upLines, "\n"))
	m.Down = strings.TrimSpace(strings.Join(downLines, "\n"))
	if !isSQL(m.Up) {
		return fail("up section is empty")
	}
	if m.Irreversible && isSQL(m.Down) {
		return fail("down section is marked irreversible but contains SQL")
	}
	if !m.Irreversible && !isSQL(m.Down) {
		return fail("down section is empty; write the rollback or mark it '-- migrate:down irreversible'")
	}
	sum := sha256.Sum256([]byte(m.Up))
	m.Checksum = hex.EncodeToString(sum[:])
	return m, nil
}

// isSQL reports whether s contains anything besides whitespace and -- comments.
func isSQL(s string) bool {
	for line := range strings.SplitSeq(s, "\n") {
		line = strings.TrimSpace(line)
		if line != "" && !strings.HasPrefix(line, "--") {
			return true
		}
	}
	return false
}

const newFileTemplate = `-- migrate:up


-- migrate:down

`

// NewFile creates a migration in dir, timestamped now, and returns its path.
// name is converted to snake_case ("Add user email" -> add_user_email).
func NewFile(dir, name string) (string, error) {
	slug := strings.Trim(regexp.MustCompile(`[^a-z0-9]+`).ReplaceAllString(strings.ToLower(name), "_"), "_")
	if slug == "" {
		return "", fmt.Errorf("migration name %q has no usable characters", name)
	}
	version, err := nextStamp(dir, time.Now())
	if err != nil {
		return "", err
	}
	path := filepath.Join(dir, Migration{Version: version, Name: slug}.Filename())
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		return "", err
	}
	defer f.Close()
	if _, err := f.WriteString(newFileTemplate); err != nil {
		return "", err
	}
	return path, nil
}

// nextStamp returns now as a version, or the second after dir's last migration if that is later, so
// the result always sorts last. It goes by file name, because a half-written migration doesn't parse.
func nextStamp(dir string, now time.Time) (int, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return 0, fmt.Errorf("read migrations dir: %w", err)
	}
	next := now.UTC().Truncate(time.Second)
	for _, e := range entries {
		match := fileRe.FindStringSubmatch(e.Name())
		if match == nil {
			continue
		}
		if t, err := time.Parse(stampLayout, match[1]); err == nil && !t.Before(next) {
			next = t.Add(time.Second)
		}
	}
	return strconv.Atoi(next.Format(stampLayout))
}
