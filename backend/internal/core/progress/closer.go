package progress

import (
	"context"
	"log/slog"
	"time"

	"be-simpletracker/internal/core/progress/service"
	"be-simpletracker/internal/database"

	"gorm.io/gorm"
)

// DefaultCloseInterval is how often RunCloser looks for weeks to close.
const DefaultCloseInterval = 15 * time.Minute

// RunCloser closes due weeks every interval until ctx ends. It is the backstop for weeks nobody
// opens; opening a closed week closes it too.
func RunCloser(ctx context.Context, db *gorm.DB, interval time.Duration) {
	t := time.NewTicker(interval)
	defer t.Stop()
	for {
		CloseAllDueWeeks(ctx, db)
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
	}
}

// CloseAllDueWeeks closes due weeks for every user, each in a transaction of its own as that
// user. One user's failure is logged and doesn't stop the rest. It returns the weeks written.
func CloseAllDueWeeks(ctx context.Context, db *gorm.DB) int {
	ids, err := database.ActiveUserIDs(ctx, db)
	if err != nil {
		if ctx.Err() == nil {
			slog.Error("list users", "event", "progress.close", "err", err)
		}
		return 0
	}
	total := 0
	for _, id := range ids {
		if ctx.Err() != nil {
			break
		}
		var n int
		err := database.RunAsUser(ctx, db, id, func(ctx context.Context) (err error) {
			n, err = service.CloseDueWeeks(ctx)
			return err
		})
		if err != nil {
			slog.Error("close weeks", "event", "progress.close", "user", id, "err", err)
			continue
		}
		if n > 0 {
			slog.Info("closed weeks", "event", "progress.close", "user", id, "weeks", n)
		}
		total += n
	}
	return total
}
