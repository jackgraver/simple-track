package workout

import (
	"errors"
	"net/http"

	"be-simpletracker/internal/api/apierr"
	"be-simpletracker/internal/api/bind"
	"be-simpletracker/internal/api/days"
	"be-simpletracker/internal/api/optional"
	"be-simpletracker/internal/api/query"
	"be-simpletracker/internal/core/workout/models"
	workoutrepo "be-simpletracker/internal/core/workout/repository"
	"be-simpletracker/internal/search"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// getAllExercises handles GET /workout/exercises/all: the exercise picker and the paged list.
// Search params (q, alias search; limit; offset; exclude) are internal/search's; page/page_size,
// when page_size > 0, set limit and offset. Rows come in rank order (recently used first for an
// empty q); total counts every match.
func getAllExercises(c *gin.Context) {
	page, err := query.Int(c, query.IntVar{
		Key:        "page",
		Default:    1,
		ErrInvalid: "page must be an integer",
	})
	if err != nil {
		apierr.Respond(c, err)
		return
	}
	pageSize, err := query.Int(c, query.IntVar{
		Key:        "page_size",
		Default:    0,
		ErrInvalid: "page_size must be an integer",
	})
	if err != nil {
		apierr.Respond(c, err)
		return
	}
	q, err := search.FromRequest(c)
	if err != nil {
		apierr.BadRequest(c, err.Error())
		return
	}
	if pageSize > 0 {
		page = max(page, 1)
		q.Limit, q.Offset = pageSize, (page-1)*pageSize
	}

	result, err := workoutrepo.ListExercises(c.Request.Context(), q)
	if err != nil {
		apierr.Respond(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"exercises": result.Exercises,
		"total":     result.Total,
		"has_next":  int64(q.Offset+len(result.Exercises)) < result.Total,
		"page":      page,
		"page_size": pageSize,
	})
}

// logExerciseRequest is the legacy full-replace body. It is a DTO, not models.LoggedExercise, so
// nothing but these fields is ever read from the client: no user_id, no nested exercise, no
// client_id.
type logExerciseRequest struct {
	Log  loggedExerciseBody `json:"exercise"`
	Type string             `json:"type"`
}

type loggedExerciseBody struct {
	ID           uint            `json:"ID"`
	WorkoutLogID uint            `json:"workout_log_id"`
	ExerciseID   uint            `json:"exercise_id"`
	Notes        string          `json:"notes"`
	Sets         []loggedSetBody `json:"sets"`
}

type loggedSetBody struct {
	ID          uint    `json:"ID"`
	Reps        uint    `json:"reps"`
	Weight      float32 `json:"weight"`
	WeightSetup string  `json:"weight_setup"`
	Side        *string `json:"side"`
	PairID      *string `json:"pair_id"`
}

func (b loggedExerciseBody) model() models.LoggedExercise {
	out := models.LoggedExercise{WorkoutLogID: b.WorkoutLogID, ExerciseID: b.ExerciseID, Notes: b.Notes}
	out.ID = b.ID
	for _, s := range b.Sets {
		set := models.LoggedSet{Reps: s.Reps, Weight: s.Weight, WeightSetup: s.WeightSetup, Side: s.Side, PairID: s.PairID}
		set.ID = s.ID
		out.Sets = append(out.Sets, set)
	}
	return out
}

func logExercise(c *gin.Context) {
	var request logExerciseRequest
	if !bind.JSON(c, &request) {
		return
	}
	// client_id belongs to the per-set endpoints (POST /workout/sets); the DTO has no field for it.
	log := request.Log.model()

	switch request.Type {
	case "previous":
		log.ID = 0
		for i := range log.Sets {
			log.Sets[i].LoggedExerciseID = 0
			log.Sets[i].ID = 0
		}
		err := workoutrepo.CreateLoggedExercise(c.Request.Context(), &log)
		if errors.Is(err, workoutrepo.ErrLoggedExerciseExists) {
			// A double tap or retry already created the row (log.ID now points at it).
			// Treat this request as the full replace it describes instead of adding a duplicate.
			err = workoutrepo.UpdateLoggedExerciseWithSets(c.Request.Context(), log)
		}
		if err != nil {
			apierr.Respond(c, err)
			return
		}
	case "logged":
		err := workoutrepo.UpdateLoggedExerciseWithSets(c.Request.Context(), log)
		if err != nil {
			apierr.Respond(c, err)
			return
		}
	default:
		apierr.BadRequest(c, `type must be "previous" or "logged"`)
		return
	}

	savedExercise, err := workoutrepo.LoadLoggedExercise(c.Request.Context(), log.ID)
	if err != nil {
		apierr.Respond(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"exercise": savedExercise})
}

type AddExerciseRequest struct {
	ExerciseID uint `json:"exercise_id"`
}

func addExerciseToWorkout(c *gin.Context) {
	var request AddExerciseRequest
	if !bind.JSON(c, &request) {
		return
	}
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
	for _, ex := range log.Exercises {
		if ex.ExerciseID == request.ExerciseID {
			apierr.Conflict(c, "Exercise already in workout")
			return
		}
	}
	newExercise := models.LoggedExercise{
		WorkoutLogID: log.ID,
		ExerciseID:   request.ExerciseID,
		Sets:         []models.LoggedSet{},
		Notes:        "",
	}
	err = workoutrepo.CreateLoggedExercise(c.Request.Context(), &newExercise)
	if errors.Is(err, workoutrepo.ErrLoggedExerciseExists) {
		apierr.Conflict(c, "Exercise already in workout")
		return
	}
	if err != nil {
		apierr.Respond(c, err)
		return
	}
	createdExercise, err := workoutrepo.LoadLoggedExercise(c.Request.Context(), newExercise.ID)
	if err != nil {
		apierr.Respond(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"exercise": createdExercise})
}

type RemoveExerciseRequest struct {
	ExerciseID uint `json:"exercise_id"`
}

func removeExerciseFromWorkout(c *gin.Context) {
	var request RemoveExerciseRequest
	if !bind.JSON(c, &request) {
		return
	}
	day, err := days.FromQuery(c)
	if err != nil {
		apierr.Respond(c, err)
		return
	}
	err = workoutrepo.RemoveLoggedExerciseForDay(c.Request.Context(), day, request.ExerciseID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			apierr.NotFound(c, "Exercise not found in workout")
			return
		}
		apierr.Respond(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true})
}

