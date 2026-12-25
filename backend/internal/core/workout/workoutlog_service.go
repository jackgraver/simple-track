package workout

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"be-simpletracker/internal/api/apierr"
	"be-simpletracker/internal/api/optional"
	"be-simpletracker/internal/clock"
	"be-simpletracker/internal/core/auth"
	"be-simpletracker/internal/core/workout/models"
	workoutrepo "be-simpletracker/internal/core/workout/repository"
	"be-simpletracker/internal/database"
	"be-simpletracker/internal/search"
	"be-simpletracker/internal/sharing"

	"gorm.io/gorm"
)

func GetOrCreateToday(ctx context.Context, offset int) (models.WorkoutLog, error) {
	return GetOrCreateDay(ctx, clock.ZerodTime(offset))
}

// GetOrCreateDay loads the workout log for day (local midnight), creating it with the routines
// due that day if missing. Concurrent callers for the same day get one row.
func GetOrCreateDay(ctx context.Context, day time.Time) (models.WorkoutLog, error) {
	workoutDay, err := workoutrepo.LoadByDate(ctx, day)
	if err == nil {
		return workoutDay, nil
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return models.WorkoutLog{}, err
	}
	plans, err := PlansForDate(ctx, clock.DayOf(day))
	if err != nil {
		return models.WorkoutLog{}, err
	}
	planIDs := make([]uint, 0, len(plans))
	for _, p := range plans {
		planIDs = append(planIDs, p.ID)
	}
	newLog := models.WorkoutLog{Date: day}
	if len(planIDs) > 0 {
		newLog.WorkoutPlanID = &planIDs[0]
	}
	if err := workoutrepo.CreateMinimalIfMissing(ctx, &newLog, planIDs); err != nil {
		return models.WorkoutLog{}, err
	}
	return workoutrepo.LoadByDate(ctx, day)
}

func SwitchPlan(ctx context.Context, offset int, planID *uint) (PreviousWorkoutResponse, error) {
	if planID == nil {
		return SetDayPlans(ctx, offset, nil)
	}
	return SetDayPlans(ctx, offset, []uint{*planID})
}

func SetDayPlans(ctx context.Context, offset int, planIDs []uint) (PreviousWorkoutResponse, error) {
	day, err := GetOrCreateToday(ctx, offset)
	if err != nil {
		return PreviousWorkoutResponse{}, err
	}
	seen := map[uint]bool{}
	ids := make([]uint, 0, len(planIDs))
	for _, id := range planIDs {
		if seen[id] {
			continue
		}
		seen[id] = true
		exists, err := workoutrepo.WorkoutPlanExists(ctx, id)
		if err != nil {
			return PreviousWorkoutResponse{}, err
		}
		if !exists {
			return PreviousWorkoutResponse{}, fmt.Errorf("workout plan not found: %w", gorm.ErrRecordNotFound)
		}
		ids = append(ids, id)
	}
	if err := workoutrepo.SetLogPlans(ctx, day.ID, ids); err != nil {
		return PreviousWorkoutResponse{}, err
	}
	return GetPreviousWorkoutView(ctx, offset)
}

type ExerciseGroup struct {
	Planned  *models.Exercise       `json:"planned,omitempty"`
	Logged   *models.LoggedExercise `json:"logged,omitempty"`
	Previous *models.LoggedExercise `json:"previous,omitempty"`
	Max      *models.LoggedExercise `json:"max,omitempty"`
}

type MonthRange struct {
	Start time.Time `json:"start"`
	End   time.Time `json:"end"`
}

type MonthWorkoutLogsResponse struct {
	Days   []models.WorkoutLog `json:"days"`
	Today  time.Time           `json:"today"`
	Range  MonthRange          `json:"range"`
	Month  time.Month          `json:"month"`
	Offset int                 `json:"offset"`
}

type PreviousWorkoutResponse struct {
	Day              models.WorkoutLog `json:"day"`
	PlannedExercises []ExerciseGroup   `json:"planned_exercises"`
	Blocks           []LogBlockView    `json:"blocks"`
	NotDue           []NotDueItem      `json:"not_due"`
}

func filterCheckedToItems(items []string, checked []string) []string {
	valid := make(map[string]struct{}, len(items))
	for _, it := range items {
		valid[it] = struct{}{}
	}
	out := make([]string, 0, len(checked))
	for _, c := range checked {
		if _, ok := valid[c]; ok {
			out = append(out, c)
		}
	}
	return out
}

