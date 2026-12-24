package database

import (
	"context"
	"log/slog"
	"time"

	"be-simpletracker/internal/logx"

	"github.com/jackc/pgx/v5/pgxpool"
	"gorm.io/gorm"
)

// LogPoolStats logs the pool's state every interval until ctx is done ("db.pool"). Counters are
// deltas since the previous tick. The line is info when a burst outgrew the warm connections (an
// acquire found no idle one, or extras were closed as idle), and debug otherwise, so lifetime
// recycling of the warm ones stays quiet.
func LogPoolStats(ctx context.Context, db *gorm.DB, interval time.Duration) {
	pool := pgxPoolOf(db)
	if pool == nil || interval <= 0 {
		return
	}
	t := time.NewTicker(interval)
	defer t.Stop()
	prev := poolCounters(pool.Stat())
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
		s := pool.Stat()
		cur := poolCounters(s)
		logPoolDelta(ctx, s, prev, cur)
		prev = cur
	}
}

type poolCounts struct {
	acquires, emptyAcquires, opened, idleClosed, lifetimeClosed int64
	emptyWait                                                   time.Duration
}

func poolCounters(s *pgxpool.Stat) poolCounts {
	return poolCounts{
		acquires:       s.AcquireCount(),
		emptyAcquires:  s.EmptyAcquireCount(),
		opened:         s.NewConnsCount(),
		idleClosed:     s.MaxIdleDestroyCount(),
		lifetimeClosed: s.MaxLifetimeDestroyCount(),
		emptyWait:      s.EmptyAcquireWaitTime(),
	}
}

func logPoolDelta(ctx context.Context, s *pgxpool.Stat, prev, cur poolCounts) {
	d := poolCounts{
		acquires:       cur.acquires - prev.acquires,
		emptyAcquires:  cur.emptyAcquires - prev.emptyAcquires,
		opened:         cur.opened - prev.opened,
		idleClosed:     cur.idleClosed - prev.idleClosed,
		lifetimeClosed: cur.lifetimeClosed - prev.lifetimeClosed,
		emptyWait:      cur.emptyWait - prev.emptyWait,
	}
	attrs := []any{
		slog.String("event", "db.pool"),
		slog.Int("total", int(s.TotalConns())),
		slog.Int("in_use", int(s.AcquiredConns())),
		slog.Int("idle", int(s.IdleConns())),
		slog.Int("max", int(s.MaxConns())),
		slog.Int64("acquires_delta", d.acquires),
		slog.Int64("empty_acquires_delta", d.emptyAcquires),
		slog.Float64("empty_acquire_wait_ms_delta", float64(d.emptyWait.Microseconds())/1000),
		slog.Int64("opened_delta", d.opened),
		slog.Int64("idle_closed_delta", d.idleClosed),
		slog.Int64("lifetime_closed_delta", d.lifetimeClosed),
	}
	l := logx.From(ctx)
	if d.emptyAcquires > 0 || d.idleClosed > 0 {
		l.Info("database pool", attrs...)
		return
	}
	l.Debug("database pool", attrs...)
}
