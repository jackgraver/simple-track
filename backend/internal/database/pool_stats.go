package database

import (
	"context"
	"database/sql"
	"log/slog"
	"time"

	"be-simpletracker/internal/logx"

	"gorm.io/gorm"
)

// PoolFields is the pool's current state as log attributes (cumulative counters included).
func PoolFields(db *gorm.DB) []slog.Attr {
	sqlDB, err := db.DB()
	if err != nil {
		return nil
	}
	s := sqlDB.Stats()
	return []slog.Attr{
		slog.Int("open", s.OpenConnections),
		slog.Int("in_use", s.InUse),
		slog.Int("idle", s.Idle),
		slog.Int("max_open", s.MaxOpenConnections),
		slog.Int64("wait_count", s.WaitCount),
		slog.Float64("wait_ms", float64(s.WaitDuration.Microseconds())/1000),
		slog.Int64("max_idle_closed", s.MaxIdleClosed),
		slog.Int64("max_lifetime_closed", s.MaxLifetimeClosed),
	}
}

// LogPoolStats logs the pool's state every interval until ctx is done ("db.pool"). Counters are
// deltas since the previous tick. The line is a warning when requests had to wait for a
// connection in the interval, and debug otherwise.
func LogPoolStats(ctx context.Context, db *gorm.DB, interval time.Duration) {
	sqlDB, err := db.DB()
	if err != nil || interval <= 0 {
		return
	}
	t := time.NewTicker(interval)
	defer t.Stop()
	prev := sqlDB.Stats()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
		cur := sqlDB.Stats()
		logPoolDelta(ctx, prev, cur)
		prev = cur
	}
}

func logPoolDelta(ctx context.Context, prev, cur sql.DBStats) {
	waits := cur.WaitCount - prev.WaitCount
	attrs := []any{
		slog.String("event", "db.pool"),
		slog.Int("open", cur.OpenConnections),
		slog.Int("in_use", cur.InUse),
		slog.Int("idle", cur.Idle),
		slog.Int("max_open", cur.MaxOpenConnections),
		slog.Int64("wait_count_delta", waits),
		slog.Float64("wait_ms_delta", float64((cur.WaitDuration-prev.WaitDuration).Microseconds())/1000),
		slog.Int64("max_idle_closed_delta", cur.MaxIdleClosed-prev.MaxIdleClosed),
		slog.Int64("max_lifetime_closed_delta", cur.MaxLifetimeClosed-prev.MaxLifetimeClosed),
	}
	l := logx.From(ctx)
	if waits > 0 {
		l.Warn("database pool blocked requests", attrs...)
		return
	}
	l.Debug("database pool", attrs...)
}