func GetMonthWorkoutLogs(ctx context.Context, monthOffset int) (MonthWorkoutLogsResponse, error) {
	today := clock.Now()
	startOfMonth := clock.MonthStart(monthOffset)
	endOfMonth := startOfMonth.AddDate(0, 1, -1)
	start := startOfMonth.AddDate(0, 0, -int(startOfMonth.Weekday()))
	end := endOfMonth.AddDate(0, 0, 7-int(endOfMonth.Weekday()))
	data, err := workoutrepo.GetByDateRange(ctx, start, end)
	if err != nil {
		return MonthWorkoutLogsResponse{}, err
	}
	return MonthWorkoutLogsResponse{
		Days:   data,
		Today:  today,
		Range:  MonthRange{Start: start, End: end},
		Month:  startOfMonth.Month(),
		Offset: monthOffset,
	}, nil
}

const (
	maxActivityRollingDays = 730
	maxActivityWeeks       = 104
)

var ErrInvalidActivityMode = apierr.Invalid("mode must be year or rolling")

type WorkoutActivityResponse struct {
	ActiveDates []string            `json:"active_dates"`
	DayPlans    map[string][]string `json:"day_plans"`
	Range       MonthRange          `json:"range"`
	Mode        string              `json:"mode"`
}

func GetWorkoutActivity(ctx context.Context, mode string, weeks int) (WorkoutActivityResponse, error) {
	if mode != "year" && mode != "rolling" {
		return WorkoutActivityResponse{}, ErrInvalidActivityMode
	}
	now := clock.Now()
	loc := now.Location()
	end := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, loc)
	var start time.Time

	switch mode {
	case "year":
		y := now.Year()
		start = time.Date(y, 1, 1, 0, 0, 0, 0, loc)
		end = time.Date(y, 12, 31, 0, 0, 0, 0, loc)
	case "rolling":
		w := weeks
		if w < 1 {
			w = 52
		}
		if w > maxActivityWeeks {
			w = maxActivityWeeks
		}
		start = end.AddDate(0, 0, -(w*7 - 1))
	}

	dates, err := workoutrepo.DatesWithLoggedSets(ctx, start, end)
	if err != nil {
		return WorkoutActivityResponse{}, err
	}
	active := make([]string, 0, len(dates))
	for _, d := range dates {
		d = d.In(loc)
		active = append(active, time.Date(d.Year(), d.Month(), d.Day(), 0, 0, 0, 0, loc).Format("2006-01-02"))
	}
	byDate, err := workoutrepo.LogPlanNames(ctx, start, end)
	if err != nil {
		return WorkoutActivityResponse{}, err
	}
	dayPlans := make(map[string][]string, len(byDate))
	for d, names := range byDate {
		d = d.In(loc)
		dayPlans[time.Date(d.Year(), d.Month(), d.Day(), 0, 0, 0, 0, loc).Format("2006-01-02")] = names
	}
	return WorkoutActivityResponse{
		ActiveDates: active,
		DayPlans:    dayPlans,
		Range:       MonthRange{Start: start, End: end},
		Mode:        mode,
	}, nil
}

func upsertBlockCardio(ctx context.Context, logID, blockID uint, minutes int, ctype, notes string) (*models.Cardio, error) {
	if ctype == "" {
		ctype = defaultCardioType
	}
	existing, err := workoutrepo.CardioByLogBlockID(ctx, blockID)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		existing, err = workoutrepo.BlocklessCardio(ctx, logID)
		existing.LogBlockID = &blockID
	}
	if errors.Is(err, gorm.ErrRecordNotFound) {
		row := models.Cardio{
			WorkoutLogID: logID,
			LogBlockID:   &blockID,
			Minutes:      minutes,
			Type:         ctype,
			Notes:        notes,
		}
		if err := workoutrepo.CreateCardio(ctx, &row); err != nil {
			return nil, err
		}
		return &row, nil
	}
	if err != nil {
		return nil, err
	}
	existing.Minutes = minutes
	existing.Type = ctype
	existing.Notes = notes
	if err := workoutrepo.SaveCardio(ctx, &existing); err != nil {
		return nil, err
	}
	return &existing, nil
}

