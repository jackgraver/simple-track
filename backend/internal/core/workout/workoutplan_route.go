package workout

import (
	"errors"
	"net/http"
	"strconv"
	"strings"

	"be-simpletracker/internal/api/apierr"
	"be-simpletracker/internal/clock"
	"be-simpletracker/internal/core/workout/models"
	workoutrepo "be-simpletracker/internal/core/workout/repository"

	"github.com/gin-gonic/gin"
)

type workoutProgramRequest struct {
	Name string `json:"name" binding:"required"`
}

type createWorkoutPlanRequest struct {
	Name      string `json:"name" binding:"required"`
	DayOfWeek *int   `json:"day_of_week"`
}

func getAllWorkoutPrograms(c *gin.Context) {
	programs, err := GetAllWorkoutPrograms(c.Request.Context())
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"programs": programs})
}

func createWorkoutProgram(c *gin.Context) {
	var body workoutProgramRequest
	if err := c.ShouldBindJSON(&body); err != nil || strings.TrimSpace(body.Name) == "" {
		apierr.BadRequest(c, "name is required")
		return
	}
	program, err := CreateWorkoutProgram(c.Request.Context(), body.Name)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"program": program})
}

func createWorkoutPlan(c *gin.Context) {
	programID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		apierr.BadRequest(c, "Invalid program ID")
		return
	}
	var body createWorkoutPlanRequest
	if err := c.ShouldBindJSON(&body); err != nil {
		apierr.BadRequest(c, "Invalid request body")
		return
	}
	plan, err := CreateWorkoutPlan(c.Request.Context(), uint(programID), body.Name, body.DayOfWeek)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"plan": plan})
}

func renameWorkoutProgram(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		apierr.BadRequest(c, "Invalid program ID")
		return
	}
	var body workoutProgramRequest
	if err := c.ShouldBindJSON(&body); err != nil || strings.TrimSpace(body.Name) == "" {
		apierr.BadRequest(c, "name is required")
		return
	}
	program, err := RenameWorkoutProgram(c.Request.Context(), uint(id), body.Name)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"program": program})
}

func activateWorkoutProgram(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		apierr.BadRequest(c, "Invalid program ID")
		return
	}
	program, err := ActivateWorkoutProgram(c.Request.Context(), uint(id))
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"program": program})
}

func getAllWorkoutPlans(c *gin.Context) {
	workoutPlans, err := GetAllWorkoutPlans(c.Request.Context())
	if err != nil {
		respondError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"plans": workoutPlans})
}

type PlanExerciseRequest struct {
	ExerciseID uint `json:"exercise_id" binding:"required"`
}

func addExerciseToPlan(c *gin.Context) {
	planIDStr := c.Param("id")
	planID, err := strconv.ParseUint(planIDStr, 10, 32)
	if err != nil {
		apierr.BadRequest(c, "Invalid plan ID")
		return
	}

	var request PlanExerciseRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		apierr.BadRequest(c, "Invalid request body")
		return
	}

	plan, err := LoadPlanWithOrderedExercises(c.Request.Context(), uint(planID))
	if err != nil {
		respondError(c, err)
		return
	}
	for _, ex := range plan.Exercises {
		if ex.ID == request.ExerciseID {
			apierr.BadRequest(c, "Exercise already in plan")
			return
		}
	}

	if err := AddExerciseToPlan(c.Request.Context(), uint(planID), request.ExerciseID); err != nil {
		respondError(c, err)
		return
	}

	plan, err = LoadPlanWithOrderedExercises(c.Request.Context(), uint(planID))
	if err != nil {
		respondError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"plan": plan})
}

func removeExerciseFromPlan(c *gin.Context) {
	planIDStr := c.Param("id")
	planID, err := strconv.ParseUint(planIDStr, 10, 32)
	if err != nil {
		apierr.BadRequest(c, "Invalid plan ID")
		return
	}

	var request PlanExerciseRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		apierr.BadRequest(c, "Invalid request body")
		return
	}

	if err := RemoveExerciseFromPlan(c.Request.Context(), uint(planID), request.ExerciseID); err != nil {
		if errors.Is(err, workoutrepo.ErrNotInPlan) {
			apierr.NotFound(c, "Exercise not in plan")
			return
		}
		respondError(c, err)
		return
	}

	plan, err := LoadPlanWithOrderedExercises(c.Request.Context(), uint(planID))
	if err != nil {
		respondError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"plan": plan})
}

type reorderExercisesBody struct {
	ExerciseIDs []uint `json:"exercise_ids" binding:"required"`
}

