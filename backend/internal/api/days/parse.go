package days

import (
	"context"
	"time"

	"be-simpletracker/internal/api/apierr"
	"be-simpletracker/internal/clock"
	"be-simpletracker/internal/userday"
)

// ParseDay reads YYYY-MM-DD; empty means the user's today.
func ParseDay(ctx context.Context, dateStr string) (clock.Day, error) {
	if dateStr == "" {
		return userday.Today(ctx)
	}
	day, err := clock.ParseDay(dateStr)
	if err != nil {
		return clock.Day{}, apierr.Invalid("invalid date, expected YYYY-MM-DD")
	}
	return day, nil
}

// Parse is ParseDay in the stored form of the timestamptz columns (clock.Day.Midnight).
func Parse(ctx context.Context, dateStr string) (time.Time, error) {
	day, err := ParseDay(ctx, dateStr)
	if err != nil {
		return time.Time{}, err
	}
	return day.Midnight(), nil
}
