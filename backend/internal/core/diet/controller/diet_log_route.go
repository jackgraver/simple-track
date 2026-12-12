package controller

import (
	"net/http"
	"strconv"

	"be-simpletracker/internal/api/apierr"
	"be-simpletracker/internal/api/days"
	"be-simpletracker/internal/api/query"
	"be-simpletracker/internal/clock"
	"be-simpletracker/internal/core/diet/services"

	"github.com/gin-gonic/gin"
)

func GetMealPlanToday(c *gin.Context) {
	offset := days.Offset(c)
	day, tot, err := services.MealPlanToday(c.Request.Context(), offset)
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

func GetMealPlanWeek(c *gin.Context) {
	data, err := services.MealPlanWeek(c.Request.Context())
	if err != nil {
		respondErr(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"days":  data,
		"today": clock.Now(),
	})
}

func GetMonthPlannedSummary(c *gin.Context) {
	offset, err := query.Int(c, monthOffsetQuery)
	if err != nil {
		apierr.BadRequest(c, err.Error())
		return
	}
	counts, err := services.MonthPlannedSummary(c.Request.Context(), offset)
	if err != nil {
		respondErr(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"planned_counts": counts,
		"month_offset":   offset,
	})
}

func GetMealPlanMonth(c *gin.Context) {
	offset, err := query.Int(c, monthOffsetQuery)
	if err != nil {
		apierr.BadRequest(c, err.Error())
		return
	}
	days, startOfMonth, endOfMonth, month, err := services.MealPlanMonth(c.Request.Context(), offset)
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

func GetMealPlanDay(c *gin.Context) {
	idStr := c.Param("id")
	id64, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		apierr.BadRequest(c, "Invalid ID")
		return
	}
	day, tot, err := services.MealPlanDay(c.Request.Context(), uint(id64))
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

func GetGoalsToday(c *gin.Context) {
	goals, err := services.GoalsToday(c.Request.Context())
	if err != nil {
		respondErr(c, err)
		return
	}
	c.JSON(http.StatusOK, goals)
}
