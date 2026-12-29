package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"strings"

	"be-simpletracker/internal/database"
	"be-simpletracker/internal/env"
	"be-simpletracker/internal/migrate"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

func renumber(ctx context.Context, dir, old, newVersion string) error {
	to, err := optionalInt(newVersion, 0)
	if err != nil || to == 0 {
		return errors.New("usage: migrate renumber OLD NEW")
	}
	if err := env.Load(); err != nil {
		return err
	}
	dsn, err := database.OwnerDSN()
	if err != nil {
		return err
	}
	if err := requireDevDatabase(dsn); err != nil {
		return err
	}
	landed, err := migrate.LandedFiles(ctx, dir)
	if err != nil {
		return err
	}
	db, err := openExisting(ctx, dsn)
	if err != nil {
		return err
	}
	if db == nil {
		fmt.Println("migrate: this checkout has no dev database yet, so only files are renamed")
	} else {
		defer db.Close()
	}
	if err := migrate.Renumber(ctx, db, dir, landed, old, to, logf); err != nil {
		return err
	}
	fmt.Println("migrate: renumbered; update anything else that names the old number (tests, docs), then run `migrate up`, or restart the dev stack if it had failed to start")
	return nil
}

// requireDevDatabase accepts only the database that dev/env.sh gave this checkout, on this machine.
func requireDevDatabase(dsn string) error {
	if env.IsProduction() {
		return errors.New("renumber refuses to run with APP_ENV=production")
	}
	cfg, err := pgx.ParseConfig(dsn)
	if err != nil {
		return err
	}
	hosts := []string{cfg.Host}
	for _, f := range cfg.Fallbacks {
		hosts = append(hosts, f.Host)
	}
	for _, h := range hosts {
		if h != "localhost" && h != "127.0.0.1" && h != "::1" {
			return fmt.Errorf("renumber only works on a local dev database, not on host %q", h)
		}
	}
	if want := env.OptionalString("DEV_DB_NAME"); want == "" || cfg.Database != want {
		return fmt.Errorf("renumber only works on this checkout's dev database (%q), not on %q: run it as `./bin/dev migrate renumber`", want, cfg.Database)
	}
	return nil
}

// openExisting returns nil when the server is up but the database was never created, as in a
// worktree whose stack hasn't run.
func openExisting(ctx context.Context, dsn string) (*sql.DB, error) {
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		return nil, err
	}
	err = db.PingContext(ctx)
	if err == nil {
		return db, nil
	}
	db.Close()
	const invalidCatalogName = "3D000"
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == invalidCatalogName {
		return nil, nil
	}
	return nil, fmt.Errorf("dev database (is it running? `./bin/dev start` starts it): %w", err)
}

// warnUnmerged is best effort: `new` also works without git.
func warnUnmerged(dir string) {
	landed, err := migrate.LandedFiles(context.Background(), dir)
	if err != nil {
		return
	}
	if missing := migrate.UnmergedLanded(dir, landed); len(missing) > 0 {
		fmt.Fprintf(os.Stderr, "migrate: warning: origin/main has migrations this branch doesn't (%s); merge it before applying the new one, or `migrate renumber` it later\n",
			strings.Join(missing, ", "))
	}
}
