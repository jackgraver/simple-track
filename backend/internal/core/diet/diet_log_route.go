package diet

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"be-simpletracker/internal/api/apierr"
	"be-simpletracker/internal/api/days"
	"be-simpletracker/internal/api/query"
	"be-simpletracker/internal/clock"

	"github.com/gin-gonic/gin"
)

func getMealPlanToday(c *gin.Context) {
	offset := days.Offset(c)
	day, tot, err := MealPlanToday(c.Request.Context(), offset)
	if err != nil {
		respondErr(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"day":           day,
		"totalCalories": tot.Calories,
		"totalProtein":  tot.Protein,
		"totalFiber":    tot.Fiber,
		"totalCarbs":    tot.Carbs,
		"totalFat":      tot.Fat,
		"today":         clock.Now(),
	})
}

func getMealPlanDays(c *gin.Context) {
	raw := c.QueryArray("offset")
	if len(raw) == 0 || len(raw) > MaxDaysPerRequest {
		apierr.BadRequest(c, fmt.Sprintf("offset must be given 1 to %d times", MaxDaysPerRequest))
		return
	}
	offsets := make([]int, len(raw))
	for i, s := range raw {
		n, err := strconv.Atoi(strings.TrimSpace(s))
		if err != nil {
			apierr.BadRequest(c, "offset must be an integer")
			return
		}
		offsets[i] = n
	}
	days, err := DaysForOffsets(c.Request.Context(), offsets)
	if err != nil {
		respondErr(c, err)
		return
	}
	out := make([]gin.H, len(days))
	for i, d := range days {
		h := dayWithTotalsResponse(d)
		h["offset"] = offsets[i]
		out[i] = h
	}
	c.JSON(http.StatusOK, gin.H{
		"days":  out,
		"today": clock.Now(),
	})
}

func getMealPlanWeek(c *gin.Context) {
	data, err := MealPlanWeek(c.Request.Context())
	if err != nil {
		respondErr(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"days":  data,
		"today": clock.Now(),
	})
}

func getMonthPlannedSummary(c *gin.Context) {
	offset, err := query.Int(c, monthOffsetQuery)
	if err != nil {
		apierr.BadRequest(c, err.Error())
		return
	}
	unlogged, all, err := MonthPlannedSummary(c.Request.Context(), offset)
	if err != nil {
		respondErr(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"planned_counts": unlogged,
		"meal_counts":    all,
		"month_offset":   offset,
	})
}

func getMealPlanMonth(c *gin.Context) {
	offset, err := query.Int(c, monthOffsetQuery)
	if err != nil {
		apierr.BadRequest(c, err.Error())
		return
	}
	days, startOfMonth, endOfMonth, month, err := MealPlanMonth(c.Request.Context(), offset)
	if err != nil {
		respondErr(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"days":  days,
		"today": clock.Now(),
		"range": gin.H{
			"start": startOfMonth,
			"end":   endOfMonth,
		},
		"month":  month,
		"offset": offset,
	})
}

func getMealPlanDay(c *gin.Context) {
	idStr := c.Param("id")
	id64, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		apierr.BadRequest(c, "Invalid ID")
		return
	}
	day, tot, err := MealPlanDay(c.Request.Context(), uint(id64))
	if err != nil {
		respondErr(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"day":           day,
		"totalCalories": tot.Calories,
		"totalProtein":  tot.Protein,
		"totalFiber":    tot.Fiber,
		"totalCarbs":    tot.Carbs,
		"totalFat":      tot.Fat,
	})
}

func getGoalsToday(c *gin.Context) {
	goals, err := GoalsToday(c.Request.Context())
	if err != nil {
		respondErr(c, err)
		return
	}
	c.JSON(http.StatusOK, goals)
}
