package days

import (
	"net/http"

	"be-simpletracker/internal/api/apierr"
	"be-simpletracker/internal/api/query"
	"be-simpletracker/internal/clock"
	"be-simpletracker/internal/userday"

	"github.com/gin-gonic/gin"
)

const ginContextKeyDayOffset = "dayOffset"

// OffsetMiddleware parses the "offset" query param (days from today: 0 = today)
// and stores it on the gin context for Offset. A "date" param (YYYY-MM-DD) takes
// precedence: it names the calendar day outright, the same way POST /workout/sets reads its date.
func OffsetMiddleware() gin.HandlerFunc {
	spec := query.IntVar{
		Key:        "offset",
		Default:    0,
		ErrInvalid: "offset must be an integer",
	}
	return func(c *gin.Context) {
		if raw := c.Query("date"); raw != "" {
			day, err := clock.ParseDay(raw)
			if err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"error": "date must be YYYY-MM-DD"})
				c.Abort()
				return
			}
			today, err := userday.Today(c.Request.Context())
			if err != nil {
				apierr.Respond(c, err)
				c.Abort()
				return
			}
			c.Set(ginContextKeyDayOffset, today.DaysSince(day))
			c.Next()
			return
		}
		dayOffset, err := query.Int(c, spec)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			c.Abort()
			return
		}
		c.Set(ginContextKeyDayOffset, dayOffset)
		c.Next()
	}
}

// Offset returns the day offset set by OffsetMiddleware.
func Offset(c *gin.Context) int {
	v, _ := c.Get(ginContextKeyDayOffset)
	return v.(int)
}
