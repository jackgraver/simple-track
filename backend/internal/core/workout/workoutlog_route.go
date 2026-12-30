package workout

import (
	"net/http"
	"strconv"
	"strings"

	"be-simpletracker/internal/api/apierr"
	"be-simpletracker/internal/api/bind"
	"be-simpletracker/internal/api/days"
	"be-simpletracker/internal/api/query"
	"be-simpletracker/internal/clock"

	"github.com/gin-gonic/gin"
)

func getWorkoutToday(c *gin.Context) {
	day, err := days.FromQuery(c)
	if err != nil {
		apierr.Respond(c, err)
		return
	}
	log, err := GetOrCreateDay(c.Request.Context(), day)
	if err != nil {
		apierr.Respond(c, err)
		return
	}

	c.JSON(http.StatusOK, log)
}

func getPreviousWorkout(c *gin.Context) {
	day, err := days.FromQuery(c)
	if err != nil {
		apierr.Respond(c, err)
		return
	}
	payload, err := GetPreviousWorkoutView(c.Request.Context(), day)
	if err != nil {
		apierr.Respond(c, err)
		return
	}

	c.JSON(http.StatusOK, payload)
}

type switchPlanRequest struct {
	PlanID  *uint   `json:"plan_id"`
	PlanIDs *[]uint `json:"plan_ids"`
}

func switchPlan(c *gin.Context) {
	day, err := days.FromQuery(c)
	if err != nil {
		apierr.Respond(c, err)
		return
	}
	var req switchPlanRequest
	if !bind.JSON(c, &req) {
		return
	}
	var payload PreviousWorkoutResponse
	if req.PlanIDs != nil {
		payload, err = SetDayPlans(c.Request.Context(), day, *req.PlanIDs)
	} else {
		payload, err = SwitchPlan(c.Request.Context(), day, req.PlanID)
	}
	if err != nil {
		apierr.Respond(c, err)
		return
	}
	c.JSON(http.StatusOK, payload)
}

func previewSwitchPlan(c *gin.Context) {
	day, err := days.FromQuery(c)
	if err != nil {
		apierr.Respond(c, err)
		return
	}
	planIDs, err := planIDsFromQuery(c)
	if err != nil {
		apierr.Respond(c, err)
		return
	}
	payload, err := PreviewDayPlans(c.Request.Context(), day, planIDs)
	if err != nil {
		apierr.Respond(c, err)
		return
	}
	c.JSON(http.StatusOK, payload)
}

func planIDsFromQuery(c *gin.Context) ([]uint, error) {
	raw := c.Query("plan_ids")
	if raw == "" {
		return nil, nil
	}
	var ids []uint
	for _, part := range strings.Split(raw, ",") {
		id, err := strconv.ParseUint(strings.TrimSpace(part), 10, 64)
		if err != nil || id == 0 {
			return nil, apierr.Invalid("plan_ids must be comma-separated positive integers")
		}
		ids = append(ids, uint(id))
	}
	return ids, nil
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
		apierr.Respond(c, err)
		return
	}
	data, err := GetWorkoutActivity(c.Request.Context(), mode, weeks)
	if err != nil {
		apierr.Respond(c, err)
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
	if q.PlanIDs, err = planIDsFromQuery(c); err != nil {
		apierr.Respond(c, err)
		return
	}
	if raw := c.Query("before"); raw != "" {
		before, err := clock.ParseDay(raw)
		if err != nil {
			apierr.BadRequest(c, "before must be YYYY-MM-DD")
			return
		}
		q.Before = &before
	}
	stats, err := GetWorkoutTimingStats(c.Request.Context(), q)
	if err != nil {
		apierr.Respond(c, err)
		return
	}
	c.JSON(http.StatusOK, stats)
}
