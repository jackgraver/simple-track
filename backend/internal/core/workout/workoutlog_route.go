package workout

import (
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"be-simpletracker/internal/api/apierr"
	"be-simpletracker/internal/api/days"
	"be-simpletracker/internal/api/query"
	"be-simpletracker/internal/clock"

	"github.com/gin-gonic/gin"
)

func getWorkoutToday(c *gin.Context) {
	day, err := GetOrCreateToday(c.Request.Context(), days.Offset(c))
	if err != nil {
		respondError(c, err)
		return
	}

	c.JSON(http.StatusOK, day)
}

func getWorkoutMonth(c *gin.Context) {
	offset, err := query.Int(c, query.IntVar{
		Key:        "monthoffset",
		Default:    0,
		ErrInvalid: "monthoffset must be an integer",
	})
	if err != nil {
		respondError(c, err)
		return
	}

	data, err := GetMonthWorkoutLogs(c.Request.Context(), offset)
	if err != nil {
		respondError(c, err)
		return
	}

	c.JSON(http.StatusOK, data)
}

func getPreviousWorkout(c *gin.Context) {
	offset := days.Offset(c)
	payload, err := GetPreviousWorkoutView(c.Request.Context(), offset)
	if err != nil {
		respondError(c, err)
		return
	}

	c.JSON(http.StatusOK, payload)
}

type switchPlanRequest struct {
	PlanID  *uint   `json:"plan_id"`
	PlanIDs *[]uint `json:"plan_ids"`
}

func switchPlan(c *gin.Context) {
	offset := days.Offset(c)
	var req switchPlanRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		apierr.BadRequest(c, "Invalid request body")
		return
	}
	var payload PreviousWorkoutResponse
	var err error
	if req.PlanIDs != nil {
		payload, err = SetDayPlans(c.Request.Context(), offset, *req.PlanIDs)
	} else {
		payload, err = SwitchPlan(c.Request.Context(), offset, req.PlanID)
	}
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, payload)
}

func getWorkoutActivity(c *gin.Context) {
	mode := strings.TrimSpace(strings.ToLower(c.Query("mode")))
	if mode == "" {
		mode = "rolling"
	}

	weeks, err := query.Int(c, query.IntVar{
		Key:        "weeks",
		Default:    52,
		ErrInvalid: "weeks must be an integer",
	})
	if err != nil {
		respondError(c, err)
		return
	}
	data, err := GetWorkoutActivity(c.Request.Context(), mode, weeks)
	if err != nil {
		if errors.Is(err, ErrInvalidActivityMode) {
			apierr.BadRequest(c, "mode must be year or rolling")
			return
		}
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, data)
}

func getWorkoutTimingStats(c *gin.Context) {
	days, err := query.Int(c, query.IntVar{Key: "days", Default: 90, ErrInvalid: "days must be an integer"})
	if err != nil {
		apierr.BadRequest(c, err.Error())
		return
	}
	q := TimingQuery{Days: days}
	if raw := c.Query("plan_ids"); raw != "" {
		for _, part := range strings.Split(raw, ",") {
			id, err := strconv.ParseUint(strings.TrimSpace(part), 10, 64)
			if err != nil || id == 0 {
				apierr.BadRequest(c, "plan_ids must be comma-separated positive integers")
				return
			}
			q.PlanIDs = append(q.PlanIDs, uint(id))
		}
	}
	if raw := c.Query("before"); raw != "" {
		before, err := time.ParseInLocation("2006-01-02", raw, clock.Now().Location())
		if err != nil {
			apierr.BadRequest(c, "before must be YYYY-MM-DD")
			return
		}
		q.Before = &before
	}
	stats, err := GetWorkoutTimingStats(c.Request.Context(), q)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, stats)
}
