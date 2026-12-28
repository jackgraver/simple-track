package days

import (
	"context"
	"time"

	"be-simpletracker/internal/api/apierr"
	"be-simpletracker/internal/clock"
	"be-simpletracker/internal/userday"
)

// Parse reads YYYY-MM-DD as money stores it (clock.Day.Midnight);
// empty means the user's today.
func Parse(ctx context.Context, dateStr string) (time.Time, error) {
	if dateStr == "" {
		today, err := userday.Today(ctx)
		if err != nil {
			return time.Time{}, err
		}
		return today.Midnight(), nil
	}
	day, err := clock.ParseDay(dateStr)
	if err != nil {
		return time.Time{}, apierr.Invalid("invalid date, expected YYYY-MM-DD")
	}
	return day.Midnight(), nil
}
