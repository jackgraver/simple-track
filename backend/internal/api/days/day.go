package days

import (
	"be-simpletracker/internal/api/apierr"
	"be-simpletracker/internal/clock"

	"github.com/gin-gonic/gin"
)

// Require reads the day a request names (YYYY-MM-DD). A missing one is an error, never today: the
// server's today may not be the day on the user's screen.
func Require(raw string) (clock.Day, error) { return RequireField("date", raw) }

// RequireField is Require for a day sent under another name.
func RequireField(field, raw string) (clock.Day, error) {
	if raw == "" {
		return clock.Day{}, apierr.Invalidf("%s is required (YYYY-MM-DD)", field)
	}
	day, err := clock.ParseDay(raw)
	if err != nil {
		return clock.Day{}, apierr.Invalidf("%s must be YYYY-MM-DD", field)
	}
	return day, nil
}

// FromQuery is Require for the "date" query param.
func FromQuery(c *gin.Context) (clock.Day, error) { return Require(c.Query("date")) }