func GetPreviousWorkoutView(ctx context.Context, offset int) (PreviousWorkoutResponse, error) {
	today, err := GetOrCreateToday(ctx, offset)
	if err != nil {
		return PreviousWorkoutResponse{}, err
	}
	// A viewer sees the log as it is; the next person who can log syncs it.
	if len(today.WorkoutPlans) > 0 && !today.Date.Before(clock.ZerodTime(0)) && auth.Can(ctx, sharing.Gym, sharing.Write) {
		planIDs := make([]uint, 0, len(today.WorkoutPlans))
		for _, p := range today.WorkoutPlans {
			planIDs = append(planIDs, p.ID)
		}
		changed, err := workoutrepo.SyncUntouchedLog(ctx, today.ID, planIDs)
		if err != nil {
			return PreviousWorkoutResponse{}, err
		}
		if changed {
			if today, err = workoutrepo.LoadByDate(ctx, today.Date); err != nil {
				return PreviousWorkoutResponse{}, err
			}
		}
	}
	pm := newPrevMax(ctx, today.Date)
	sessions, err := sessionsForDay(ctx, today.WorkoutPlans, today.Date)
	if err != nil {
		return PreviousWorkoutResponse{}, err
	}
	logged := today.Exercises
	loggedMap := make(map[string]models.LoggedExercise)
	for _, l := range logged {
		if l.Exercise != nil {
			loggedMap[l.Exercise.Name] = l
		}
	}
	var planned []models.Exercise
	plannedNames := map[string]bool{}
	for _, p := range today.WorkoutPlans {
		for _, e := range p.Exercises {
			if _, isLogged := loggedMap[e.Name]; !isLogged && sessions.exerciseNextIn(p.ID, e) > 0 {
				continue
			}
			if !plannedNames[e.Name] {
				plannedNames[e.Name] = true
				planned = append(planned, e)
			}
		}
	}
	results := make([]ExerciseGroup, 0)
	for _, p := range planned {
		group := ExerciseGroup{Planned: &p}
		if log, ok := loggedMap[p.Name]; ok {
			group.Logged = &log
			delete(loggedMap, p.Name)
		}
		group.Previous, group.Max = pm.get(p.Name)
		results = append(results, group)
	}
	for _, l := range loggedMap {
		if l.Exercise == nil {
			results = append(results, ExerciseGroup{Logged: &l})
			continue
		}
		group := ExerciseGroup{Logged: &l}
		group.Previous, group.Max = pm.get(l.Exercise.Name)
		results = append(results, group)
	}
	blocks, notDue := logBlockViews(&today, pm, sessions)
	return PreviousWorkoutResponse{
		Blocks:           blocks,
		Day:              today,
		PlannedExercises: results,
		NotDue:           notDue,
	}, nil
}

func LogExercise(ctx context.Context, exercise *models.LoggedExercise) error {
	return workoutrepo.CreateLoggedExercise(ctx, exercise)
}

func UpdateLoggedExercise(ctx context.Context, exercise models.LoggedExercise) error {
	return workoutrepo.UpdateLoggedExerciseWithSets(ctx, exercise)
}

func RemoveLoggedExerciseForDay(ctx context.Context, offset int, exerciseID uint) error {
	return workoutrepo.RemoveLoggedExerciseForDay(ctx, clock.ZerodTime(offset), exerciseID)
}

// ErrExerciseNotFound is returned when a set is logged for an exercise id that doesn't exist.
var ErrExerciseNotFound = apierr.New(http.StatusNotFound, "Exercise not found")

type LogSetInput struct {
	ClientID    string
	Day         time.Time // local midnight of the workout day
	LogBlockID  *uint
	ExerciseID  uint
	Reps        uint
	Weight      float32
	WeightSetup string
	PlateSetup  *models.PlateSetup
	Side        *string
	PairID      *string
}

type LogSetResult struct {
	Exercise      models.LoggedExercise
	Set           models.LoggedSet
	Created       bool
	FirstSetOfDay bool
}

func validatePlateSetup(setup *models.PlateSetup) error {
	if setup == nil {
		return nil
	}
	if err := setup.Validate(); err != nil {
		return apierr.Invalidf("%s", err.Error())
	}
	return nil
}

