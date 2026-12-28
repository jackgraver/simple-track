package diet

import (
	"context"
	"strconv"
	"strings"
	"time"

	"be-simpletracker/internal/api/apierr"
	"be-simpletracker/internal/api/query"
	"be-simpletracker/internal/clock"
	"be-simpletracker/internal/userday"

	"github.com/gin-gonic/gin"
)

// dayField is the day a request body names, embedded in the body's struct.
type dayField struct {
	Date *clock.Day `json:"date"`
	// Offsets: until simple-track-142.6
	Offset int `json:"offset"`
}

func (f dayField) day(ctx context.Context) (clock.Day, error) {
	if f.Date != nil {
		return *f.Date, nil
	}
	// Offsets: until simple-track-142.6
	today, err := userday.Today(ctx)
	if err != nil {
		return clock.Day{}, err
	}
	return today.AddDays(-f.Offset), nil
}

// daysFromQuery reads the repeated "date" param, 1 to MaxDaysPerRequest times.
func daysFromQuery(c *gin.Context) ([]clock.Day, error) {
	raw := c.QueryArray("date")
	if len(raw) == 0 && len(c.QueryArray("offset")) > 0 {
		// Offsets: until simple-track-142.6
		return daysFromOffsets(c)
	}
	if len(raw) == 0 || len(raw) > MaxDaysPerRequest {
		return nil, apierr.Invalidf("date must be given 1 to %d times", MaxDaysPerRequest)
	}
	out := make([]clock.Day, len(raw))
	for i, s := range raw {
		day, err := clock.ParseDay(s)
		if err != nil {
			return nil, apierr.Invalid("date must be YYYY-MM-DD")
		}
		out[i] = day
	}
	return out, nil
}

// Offsets: until simple-track-142.6
func daysFromOffsets(c *gin.Context) ([]clock.Day, error) {
	raw := c.QueryArray("offset")
	if len(raw) > MaxDaysPerRequest {
		return nil, apierr.Invalidf("offset must be given 1 to %d times", MaxDaysPerRequest)
	}
	today, err := userday.Today(c.Request.Context())
	if err != nil {
		return nil, err
	}
	out := make([]clock.Day, len(raw))
	for i, s := range raw {
		n, err := strconv.Atoi(strings.TrimSpace(s))
		if err != nil {
			return nil, apierr.Invalid("offset must be an integer")
		}
		out[i] = today.AddDays(-n)
	}
	return out, nil
}

// monthFromQuery is the 1st of the month named by the "month" param (YYYY-MM).
func monthFromQuery(c *gin.Context) (clock.Day, error) {
	if raw := c.Query("month"); raw != "" {
		first, err := clock.ParseDay(raw + "-01")
		if err != nil {
			return clock.Day{}, apierr.Invalid("month must be YYYY-MM")
		}
		return first, nil
	}
	// Offsets: until simple-track-142.6
	offset, err := query.Int(c, query.IntVar{Key: "monthoffset", ErrInvalid: "monthoffset must be an integer"})
	if err != nil {
		return clock.Day{}, apierr.Invalid(err.Error())
	}
	today, err := userday.Today(c.Request.Context())
	if err != nil {
		return clock.Day{}, err
	}
	t := today.Time()
	return clock.DayOf(time.Date(t.Year(), t.Month()+time.Month(offset), 1, 0, 0, 0, 0, time.UTC)), nil
}

func lastOfMonth(first clock.Day) clock.Day { return clock.DayOf(first.Time().AddDate(0, 1, -1)) }
