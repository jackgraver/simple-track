package days

import (
	"context"
	"time"

	"be-simpletracker/internal/api/apierr"
	"be-simpletracker/internal/clock"
	"be-simpletracker/internal/userday"
)

// Parse reads YYYY-MM-DD into the stored form of the timestamptz columns (clock.Day.Midnight);
// empty means the user's today. For money, where the date is optional.
func Parse(ctx context.Context, dateStr string) (time.Time, error) {
	if dateStr == "" {
		return userday.Midnight(ctx, 0)
	}
	day, err := clock.ParseDay(dateStr)
	if err != nil {
		return time.Time{}, apierr.Invalid("invalid date, expected YYYY-MM-DD")
	}
	return day.Midnight(), nil
}
