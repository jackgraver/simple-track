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

type upsertCardioRequest struct {
	Minutes int    `json:"minutes" binding:"required,gte=0"`
	Type    string `json:"type"`
	Notes   string `json:"notes"`
}

func UpsertCardio(c *gin.Context) {
	offset := utils.GetDayOffset(c)
	var req upsertCardioRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		apierr.BadRequest(c, "Invalid request body")
		return
	}

	cardio, err := services.UpsertCardio(c.Request.Context(), offset, req.Minutes, req.Type, req.Notes)
	if err != nil {
		respondError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"cardio": cardio})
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

type switchPlanRequest struct {
	PlanID *uint `json:"plan_id"`
}

func SwitchPlan(c *gin.Context) {
	offset := utils.GetDayOffset(c)
	var req switchPlanRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		apierr.BadRequest(c, "Invalid request body")
		return
	}
	payload, err := services.SwitchPlan(c.Request.Context(), offset, req.PlanID)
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

type upsertMobilityRequest struct {
	Checked []string `json:"checked"`
}

func UpsertMobilityPre(c *gin.Context) {
	offset := utils.GetDayOffset(c)
	var req upsertMobilityRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		apierr.BadRequest(c, "Invalid request body")
		return
	}
	view, err := services.UpsertMobilityPre(c.Request.Context(), offset, req.Checked)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"mobility": view})
}

func UpsertMobilityPost(c *gin.Context) {
	offset := utils.GetDayOffset(c)
	var req upsertMobilityRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		apierr.BadRequest(c, "Invalid request body")
		return
	}
	view, err := services.UpsertMobilityPost(c.Request.Context(), offset, req.Checked)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"mobility": view})
}

type skipStepsRequest struct {
	Keys    []string `json:"keys"`
	Skipped bool     `json:"skipped"`
}

// POST /workout/logs/skip marks steps "won't do today" (skipped=false takes the mark off).
func SkipSteps(c *gin.Context) {
	offset := utils.GetDayOffset(c)
	var req skipStepsRequest
	if err := c.ShouldBindJSON(&req); err != nil || len(req.Keys) == 0 {
		apierr.BadRequest(c, "Invalid request body")
		return
	}
	day, err := services.SetStepsSkipped(c.Request.Context(), offset, req.Keys, req.Skipped)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"day": day})
}

type completeDayRequest struct {
	SkipSteps []string `json:"skip_steps"`
}

// POST /workout/logs/complete stamps the day done (optionally skipping the given steps in the same write).
func CompleteDay(c *gin.Context) {
	offset := utils.GetDayOffset(c)
	var req completeDayRequest
	if c.Request.ContentLength != 0 {
		if err := c.ShouldBindJSON(&req); err != nil {
			apierr.BadRequest(c, "Invalid request body")
			return
		}
	}
	day, err := services.CompleteDay(c.Request.Context(), offset, req.SkipSteps)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"day": day})
}

// DELETE /workout/logs/complete reopens a finished day for amending.
func ReopenDay(c *gin.Context) {
	day, err := services.ReopenDay(c.Request.Context(), utils.GetDayOffset(c))
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"day": day})
}
