package diet

import (
	"be-simpletracker/internal/api/apierr"
	"be-simpletracker/internal/api/days"
	"be-simpletracker/internal/clock"

	"github.com/gin-gonic/gin"
)

// dayField is the day a request body names, embedded in the body's struct. It is a string, not a
// clock.Day, so a missing or malformed one gets its own message instead of a zero day.
type dayField struct {
	Date string `json:"date"`
}

func (f dayField) day() (clock.Day, error) { return days.Require(f.Date) }

// daysFromQuery reads the repeated "date" param, 1 to MaxDaysPerRequest times.
func daysFromQuery(c *gin.Context) ([]clock.Day, error) {
	raw := c.QueryArray("date")
	if len(raw) == 0 || len(raw) > MaxDaysPerRequest {
		return nil, apierr.Invalidf("date must be given 1 to %d times", MaxDaysPerRequest)
	}
	return parseDays("date", raw)
}

func parseDays(field string, raw []string) ([]clock.Day, error) {
	out := make([]clock.Day, len(raw))
	for i, s := range raw {
		day, err := days.RequireField(field, s)
		if err != nil {
			return nil, err
		}
		out[i] = day
	}
	return out, nil
}

// monthFromQuery is the 1st of the month named by the "month" param (YYYY-MM).
func monthFromQuery(c *gin.Context) (clock.Day, error) {
	raw := c.Query("month")
	if raw == "" {
		return clock.Day{}, apierr.Invalid("month is required (YYYY-MM)")
	}
	first, err := clock.ParseDay(raw + "-01")
	if err != nil {
		return clock.Day{}, apierr.Invalid("month must be YYYY-MM")
	}
	return first, nil
}

func lastOfMonth(first clock.Day) clock.Day { return clock.DayOf(first.Time().AddDate(0, 1, -1)) }