func reorderPlanExercises(c *gin.Context) {
	planIDStr := c.Param("id")
	planID, err := strconv.ParseUint(planIDStr, 10, 32)
	if err != nil {
		apierr.BadRequest(c, "Invalid plan ID")
		return
	}
	var body reorderExercisesBody
	if err := c.ShouldBindJSON(&body); err != nil {
		apierr.BadRequest(c, "Invalid request body")
		return
	}
	if err := ReorderPlanExercises(c.Request.Context(), uint(planID), body.ExerciseIDs); err != nil {
		respondError(c, err)
		return
	}
	plan, err := LoadPlanWithOrderedExercises(c.Request.Context(), uint(planID))
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"plan": plan})
}

type AssignDayRequest struct {
	DayOfWeek *int `json:"day_of_week" binding:"required,gte=0,lte=6"`
}

func assignPlanToDay(c *gin.Context) {
	planIDStr := c.Param("id")
	planID, err := strconv.ParseUint(planIDStr, 10, 32)
	if err != nil {
		apierr.BadRequest(c, "Invalid plan ID")
		return
	}

	var request AssignDayRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		apierr.BadRequest(c, "day_of_week must be a number from 0 to 6")
		return
	}

	plan, err := AssignPlanToDay(c.Request.Context(), uint(planID), *request.DayOfWeek)
	if err != nil {
		respondError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"plan": plan})
}

func unassignPlanFromDay(c *gin.Context) {
	planIDStr := c.Param("id")
	planID, err := strconv.ParseUint(planIDStr, 10, 32)
	if err != nil {
		apierr.BadRequest(c, "Invalid plan ID")
		return
	}

	var plan *models.WorkoutPlan
	if rawDay := c.Query("day_of_week"); rawDay != "" {
		day, parseErr := strconv.Atoi(rawDay)
		if parseErr != nil {
			apierr.BadRequest(c, "Invalid day_of_week")
			return
		}
		plan, err = UnassignPlanFromSpecificDay(c.Request.Context(), uint(planID), day)
	} else {
		plan, err = UnassignPlanFromDay(c.Request.Context(), uint(planID))
	}
	if err != nil {
		respondError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"plan": plan})
}

func parsePlanID(c *gin.Context) (uint, bool) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		apierr.BadRequest(c, "Invalid plan ID")
		return 0, false
	}
	return uint(id), true
}

func renameWorkoutPlan(c *gin.Context) {
	id, ok := parsePlanID(c)
	if !ok {
		return
	}
	var body workoutProgramRequest
	if err := c.ShouldBindJSON(&body); err != nil || strings.TrimSpace(body.Name) == "" {
		apierr.BadRequest(c, "name is required")
		return
	}
	plan, err := RenameWorkoutPlan(c.Request.Context(), id, body.Name)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"plan": plan})
}

func deleteWorkoutPlan(c *gin.Context) {
	id, ok := parsePlanID(c)
	if !ok {
		return
	}
	if err := DeleteWorkoutPlan(c.Request.Context(), id); err != nil {
		respondError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func restoreWorkoutPlan(c *gin.Context) {
	id, ok := parsePlanID(c)
	if !ok {
		return
	}
	plan, err := RestoreWorkoutPlan(c.Request.Context(), id)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"plan": plan})
}

func setPlanSchedule(c *gin.Context) {
	id, ok := parsePlanID(c)
	if !ok {
		return
	}
	var body ScheduleInput
	if err := c.ShouldBindJSON(&body); err != nil {
		apierr.BadRequest(c, "Invalid request body")
		return
	}
	plan, err := SetPlanSchedule(c.Request.Context(), id, body)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"plan": plan})
}

func getSchedule(c *gin.Context) {
	from, errFrom := clock.ParseDay(c.Query("from"))
	to, errTo := clock.ParseDay(c.Query("to"))
	if errFrom != nil || errTo != nil {
		apierr.BadRequest(c, "from and to must be dates (YYYY-MM-DD)")
		return
	}
	days, err := ScheduleBetween(c.Request.Context(), from, to)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"days": days})
}

func getPlanSessions(c *gin.Context) {
	id, ok := parsePlanID(c)
	if !ok {
		return
	}
	date, err := clock.ParseDay(c.Query("date"))
	if err != nil {
		apierr.BadRequest(c, "date must be YYYY-MM-DD")
		return
	}
	info, err := PlanSessionsAsOf(c.Request.Context(), id, date)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, info)
}
