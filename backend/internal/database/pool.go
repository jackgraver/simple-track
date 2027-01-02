package database

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Pool configures the pgxpool behind the server's *sql.DB. The defaults are sized for one server
// process on a small VPS serving a handful of family users, sharing Postgres' default
// max_connections (100) with deploy-time tools (migrate) and a psql session or two.
// A request holds its connection for the whole request transaction, so MaxConns is also the
// number of concurrent DB-touching requests; more queue rather than overload Postgres.
//
// MinConns stay open even when idle: opening a connection costs a backend fork and SCRAM auth,
// which queue on the VPS CPU when a page load fans out into ~15 parallel requests.
//
// MaxLifetime is long because a new connection is slow for more than its opening: Postgres loads
// table metadata, and plans each statement, once per connection. With a few users, connections
// recycled every half hour were nearly always cold, and the same one-row query took 30 ms instead of 1.
// The limit only bounds the memory a Postgres process builds up; most deploys come sooner.
type Pool struct {
	MinConns    int           // DB_MIN_CONNS: kept open and warm, opened at startup
	MaxConns    int           // DB_MAX_OPEN_CONNS: hard cap; requests beyond it wait for a free connection
	MaxLifetime time.Duration // DB_CONN_MAX_LIFETIME: recycle connections (server-side memory, config changes), with jitter
	MaxIdleTime time.Duration // DB_CONN_MAX_IDLE_TIME: close a connection above MinConns after this long idle
}

// DefaultPool is used for any DB_* variable that isn't set.
var DefaultPool = Pool{
	MinConns:    10,
	MaxConns:    20,
	MaxLifetime: 7 * 24 * time.Hour,
	MaxIdleTime: 5 * time.Minute,
}

// PoolFromEnv reads DB_MIN_CONNS, DB_MAX_OPEN_CONNS (integers) and DB_CONN_MAX_LIFETIME,
// DB_CONN_MAX_IDLE_TIME (Go durations, e.g. 30m). Unset or empty means the default; an
// invalid value is an error, so a typo can't silently fall back to something else.
func PoolFromEnv() (Pool, error) {
	p := DefaultPool
	var err error
	if p.MinConns, err = intEnv("DB_MIN_CONNS", p.MinConns, 0); err != nil {
		return p, err
	}
	if p.MaxConns, err = intEnv("DB_MAX_OPEN_CONNS", p.MaxConns, 1); err != nil {
		return p, err
	}
	if p.MaxLifetime, err = durationEnv("DB_CONN_MAX_LIFETIME", p.MaxLifetime); err != nil {
		return p, err
	}
	if p.MaxIdleTime, err = durationEnv("DB_CONN_MAX_IDLE_TIME", p.MaxIdleTime); err != nil {
		return p, err
	}
	if p.MinConns > p.MaxConns {
		p.MinConns = p.MaxConns
	}
	return p, nil
}

func (p Pool) apply(cfg *pgxpool.Config) {
	cfg.MinConns = int32(p.MinConns)
	cfg.MaxConns = int32(p.MaxConns)
	cfg.MaxConnLifetime = p.MaxLifetime
	cfg.MaxConnLifetimeJitter = p.MaxLifetime / 6
	cfg.MaxConnIdleTime = p.MaxIdleTime
}

func (p Pool) String() string {
	return fmt.Sprintf("pool: min %d, max %d, lifetime %s, idle time %s",
		p.MinConns, p.MaxConns, p.MaxLifetime, p.MaxIdleTime)
}

func intEnv(key string, fallback, min int) (int, error) {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		return fallback, nil
	}
	n, err := strconv.Atoi(v)
	if err != nil || n < min {
		return 0, fmt.Errorf("%s: want an integer >= %d, got %q", key, min, v)
	}
	return n, nil
}

func durationEnv(key string, fallback time.Duration) (time.Duration, error) {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		return fallback, nil
	}
	d, err := time.ParseDuration(v)
	if err != nil || d <= 0 {
		return 0, fmt.Errorf("%s: want a positive duration such as 30m, got %q", key, v)
	}
	return d, nil
}