func deleteLoggedSet(c *gin.Context) {
	setID, ok := bind.ID(c, "id")
	if !ok {
		return
	}

	err := workoutrepo.DeleteLoggedSet(c.Request.Context(), setID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			apierr.NotFound(c, "not found")
			return
		}
		apierr.Respond(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"success": true})
}

func getExerciseProgression(c *gin.Context) {
	exerciseID, ok := bind.ID(c, "id")
	if !ok {
		return
	}

	progression, err := workoutrepo.GetExerciseProgression(c.Request.Context(), exerciseID)
	if err != nil {
		apierr.Respond(c, err)
		return
	}

	if progression == nil {
		progression = []workoutrepo.ExerciseProgressionEntry{}
	}

	c.JSON(http.StatusOK, gin.H{"progression": progression})
}

type CreateExerciseRequest struct {
	Name        string                  `json:"name"`
	RepRollover uint                    `json:"rep_rollover"`
	Cues        string                  `json:"cues"`
	LoadType    models.ExerciseLoadType `json:"load_type"`
	Unilateral  bool                    `json:"unilateral"`
}

func createExercise(c *gin.Context) {
	var request CreateExerciseRequest
	if !bind.JSON(c, &request) {
		return
	}

	if request.Name == "" {
		apierr.BadRequest(c, "Exercise name is required")
		return
	}

	if request.RepRollover == 0 {
		request.RepRollover = 10
	}

	exercise, err := CreateExerciseWithUnilateral(c.Request.Context(), request.Name, request.RepRollover, request.Cues, request.Unilateral, request.LoadType)
	if err != nil {
		apierr.Respond(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"exercise": exercise})
}

