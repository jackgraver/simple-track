package upstream

import (
	"context"
	"time"
)

// Clock is the time source of everything here that waits or expires, so tests need no sleeps.
// The default is the real clock, not internal/clock: these are durations, which the e2e suite's
// moved clock would break.
type Clock interface {
	Now() time.Time
	// Sleep waits for d, or returns ctx's error if that ends first.
	Sleep(ctx context.Context, d time.Duration) error
}

type realClock struct{}

func (realClock) Now() time.Time { return time.Now() }

func (realClock) Sleep(ctx context.Context, d time.Duration) error {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-t.C:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
