package controller

import (
	"be-simpletracker/internal/core/workout/services"
	"be-simpletracker/internal/utils"
	"be-simpletracker/internal/utils/apierr"
	"errors"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

func GetWorkoutToday(c *gin.Context) {
	day, err := services.GetOrCreateToday(c.Request.Context(), utils.GetDayOffset(c))
	if err != nil {
		respondError(c, err)
		return
	}

	c.JSON(http.StatusOK, day)
}

func GetWorkoutMonth(c *gin.Context) {
	offset, err := utils.ParseQueryInt(c, utils.QueryIntVar{
		Key:        "monthoffset",
		Default:    0,
		ErrInvalid: "monthoffset must be an integer",
	})
	if err != nil {
		respondError(c, err)
		return
	}

	data, err := services.GetMonthWorkoutLogs(c.Request.Context(), offset)
	if err != nil {
		respondError(c, err)
		return
	}

	c.JSON(http.StatusOK, data)
}

func GetPreviousWorkout(c *gin.Context) {
	offset := utils.GetDayOffset(c)
	payload, err := services.GetPreviousWorkoutView(c.Request.Context(), offset)
	if err != nil {
		respondError(c, err)
		return
	}

	c.JSON(http.StatusOK, payload)
}

// plan_ids sets every routine of the day, in order; plan_id (null: rest day) sets just one.
type switchPlanRequest struct {
	PlanID  *uint   `json:"plan_id"`
	PlanIDs *[]uint `json:"plan_ids"`
}

func SwitchPlan(c *gin.Context) {
	offset := utils.GetDayOffset(c)
	var req switchPlanRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		apierr.BadRequest(c, "Invalid request body")
		return
	}
	var payload services.PreviousWorkoutResponse
	var err error
	if req.PlanIDs != nil {
		payload, err = services.SetDayPlans(c.Request.Context(), offset, *req.PlanIDs)
	} else {
		payload, err = services.SwitchPlan(c.Request.Context(), offset, req.PlanID)
	}
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, payload)
}

func GetWorkoutActivity(c *gin.Context) {
	mode := strings.TrimSpace(strings.ToLower(c.Query("mode")))
	if mode == "" {
		mode = "rolling"
	}

	weeks, err := utils.ParseQueryInt(c, utils.QueryIntVar{
		Key:        "weeks",
		Default:    52,
		ErrInvalid: "weeks must be an integer",
	})
	if err != nil {
		respondError(c, err)
		return
	}
	data, err := services.GetWorkoutActivity(c.Request.Context(), mode, weeks)
	if err != nil {
		if errors.Is(err, services.ErrInvalidActivityMode) {
			apierr.BadRequest(c, "mode must be year or rolling")
			return
		}
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, data)
}
