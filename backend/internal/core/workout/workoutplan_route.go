package workout

import (
	"net/http"
	"strconv"
	"strings"

	"be-simpletracker/internal/api/apierr"
	"be-simpletracker/internal/api/bind"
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
	programs, err := workoutrepo.FindAllWorkoutPrograms(c.Request.Context())
	if err != nil {
		apierr.Respond(c, err)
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
		apierr.Respond(c, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"program": program})
}

func createWorkoutPlan(c *gin.Context) {
	programID, ok := bind.ID(c, "id")
	if !ok {
		return
	}
	var body createWorkoutPlanRequest
	if !bind.JSON(c, &body) {
		return
	}
	var plan *models.WorkoutPlan
	err := followSchedule(c.Request.Context(), 0, func() (err error) {
		plan, err = CreateWorkoutPlan(c.Request.Context(), programID, body.Name, body.DayOfWeek)
		return err
	})
	if err != nil {
		apierr.Respond(c, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"plan": plan})
}

func renameWorkoutProgram(c *gin.Context) {
	id, ok := bind.ID(c, "id")
	if !ok {
		return
	}
	var body workoutProgramRequest
	if err := c.ShouldBindJSON(&body); err != nil || strings.TrimSpace(body.Name) == "" {
		apierr.BadRequest(c, "name is required")
		return
	}
	program, err := RenameWorkoutProgram(c.Request.Context(), id, body.Name)
	if err != nil {
		apierr.Respond(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"program": program})
}