// LogSet creates one set idempotently (keyed by client_id), creating the day's workout log and
// the logged exercise when needed, and returns the full logged exercise.
func LogSet(ctx context.Context, in LogSetInput) (LogSetResult, error) {
	if err := validatePlateSetup(in.PlateSetup); err != nil {
		return LogSetResult{}, err
	}
	exists, err := workoutrepo.ExerciseRowExists(ctx, in.ExerciseID)
	if err != nil {
		return LogSetResult{}, err
	}
	if !exists {
		return LogSetResult{}, ErrExerciseNotFound
	}
	day, err := GetOrCreateDay(ctx, in.Day)
	if err != nil {
		return LogSetResult{}, err
	}
	res, err := workoutrepo.CreateSet(ctx, workoutrepo.CreateSetInput{
		ClientID:     in.ClientID,
		WorkoutLogID: day.ID,
		LogBlockID:   in.LogBlockID,
		ExerciseID:   in.ExerciseID,
		Reps:         in.Reps,
		Weight:       in.Weight,
		WeightSetup:  in.WeightSetup,
		PlateSetup:   in.PlateSetup,
		Side:         in.Side,
		PairID:       in.PairID,
	})
	if err != nil {
		return LogSetResult{}, err
	}
	exercise, err := workoutrepo.LoadLoggedExercise(ctx, res.LoggedExerciseID)
	if err != nil {
		return LogSetResult{}, err
	}
	return LogSetResult{Exercise: exercise, Set: res.Set, Created: res.Created, FirstSetOfDay: res.FirstSetOfDay}, nil
}

// UpdateSet patches one set and returns it with its full logged exercise.
func UpdateSet(ctx context.Context, ref workoutrepo.SetRef, patch workoutrepo.SetPatch) (models.LoggedSet, models.LoggedExercise, error) {
	if err := validatePlateSetup(patch.PlateSetup.Value); err != nil {
		return models.LoggedSet{}, models.LoggedExercise{}, err
	}
	set, err := workoutrepo.UpdateSet(ctx, ref, patch)
	if err != nil {
		return models.LoggedSet{}, models.LoggedExercise{}, err
	}
	exercise, err := workoutrepo.LoadLoggedExercise(ctx, set.LoggedExerciseID)
	if err != nil {
		return models.LoggedSet{}, models.LoggedExercise{}, err
	}
	return set, exercise, nil
}

// DeleteSet removes one set; a missing set is reported as Deleted=false, not an error.
func DeleteSet(ctx context.Context, ref workoutrepo.SetRef) (workoutrepo.DeleteSetResult, error) {
	return workoutrepo.DeleteSet(ctx, ref)
}

func DeleteLoggedSet(ctx context.Context, setID uint) error {
	return workoutrepo.DeleteLoggedSet(ctx, setID)
}

// DeleteExercise soft-deletes a shared exercise (admin only).
func DeleteExercise(ctx context.Context, id uint) error {
	return workoutrepo.DeleteExercise(ctx, id)
}

// ExerciseSettingsInput is a change to the caller's own settings for a shared exercise. A nil
// MachineSettings leaves them alone; an unset Optional leaves that weight alone, a null one resets
// it to the default.
type ExerciseSettingsInput struct {
	MachineSettings *[]models.MachineSetting
	BaseWeight      optional.Field[float32]
	WeightStep      optional.Field[float32]
}

// SaveExerciseSettings stores the caller's own settings for a shared exercise. Blank machine
// setting rows (no label and no value) are dropped; an empty list clears them.
func SaveExerciseSettings(ctx context.Context, exerciseID uint, in ExerciseSettingsInput) (*models.Exercise, error) {
	patch := workoutrepo.SettingsPatch{BaseWeight: in.BaseWeight, WeightStep: in.WeightStep}
	if in.MachineSettings != nil {
		clean, err := cleanMachineSettings(*in.MachineSettings)
		if err != nil {
			return nil, err
		}
		patch.MachineSettings = &clean
	}
	if err := models.ValidateExerciseWeights(in.BaseWeight.Value, in.WeightStep.Value); err != nil {
		return nil, apierr.Invalidf("%s", err.Error())
	}
	return workoutrepo.SaveExerciseSettings(ctx, exerciseID, patch)
}

