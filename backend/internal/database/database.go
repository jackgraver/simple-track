package database

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"fmt"
	"log/slog"
	"net/url"
	"strings"
	"sync"
	"time"

	"be-simpletracker/internal/clock"
	"be-simpletracker/internal/env"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// Two database roles (docs/ARCHITECTURE.md, "Database roles"):
//
//   - the app role (AppRole, DATABASE_URL / DATABASE_URL_PRODUCTION) is what the server
//     connects as: DML only, no ownership, so row-level security applies to it.
//   - the owner role (DATABASE_OWNER_URL) owns the schema. cmd/migrate, devseed, e2eseed and
//     devuser use it. Without DATABASE_OWNER_URL they fall back to the app DSN (a single-role
//     setup) with a warning: migrations then fail at their first DDL, while DML-only tools
//     (seeds, devuser) still work.

// There is no global connection: the server hands its pool to Middleware, and request code
// reaches it only through From(ctx) (request.go).

// ConnectApp opens the server's pool on the app DSN.
func ConnectApp() (*gorm.DB, error) {
	dsn, pool, err := config(AppDSN)
	if err != nil {
		return nil, err
	}
	return Open(dsn, pool)
}

// ConnectOwner opens a pool on the owner DSN. For
// migrations, seeds and the other dev/ops tools, never the server.
func ConnectOwner() (*gorm.DB, error) {
	dsn, pool, err := config(OwnerDSN)
	if err != nil {
		return nil, err
	}
	pool.MinConns = 0
	return Open(dsn, pool)
}

func config(dsnFn func() (string, error)) (string, Pool, error) {
	if err := env.Load(); err != nil {
		return "", Pool{}, err
	}
	dsn, err := dsnFn()
	if err != nil {
		return "", Pool{}, err
	}
	pool, err := PoolFromEnv()
	return dsn, pool, err
}

// Open connects to dsn (retrying briefly while Postgres starts) through a pgxpool. gorm's *sql.DB
// keeps no idle connections, so pgxpool alone decides which stay open; closing the *sql.DB
// closes the pgxpool.
func Open(dsn string, pool Pool) (*gorm.DB, error) {
	const maxAttempts = 3
	const retryDelay = time.Second * 3

	cfg, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		return nil, err
	}
	pool.apply(cfg)
	for attempt := 1; attempt <= maxAttempts; attempt++ {
		var db *gorm.DB
		db, err = openOnce(cfg)
		if err == nil {
			if err := Instrument(db); err != nil {
				return nil, err
			}
			slog.Info("postgres: connected", slog.String("event", "db.connected"), slog.String("pool", pool.String()))
			return db, nil
		}
		if attempt < maxAttempts {
			slog.Warn("postgres connection failed, retrying", slog.String("event", "db.connect_retry"),
				slog.Int("remaining", maxAttempts-attempt), slog.Any("err", err))
			time.Sleep(retryDelay)
		}
	}
	return nil, err
}

func openOnce(cfg *pgxpool.Config) (*gorm.DB, error) {
	pp, err := pgxpool.NewWithConfig(context.Background(), cfg.Copy())
	if err != nil {
		return nil, err
	}
	conn := &poolConnector{Connector: stdlib.GetPoolConnector(pp), pool: pp}
	sqlDB := sql.OpenDB(conn)
	sqlDB.SetMaxIdleConns(0)
	conn.db = sqlDB
	pools.Store(sqlDB, pp)
	db, err := gorm.Open(postgres.New(postgres.Config{Conn: sqlDB}), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
		// created_at/updated_at follow the server clock (moved only by the e2e suite).
		NowFunc: func() time.Time { return clock.Now().Local() },
	})
	if err != nil {
		sqlDB.Close()
		return nil, err
	}
	return db, nil
}

// pools maps each *sql.DB that Open made to its pgxpool, for LogPoolStats.
var pools sync.Map

// database/sql calls Close on its connector when the *sql.DB closes; the stdlib one doesn't
// close the pgxpool.
type poolConnector struct {
	driver.Connector
	pool *pgxpool.Pool
	db   *sql.DB
}

func (c *poolConnector) Close() error {
	pools.Delete(c.db)
	c.pool.Close()
	return nil
}

func pgxPoolOf(db *gorm.DB) *pgxpool.Pool {
	sqlDB, err := db.DB()
	if err != nil {
		return nil
	}
	p, _ := pools.Load(sqlDB)
	pp, _ := p.(*pgxpool.Pool)
	return pp
}

// AppDSN is the server's connection string: DATABASE_URL, else DATABASE_URL_PRODUCTION
// (production) or DATABASE_URL_DEVELOPMENT.
func AppDSN() (string, error) {
	if d := env.OptionalString("DATABASE_URL"); d != "" {
		if env.IsProduction() {
			if err := validateProductionPostgresDSN(d); err != nil {
				return "", err
			}
		}
		return d, nil
	}
	if env.IsProduction() {
		d, err := env.String("DATABASE_URL_PRODUCTION")
		if err != nil {
			return "", fmt.Errorf("production database: %w", err)
		}
		if err := validateProductionPostgresDSN(d); err != nil {
			return "", err
		}
		return d, nil
	}
	return env.StringOr("DATABASE_URL_DEVELOPMENT", "postgres://postgres:postgres@localhost:5432/simpletracker_dev?sslmode=disable"), nil
}

// OwnerDSN is the schema owner's connection string: DATABASE_OWNER_URL, else AppDSN.
func OwnerDSN() (string, error) {
	d := env.OptionalString("DATABASE_OWNER_URL")
	if d == "" {
		slog.Warn("database: DATABASE_OWNER_URL not set; using the app DSN as the owner", slog.String("event", "db.owner_url_missing"))
		return AppDSN()
	}
	if env.IsProduction() {
		if err := validateProductionPostgresDSN(d); err != nil {
			return "", fmt.Errorf("DATABASE_OWNER_URL: %w", err)
		}
	}
	return d, nil
}

func validateProductionPostgresDSN(dsn string) error {
	mode := postgresSSLMode(dsn)
	switch mode {
	case "require", "verify-ca", "verify-full":
		return nil
	case "disable":
		if strings.EqualFold(strings.TrimSpace(env.StringOr("DATABASE_ALLOW_INSECURE", "false")), "true") {
			return nil
		}
	default:
	}
	return fmt.Errorf("production database must use sslmode=require, verify-ca, or verify-full unless DATABASE_ALLOW_INSECURE=true")
}

func postgresSSLMode(dsn string) string {
	if parsed, err := url.Parse(dsn); err == nil && (parsed.Scheme == "postgres" || parsed.Scheme == "postgresql") {
		return strings.ToLower(strings.TrimSpace(parsed.Query().Get("sslmode")))
	}
	for _, field := range strings.Fields(dsn) {
		key, value, ok := strings.Cut(field, "=")
		if ok && strings.EqualFold(key, "sslmode") {
			return strings.ToLower(strings.Trim(value, "'\""))
		}
	}
	return ""
}