type updateExerciseRequest struct {
	Name        string                  `json:"name"`
	RepRollover uint                    `json:"rep_rollover"`
	Cues        string                  `json:"cues"`
	LoadType    models.ExerciseLoadType `json:"load_type"`
	// Unilateral, when present, turns one-side-at-a-time logging on or off.
	Unilateral *bool `json:"unilateral"`
}

func updateExercise(c *gin.Context) {
	id64, ok := bind.ID(c, "id")
	if !ok {
		return
	}
	var req updateExerciseRequest
	if !bind.JSON(c, &req) {
		return
	}
	if req.Name == "" {
		apierr.BadRequest(c, "Exercise name is required")
		return
	}
	if req.RepRollover == 0 {
		req.RepRollover = 10
	}
	exercise, err := workoutrepo.UpdateExerciseWithUnilateral(c.Request.Context(), id64, req.Name, req.RepRollover, req.Cues, req.Unilateral, req.LoadType)
	if err != nil {
		apierr.Respond(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"exercise": exercise})
}

type updateExerciseCuesRequest struct {
	Cues string `json:"cues"`
}

func updateExerciseCues(c *gin.Context) {
	id64, ok := bind.ID(c, "id")
	if !ok {
		return
	}
	var req updateExerciseCuesRequest
	if !bind.JSON(c, &req) {
		return
	}
	exercise, err := workoutrepo.UpdateExerciseCues(c.Request.Context(), id64, req.Cues)
	if err != nil {
		apierr.Respond(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"exercise": exercise})
}

type machineSettingBody struct {
	Label string `json:"label"`
	Value string `json:"value"`
}

type exerciseSettingsRequest struct {
	// MachineSettings: absent leaves them alone, null or an empty list clears them.
	MachineSettings optional.Field[[]machineSettingBody] `json:"machine_settings"`
	// BaseWeight / WeightStep: absent leaves them alone, null resets to the default.
	BaseWeight optional.Field[float32] `json:"base_weight"`
	WeightStep optional.Field[float32] `json:"weight_step"`
	// SetupNotes: absent leaves them alone, null or "" clears them.
	SetupNotes optional.Field[string] `json:"setup_notes"`
}

// SaveExerciseSettings handles PUT /workout/exercises/:id/settings: the caller's own settings for
// a shared exercise (machine settings, base weight, weight step, setup notes). Any signed-in user may save
// theirs for any catalog exercise.
func saveExerciseSettings(c *gin.Context) {
	id64, ok := bind.ID(c, "id")
	if !ok {
		return
	}
	var req exerciseSettingsRequest
	if !bind.JSON(c, &req) {
		return
	}
	in := ExerciseSettingsInput{BaseWeight: req.BaseWeight, WeightStep: req.WeightStep}
	if req.MachineSettings.Set {
		var body []machineSettingBody
		if req.MachineSettings.Value != nil {
			body = *req.MachineSettings.Value
		}
		settings := make([]models.MachineSetting, 0, len(body))
		for _, m := range body {
			settings = append(settings, models.MachineSetting{Label: m.Label, Value: m.Value})
		}
		in.MachineSettings = &settings
	}
	if req.SetupNotes.Set {
		var notes string
		if req.SetupNotes.Value != nil {
			notes = *req.SetupNotes.Value
		}
		in.SetupNotes = &notes
	}
	exercise, err := SaveExerciseSettings(c.Request.Context(), id64, in)
	if err != nil {
		apierr.Respond(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"exercise": exercise})
}

// deleteExercise handles DELETE /workout/exercises/:id. Admin only (403 for everyone else); API
// only, there is no UI for it yet.
func deleteExercise(c *gin.Context) {
	id64, ok := bind.ID(c, "id")
	if !ok {
		return
	}
	if err := workoutrepo.DeleteExercise(c.Request.Context(), id64); err != nil {
		apierr.Respond(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}
