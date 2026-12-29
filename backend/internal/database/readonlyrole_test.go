package database

import (
	"context"
	"testing"
)

// simpletrack_readonly (migration 0056) is what keeps `dev prod:query` from writing, so its
// privileges are checked in a read-write transaction.
func TestReadonlyRole(t *testing.T) {
	db := migratedDB(t)
	ctx := context.Background()

	if _, err := db.Exec(`CREATE TABLE later_table (id bigserial PRIMARY KEY, note text)`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO users (username, password) VALUES ('someone', 'hash')`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO water_logs (user_id, date, amount_oz) SELECT id, now(), 1 FROM users`); err != nil {
		t.Fatal(err)
	}

	names := func(query string) []string {
		t.Helper()
		rows, err := db.Query(query)
		if err != nil {
			t.Fatal(err)
		}
		defer rows.Close()
		var out []string
		for rows.Next() {
			var n string
			if err := rows.Scan(&n); err != nil {
				t.Fatal(err)
			}
			out = append(out, n)
		}
		return out
	}

	var super, createrole, createdb, hasPassword bool
	if err := db.QueryRow(`SELECT rolsuper, rolcreaterole, rolcreatedb, rolpassword IS NOT NULL
		FROM pg_authid WHERE rolname = 'simpletrack_readonly'`).Scan(&super, &createrole, &createdb, &hasPassword); err != nil {
		t.Fatal(err)
	}
	if super || createrole || createdb || hasPassword {
		t.Errorf("super=%v createrole=%v createdb=%v password=%v, want none", super, createrole, createdb, hasPassword)
	}
	if n := names(`SELECT unnest(setconfig) FROM pg_db_role_setting
		WHERE setrole = 'simpletrack_readonly'::regrole AND setdatabase = 0`); len(n) != 3 {
		t.Errorf("role settings = %v, want read-only and both timeouts", n)
	}

	if n := names(`SELECT table_name || ' ' || privilege_type FROM information_schema.role_table_grants
		WHERE grantee = 'simpletrack_readonly' AND privilege_type <> 'SELECT'`); len(n) > 0 {
		t.Errorf("more than SELECT granted: %v", n)
	}
	if n := names(`SELECT relname FROM pg_class WHERE relnamespace = 'public'::regnamespace AND relkind = 'r'
		AND relname NOT IN ('users', 'user_setup_tokens')
		AND NOT has_table_privilege('simpletrack_readonly', oid, 'SELECT')`); len(n) > 0 {
		t.Errorf("unreadable tables: %v", n)
	}
	if n := names(`SELECT attname FROM pg_attribute
		WHERE attrelid = 'public.users'::regclass AND attnum > 0 AND NOT attisdropped AND attname <> 'password'
		AND NOT has_column_privilege('simpletrack_readonly', attrelid, attnum, 'SELECT')`); len(n) > 0 {
		t.Errorf("users columns %v need a GRANT SELECT (col) ON users TO simpletrack_readonly in their migration (unless secret)", n)
	}

	c, err := db.Conn(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	if _, err := c.ExecContext(ctx, "SET ROLE simpletrack_readonly"); err != nil {
		t.Fatal(err)
	}
	defer c.ExecContext(ctx, "RESET ROLE")

	var n int
	if err := c.QueryRowContext(ctx, `SELECT count(*) FROM water_logs`).Scan(&n); err != nil || n != 1 {
		t.Errorf("rows visible through RLS: %d (err %v), want 1", n, err)
	}
	for what, stmt := range map[string]string{
		"insert":               `INSERT INTO later_table (note) VALUES ('x')`,
		"update":               `UPDATE later_table SET note = 'y'`,
		"delete":               `DELETE FROM later_table`,
		"truncate":             `TRUNCATE later_table`,
		"create a table":       `CREATE TABLE made (id int)`,
		"run a program":        `COPY (SELECT 1) TO PROGRAM 'cat'`,
		"read password hashes": `SELECT password FROM users`,
		"read setup tokens":    `SELECT token_hash FROM user_setup_tokens`,
	} {
		if _, err := c.ExecContext(ctx, stmt); err == nil {
			t.Errorf("could %s (%s)", what, stmt)
		}
	}
}