func deleteWorkoutProgram(c *gin.Context) {
	id, ok := bind.ID(c, "id")
	if !ok {
		return
	}
	if err := workoutrepo.SoftDeleteWorkoutProgram(c.Request.Context(), id); err != nil {
		apierr.Respond(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func activateWorkoutProgram(c *gin.Context) {
	id, ok := bind.ID(c, "id")
	if !ok {
		return
	}
	var program *models.WorkoutProgram
	// Today moves in ActivateWorkoutProgram (simple-track-57).
	err := followSchedule(c.Request.Context(), 1, func() (err error) {
		program, err = ActivateWorkoutProgram(c.Request.Context(), id)
		return err
	})
	if err != nil {
		apierr.Respond(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"program": program})
}

func getAllWorkoutPlans(c *gin.Context) {
	workoutPlans, err := workoutrepo.FindAllWorkoutPlans(c.Request.Context())
	if err != nil {
		apierr.Respond(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"plans": workoutPlans})
}

type PlanExerciseRequest struct {
	ExerciseID uint `json:"exercise_id" binding:"required"`
}

func addExerciseToPlan(c *gin.Context) {
	planID, ok := bind.ID(c, "id")
	if !ok {
		return
	}

	var request PlanExerciseRequest
	if !bind.JSON(c, &request) {
		return
	}

	plan, err := workoutrepo.LoadPlanWithOrderedExercises(c.Request.Context(), planID)
	if err != nil {
		apierr.Respond(c, err)
		return
	}
	for _, ex := range plan.Exercises {
		if ex.ID == request.ExerciseID {
			apierr.BadRequest(c, "Exercise already in plan")
			return
		}
	}

	if err := workoutrepo.AddExerciseToPlan(c.Request.Context(), planID, request.ExerciseID); err != nil {
		apierr.Respond(c, err)
		return
	}

	plan, err = workoutrepo.LoadPlanWithOrderedExercises(c.Request.Context(), planID)
	if err != nil {
		apierr.Respond(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"plan": plan})
}

func removeExerciseFromPlan(c *gin.Context) {
	planID, ok := bind.ID(c, "id")
	if !ok {
		return
	}

	var request PlanExerciseRequest
	if !bind.JSON(c, &request) {
		return
	}

	if err := RemoveExerciseFromPlan(c.Request.Context(), planID, request.ExerciseID); err != nil {
		apierr.Respond(c, err)
		return
	}

	plan, err := workoutrepo.LoadPlanWithOrderedExercises(c.Request.Context(), planID)
	if err != nil {
		apierr.Respond(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"plan": plan})
}

type reorderExercisesBody struct {
	ExerciseIDs []uint `json:"exercise_ids" binding:"required"`
}

func reorderPlanExercises(c *gin.Context) {
	planID, ok := bind.ID(c, "id")
	if !ok {
		return
	}
	var body reorderExercisesBody
	if !bind.JSON(c, &body) {
		return
	}
	if err := workoutrepo.ReorderPlanExercises(c.Request.Context(), planID, body.ExerciseIDs); err != nil {
		apierr.Respond(c, err)
		return
	}
	plan, err := workoutrepo.LoadPlanWithOrderedExercises(c.Request.Context(), planID)
	if err != nil {
		apierr.Respond(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"plan": plan})
}

type AssignDayRequest struct {
	DayOfWeek *int `json:"day_of_week" binding:"required,gte=0,lte=6"`
	// FromDayOfWeek takes the routine off that day in the same transaction: a move is never half done.
	FromDayOfWeek *int `json:"from_day_of_week" binding:"omitempty,gte=0,lte=6"`
}

func assignPlanToDay(c *gin.Context) {
	planID, ok := bind.ID(c, "id")
	if !ok {
		return
	}

	var request AssignDayRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		apierr.BadRequest(c, "day_of_week and from_day_of_week must be numbers from 0 to 6")
		return
	}
	from := request.FromDayOfWeek
	if from != nil && *from == *request.DayOfWeek {
		apierr.BadRequest(c, "from_day_of_week must be another day")
		return
	}

	var plan *models.WorkoutPlan
	err := followSchedule(c.Request.Context(), 0, func() (err error) {
		plan, err = AssignPlanToDay(c.Request.Context(), planID, *request.DayOfWeek)
		if err != nil || from == nil {
			return err
		}
		plan, err = UnassignPlanFromSpecificDay(c.Request.Context(), planID, *from)
		return err
	})
	if err != nil {
		apierr.Respond(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"plan": plan})
}

func unassignPlanFromDay(c *gin.Context) {
	planID, ok := bind.ID(c, "id")
	if !ok {
		return
	}

	var day *int
	if rawDay := c.Query("day_of_week"); rawDay != "" {
		n, err := strconv.Atoi(rawDay)
		if err != nil {
			apierr.BadRequest(c, "Invalid day_of_week")
			return
		}
		day = &n
	}
	var plan *models.WorkoutPlan
	err := followSchedule(c.Request.Context(), 0, func() (err error) {
		if day == nil {
			plan, err = UnassignPlanFromDay(c.Request.Context(), planID)
		} else {
			plan, err = UnassignPlanFromSpecificDay(c.Request.Context(), planID, *day)
		}
		return err
	})
	if err != nil {
		apierr.Respond(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"plan": plan})
}

func renameWorkoutPlan(c *gin.Context) {
	id, ok := bind.ID(c, "id")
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
		apierr.Respond(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"plan": plan})
}

func deleteWorkoutPlan(c *gin.Context) {
	id, ok := bind.ID(c, "id")
	if !ok {
		return
	}
	err := followSchedule(c.Request.Context(), 0, func() error {
		return workoutrepo.SoftDeleteWorkoutPlan(c.Request.Context(), id)
	})
	if err != nil {
		apierr.Respond(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func restoreWorkoutPlan(c *gin.Context) {
	id, ok := bind.ID(c, "id")
	if !ok {
		return
	}
	var plan *models.WorkoutPlan
	err := followSchedule(c.Request.Context(), 0, func() (err error) {
		plan, err = RestoreWorkoutPlan(c.Request.Context(), id)
		return err
	})
	if err != nil {
		apierr.Respond(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"plan": plan})
}

func setPlanSchedule(c *gin.Context) {
	id, ok := bind.ID(c, "id")
	if !ok {
		return
	}
	var body ScheduleInput
	if err := c.ShouldBindJSON(&body); err != nil {
		apierr.BadRequest(c, "Invalid request body")
		return
	}
	var plan *models.WorkoutPlan
	err := followSchedule(c.Request.Context(), 0, func() (err error) {
		plan, err = SetPlanSchedule(c.Request.Context(), id, body)
		return err
	})
	if err != nil {
		apierr.Respond(c, err)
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
		apierr.Respond(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"days": days})
}

func getPlanSessions(c *gin.Context) {
	id, ok := bind.ID(c, "id")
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
		apierr.Respond(c, err)
		return
	}
	c.JSON(http.StatusOK, info)
}
