package days

import (
	"be-simpletracker/internal/api/apierr"
	"be-simpletracker/internal/api/query"
	"be-simpletracker/internal/clock"
	"be-simpletracker/internal/userday"

	"github.com/gin-gonic/gin"
)

// FromQuery is the day a request names: its "date" param (YYYY-MM-DD) as is, else "offset" days
// before the user's today, which tabs still running an older build send (simple-track-142.6 removes it).
func FromQuery(c *gin.Context) (clock.Day, error) {
	if raw := c.Query("date"); raw != "" {
		day, err := clock.ParseDay(raw)
		if err != nil {
			return clock.Day{}, apierr.Invalid("date must be YYYY-MM-DD")
		}
		return day, nil
	}
	offset, err := query.Int(c, query.IntVar{Key: "offset", ErrInvalid: "offset must be an integer"})
	if err != nil {
		return clock.Day{}, err
	}
	today, err := userday.Today(c.Request.Context())
	if err != nil {
		return clock.Day{}, err
	}
	return today.AddDays(-offset), nil
}