func cleanMachineSettings(settings []models.MachineSetting) ([]models.MachineSetting, error) {
	clean := make([]models.MachineSetting, 0, len(settings))
	for _, m := range settings {
		m.Label, m.Value = strings.TrimSpace(m.Label), strings.TrimSpace(m.Value)
		if m.Label == "" && m.Value == "" {
			continue
		}
		if m.Label == "" {
			return nil, apierr.Invalidf("every machine setting needs a label")
		}
		if len(m.Label) > 60 || len(m.Value) > 60 {
			return nil, apierr.Invalidf("machine setting labels and values are at most 60 characters")
		}
		clean = append(clean, m)
	}
	if len(clean) > 20 {
		return nil, apierr.Invalidf("at most 20 machine settings per exercise")
	}
	return clean, nil
}

func GetAllExercises(ctx context.Context, excludeIDs []uint) ([]models.Exercise, error) {
	return workoutrepo.FindAllExercises(ctx, excludeIDs)
}

var (
	ErrForbidden     = workoutrepo.ErrForbidden
	ErrExerciseInUse = workoutrepo.ErrExerciseInUse
)

type ExerciseProgressionEntry = workoutrepo.ExerciseProgressionEntry

func GetExerciseProgression(ctx context.Context, exerciseID uint) ([]ExerciseProgressionEntry, error) {
	return workoutrepo.GetExerciseProgression(ctx, exerciseID)
}

func LoadPlanWithOrderedExercises(ctx context.Context, planID uint) (*models.WorkoutPlan, error) {
	return workoutrepo.LoadPlanWithOrderedExercises(ctx, planID)
}

func GetAllWorkoutPlans(ctx context.Context) ([]models.WorkoutPlan, error) {
	return workoutrepo.FindAllWorkoutPlans(ctx)
}

// GetAllWorkoutPrograms lists the caller's programs. A new account has none: the plans page shows
// its "No programs yet" state and the first program created becomes the active one.
func GetAllWorkoutPrograms(ctx context.Context) ([]models.WorkoutProgram, error) {
	return workoutrepo.FindAllWorkoutPrograms(ctx)
}

func CreateWorkoutProgram(ctx context.Context, name string) (*models.WorkoutProgram, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, apierr.Invalidf("program name is required")
	}
	program := &models.WorkoutProgram{Name: name}
	// Any other lookup error is ignored, as before; Optional keeps it from aborting the request.
	if err := database.Optional(ctx, func() error {
		_, err := workoutrepo.FindActiveWorkoutProgram(ctx)
		return err
	}); err != nil && errors.Is(err, gorm.ErrRecordNotFound) {
		program.IsActive = true
	}
	if err := workoutrepo.CreateWorkoutProgram(ctx, program); err != nil {
		return nil, err
	}
	return program, nil
}

func CreateWorkoutPlan(ctx context.Context, programID uint, name string, dayOfWeek *int) (*models.WorkoutPlan, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, apierr.Invalidf("plan name is required")
	}
	if _, err := workoutrepo.FindWorkoutProgramByID(ctx, programID); err != nil {
		return nil, fmt.Errorf("program not found: %w", err)
	}
	if dayOfWeek != nil && (*dayOfWeek < 0 || *dayOfWeek > 6) {
		return nil, apierr.Invalidf("day_of_week must be between 0 and 6")
	}
	plan := &models.WorkoutPlan{Name: name, WorkoutProgramID: &programID, ScheduleKind: models.ScheduleWeekly, ScheduleEvery: 1}
	if err := workoutrepo.CreateWorkoutPlan(ctx, plan); err != nil {
		return nil, err
	}
	if dayOfWeek != nil {
		if _, err := AssignPlanToDay(ctx, plan.ID, *dayOfWeek); err != nil {
			return nil, err
		}
	}
	return workoutrepo.LoadPlanWithOrderedExercises(ctx, plan.ID)
}

func RenameWorkoutProgram(ctx context.Context, id uint, name string) (*models.WorkoutProgram, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, apierr.Invalidf("program name is required")
	}
	if err := workoutrepo.UpdateWorkoutProgramName(ctx, id, name); err != nil {
		return nil, err
	}
	program, err := workoutrepo.FindWorkoutProgramByID(ctx, id)
	if err != nil {
		return nil, err
	}
	return &program, nil
}

