package days

import (
	"be-simpletracker/internal/api/apierr"
	"be-simpletracker/internal/clock"

	"github.com/gin-gonic/gin"
)

// Require reads the day a request names (YYYY-MM-DD). A missing one is an error, never today: the
// server's today may not be the day on the user's screen.
func Require(raw string) (clock.Day, error) {
	if raw == "" {
		return clock.Day{}, apierr.Invalid("date is required (YYYY-MM-DD)")
	}
	day, err := clock.ParseDay(raw)
	if err != nil {
		return clock.Day{}, apierr.Invalid("date must be YYYY-MM-DD")
	}
	return day, nil
}

// FromQuery is Require for the "date" query param.
func FromQuery(c *gin.Context) (clock.Day, error) { return Require(c.Query("date")) }
