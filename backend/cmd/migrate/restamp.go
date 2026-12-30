package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"be-simpletracker/internal/database"
	"be-simpletracker/internal/env"
	"be-simpletracker/internal/migrate"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

func restamp(ctx context.Context, dir, name string) error {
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
	if err := migrate.Restamp(ctx, db, dir, landed, name, logf); err != nil {
		return err
	}
	fmt.Println("migrate: restamped; run `migrate up` for any migrations that came with main")
	return nil
}

// requireDevDatabase accepts only the database that dev/env.sh gave this checkout, on this machine.
func requireDevDatabase(dsn string) error {
	if env.IsProduction() {
		return errors.New("restamp refuses to run with APP_ENV=production")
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
			return fmt.Errorf("restamp only works on a local dev database, not on host %q", h)
		}
	}
	if want := env.OptionalString("DEV_DB_NAME"); want == "" || cfg.Database != want {
		return fmt.Errorf("restamp only works on this checkout's dev database (%q), not on %q: run it as `./bin/dev migrate restamp`", want, cfg.Database)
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