func ActivateWorkoutProgram(ctx context.Context, id uint) (*models.WorkoutProgram, error) {
	if _, err := workoutrepo.FindWorkoutProgramByID(ctx, id); err != nil {
		return nil, fmt.Errorf("program not found: %w", err)
	}
	if _, err := GetOrCreateToday(ctx, 0); err != nil {
		return nil, err
	}
	if err := workoutrepo.ActivateWorkoutProgram(ctx, id); err != nil {
		return nil, err
	}
	program, err := workoutrepo.FindWorkoutProgramByID(ctx, id)
	if err != nil {
		return nil, err
	}
	return &program, nil
}

func AddExerciseToPlan(ctx context.Context, planID uint, exerciseID uint) error {
	return workoutrepo.AddExerciseToPlan(ctx, planID, exerciseID)
}

func RemoveExerciseFromPlan(ctx context.Context, planID uint, exerciseID uint) error {
	// The plan first, so someone else's plan answers like a missing one ("not found"), apart from
	// "that exercise isn't in your plan".
	if _, err := workoutrepo.FindWorkoutPlanByID(ctx, planID); err != nil {
		return err
	}
	return workoutrepo.RemoveExerciseFromPlan(ctx, planID, exerciseID)
}

func ReorderPlanExercises(ctx context.Context, planID uint, exerciseIDs []uint) error {
	return workoutrepo.ReorderPlanExercises(ctx, planID, exerciseIDs)
}

func CreateExercise(ctx context.Context, name string, repRollover uint, cues string, loadTypes ...models.ExerciseLoadType) (*models.Exercise, error) {
	return CreateExerciseWithUnilateral(ctx, name, repRollover, cues, false, loadTypes...)
}

// CreateExerciseWithUnilateral is CreateExercise that also sets one-side-at-a-time logging.
func CreateExerciseWithUnilateral(ctx context.Context, name string, repRollover uint, cues string, unilateral bool, loadTypes ...models.ExerciseLoadType) (*models.Exercise, error) {
	loadType := models.ExerciseLoadType("")
	if len(loadTypes) > 0 {
		loadType = loadTypes[0]
	}
	exercise := models.Exercise{
		Name:        name,
		RepRollover: repRollover,
		Cues:        cues,
		LoadType:    models.NormalizeExerciseLoadType(loadType),
		Unilateral:  unilateral,
	}
	if err := workoutrepo.CreateExercise(ctx, &exercise); err != nil {
		return nil, err
	}
	return &exercise, nil
}

func UpdateExercise(ctx context.Context, id uint, name string, repRollover uint, cues string, loadTypes ...models.ExerciseLoadType) (*models.Exercise, error) {
	return workoutrepo.UpdateExercise(ctx, id, name, repRollover, cues, loadTypes...)
}

// UpdateExerciseWithUnilateral is UpdateExercise that can also turn one-side-at-a-time logging on
// or off (nil keeps it) in the same write. Logged sets keep their sides.
func UpdateExerciseWithUnilateral(ctx context.Context, id uint, name string, repRollover uint, cues string, unilateral *bool, loadTypes ...models.ExerciseLoadType) (*models.Exercise, error) {
	return workoutrepo.UpdateExerciseWithUnilateral(ctx, id, name, repRollover, cues, unilateral, loadTypes...)
}

func AssignPlanToDay(ctx context.Context, planID uint, dayOfWeek int) (*models.WorkoutPlan, error) {
	if dayOfWeek < 0 || dayOfWeek > 6 {
		return nil, apierr.Invalidf("day_of_week must be between 0 (Sunday) and 6 (Saturday)")
	}
	plan, err := workoutrepo.FindWorkoutPlanByID(ctx, planID)
	if err != nil {
		return nil, fmt.Errorf("plan not found: %w", err)
	}
	if plan.WorkoutProgramID == nil {
		program, err := workoutrepo.FindActiveWorkoutProgram(ctx)
		if err != nil {
			return nil, fmt.Errorf("active program not found: %w", err)
		}
		if err := workoutrepo.AssignWorkoutPlanToProgram(ctx, planID, program.ID); err != nil {
			return nil, err
		}
		plan.WorkoutProgramID = &program.ID
	}
	if err := workoutrepo.AssignWorkoutPlanToDay(ctx, planID, dayOfWeek); err != nil {
		return nil, fmt.Errorf("failed to assign plan to day: %w", err)
	}
	reloaded, err := workoutrepo.LoadPlanWithOrderedExercises(ctx, planID)
	if err != nil {
		return nil, fmt.Errorf("failed to reload plan: %w", err)
	}
	return reloaded, nil
}

