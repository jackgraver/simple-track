package diet

import (
	"net/http"

	"be-simpletracker/internal/api/apierr"
	"be-simpletracker/internal/api/bind"
	"be-simpletracker/internal/api/days"
	"be-simpletracker/internal/clock"

	"github.com/gin-gonic/gin"
)

func getMealPlanToday(c *gin.Context) {
	// Offsets: until simple-track-142.6 (days.FromQuery)
	date, err := days.FromQuery(c)
	if err != nil {
		apierr.Respond(c, err)
		return
	}
	day, tot, err := MealPlanOn(c.Request.Context(), date)
	if err != nil {
		apierr.Respond(c, err)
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
	dates, err := daysFromQuery(c)
	if err != nil {
		apierr.Respond(c, err)
		return
	}
	days, err := DaysOn(c.Request.Context(), dates)
	if err != nil {
		apierr.Respond(c, err)
		return
	}
	out := make([]gin.H, len(days))
	for i, d := range days {
		out[i] = dayWithTotalsResponse(d)
	}
	c.JSON(http.StatusOK, gin.H{
		"days":  out,
		"today": clock.Now(),
	})
}

func getMealPlanWeek(c *gin.Context) {
	data, err := MealPlanWeek(c.Request.Context())
	if err != nil {
		apierr.Respond(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"days":  data,
		"today": clock.Now(),
	})
}

func getMonthPlannedSummary(c *gin.Context) {
	first, err := monthFromQuery(c)
	if err != nil {
		apierr.Respond(c, err)
		return
	}
	unlogged, all, err := MonthPlannedSummary(c.Request.Context(), first)
	if err != nil {
		apierr.Respond(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"planned_counts": unlogged,
		"meal_counts":    all,
	})
}

func getMealPlanMonth(c *gin.Context) {
	first, err := monthFromQuery(c)
	if err != nil {
		apierr.Respond(c, err)
		return
	}
	days, err := MealPlanMonth(c.Request.Context(), first)
	if err != nil {
		apierr.Respond(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"days":  days,
		"today": clock.Now(),
		"range": gin.H{
			"start": first,
			"end":   lastOfMonth(first),
		},
		"month": first.Time().Month(),
	})
}

func getMealPlanDay(c *gin.Context) {
	id64, ok := bind.ID(c, "id")
	if !ok {
		return
	}
	day, tot, err := MealPlanDay(c.Request.Context(), id64)
	if err != nil {
		apierr.Respond(c, err)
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
		apierr.Respond(c, err)
		return
	}
	c.JSON(http.StatusOK, goals)
}