func UnassignPlanFromDay(ctx context.Context, planID uint) (*models.WorkoutPlan, error) {
	return clearPlanDay(ctx, planID, nil)
}

func UnassignPlanFromSpecificDay(ctx context.Context, planID uint, dayOfWeek int) (*models.WorkoutPlan, error) {
	if dayOfWeek < 0 || dayOfWeek > 6 {
		return nil, apierr.Invalidf("day_of_week must be between 0 (Sunday) and 6 (Saturday)")
	}
	return clearPlanDay(ctx, planID, &dayOfWeek)
}

func clearPlanDay(ctx context.Context, planID uint, dayOfWeek *int) (*models.WorkoutPlan, error) {
	if _, err := workoutrepo.FindWorkoutPlanByID(ctx, planID); err != nil {
		return nil, fmt.Errorf("plan not found: %w", err)
	}
	var err error
	if dayOfWeek == nil {
		err = workoutrepo.ClearWorkoutPlanDay(ctx, planID)
	} else {
		err = workoutrepo.ClearWorkoutPlanDayOfWeek(ctx, planID, *dayOfWeek)
	}
	if err != nil {
		return nil, fmt.Errorf("failed to unassign plan from day: %w", err)
	}
	reloaded, err := workoutrepo.LoadPlanWithOrderedExercises(ctx, planID)
	if err != nil {
		return nil, fmt.Errorf("failed to reload plan: %w", err)
	}
	return reloaded, nil
}

// PlansForDate lists the active program's routines due on day, in the order the day runs them.
func PlansForDate(ctx context.Context, day clock.Day) ([]models.WorkoutPlan, error) {
	program, err := workoutrepo.FindActiveWorkoutProgram(ctx)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	plans, err := workoutrepo.FindWorkoutPlansByProgram(ctx, program.ID)
	if err != nil {
		return nil, err
	}
	return duePlansInOrder(plans, day), nil
}

func UpdateExerciseCues(ctx context.Context, exerciseID uint, cues string) (*models.Exercise, error) {
	return workoutrepo.UpdateExerciseCues(ctx, exerciseID, cues)
}

type ExerciseListResult = workoutrepo.ExerciseListResult

func ListExercises(ctx context.Context, q search.Query) (ExerciseListResult, error) {
	return workoutrepo.ListExercises(ctx, q)
}

func LoadLoggedExercise(ctx context.Context, id uint) (models.LoggedExercise, error) {
	return workoutrepo.LoadLoggedExercise(ctx, id)
}

func RenameWorkoutPlan(ctx context.Context, id uint, name string) (*models.WorkoutPlan, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, apierr.Invalidf("routine name is required")
	}
	if err := workoutrepo.UpdateWorkoutPlanName(ctx, id, name); err != nil {
		return nil, err
	}
	return workoutrepo.LoadPlanWithOrderedExercises(ctx, id)
}

func DeleteWorkoutPlan(ctx context.Context, id uint) error {
	return workoutrepo.SoftDeleteWorkoutPlan(ctx, id)
}

func RestoreWorkoutPlan(ctx context.Context, id uint) (*models.WorkoutPlan, error) {
	if err := workoutrepo.RestoreWorkoutPlan(ctx, id); err != nil {
		return nil, err
	}
	if err := workoutrepo.RefreshLegacyDay(ctx, id); err != nil {
		return nil, err
	}
	return workoutrepo.LoadPlanWithOrderedExercises(ctx, id)
}

// previousAndMax loads an exercise's previous and best logs before day. Both are best effort
// (missing or failed lookups leave them nil); Optional keeps a failed one from aborting the
// request transaction.
func previousAndMax(ctx context.Context, day time.Time, exercise string) (previous, max *models.LoggedExercise) {
	_ = database.Optional(ctx, func() error {
		prev, err := workoutrepo.GetPreviousExerciseLog(ctx, day, exercise, 0)
		if err == nil {
			previous = &prev
		}
		return err
	})
	_ = database.Optional(ctx, func() error {
		m, err := workoutrepo.GetMaxExerciseLog(ctx, day, exercise)
		if err == nil {
			max = &m
		}
		return err
	})
	return previous, max
}
