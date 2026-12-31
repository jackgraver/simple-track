package workout

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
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
	"be-simpletracker/internal/logx"
	"be-simpletracker/internal/sharing"
	"be-simpletracker/internal/userday"

	"gorm.io/gorm"
)

// GetOrCreateDay loads the workout log for day, creating it with the routines
// due that day if missing. Concurrent callers for the same day get one row.
func GetOrCreateDay(ctx context.Context, day clock.Day) (models.WorkoutLog, error) {
	workoutDay, err := workoutrepo.LoadByDate(ctx, day)
	if err == nil {
		return workoutDay, nil
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return models.WorkoutLog{}, err
	}
	if err := createDay(ctx, day); err != nil {
		return models.WorkoutLog{}, err
	}
	return workoutrepo.LoadByDate(ctx, day)
}

// getOrCreateDayID is GetOrCreateDay for callers that only need the log's id: it skips loading
// everything in the day.
func getOrCreateDayID(ctx context.Context, day clock.Day) (uint, error) {
	id, err := workoutrepo.FindLogID(ctx, day)
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return id, err
	}
	if err := createDay(ctx, day); err != nil {
		return 0, err
	}
	return workoutrepo.FindLogID(ctx, day)
}

// createDay adds day's log with the routines due that day, unless another request just did.
func createDay(ctx context.Context, day clock.Day) error {
	plans, err := PlansForDate(ctx, day)
	if err != nil {
		return err
	}
	planIDs := planIDsOf(plans)
	newLog := models.WorkoutLog{Date: day}
	if len(planIDs) > 0 {
		newLog.WorkoutPlanID = &planIDs[0]
	}
	return workoutrepo.CreateMinimalIfMissing(ctx, &newLog, planIDs)
}

func SwitchPlan(ctx context.Context, day clock.Day, planID *uint) (PreviousWorkoutResponse, error) {
	if planID == nil {
		return SetDayPlans(ctx, day, nil)
	}
	return SetDayPlans(ctx, day, []uint{*planID})
}

func SetDayPlans(ctx context.Context, day clock.Day, planIDs []uint) (PreviousWorkoutResponse, error) {
	log, err := GetOrCreateDay(ctx, day)
	if err != nil {
		return PreviousWorkoutResponse{}, err
	}
	return setLogPlans(ctx, log, planIDs, newPrevMax(ctx, day))
}

func setLogPlans(ctx context.Context, log models.WorkoutLog, planIDs []uint, pm *prevMax) (PreviousWorkoutResponse, error) {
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
	if err := workoutrepo.SetLogPlans(ctx, log.ID, ids); err != nil {
		return PreviousWorkoutResponse{}, err
	}
	return viewDay(ctx, log.Date, pm)
}

var errDryRun = errors.New("dry run: roll back")

// usualTimeDays is how far back the "usual for this plan" time looks.
const usualTimeDays = 90

// DayPreview is the day under one option, with how long those plans usually take (none for a rest day).
type DayPreview struct {
	Day    PreviousWorkoutResponse `json:"day"`
	Timing *WorkoutTimingStats     `json:"timing"`
}

// PreviewDayOptions previews each set of plans the user might switch the day to, in order. One that
// can't be previewed (a plan deleted meanwhile) is nil and leaves the others alone.
func PreviewDayOptions(ctx context.Context, day clock.Day, options [][]uint) ([]*DayPreview, error) {
	out := make([]*DayPreview, len(options))
	err := dryRun(ctx, func() error {
		log, err := GetOrCreateDay(ctx, day)
		if err != nil {
			return err
		}
		pm := newPrevMax(ctx, day)
		for i, planIDs := range options {
			preview, err := previewPlans(ctx, log, planIDs, pm)
			if ctx.Err() != nil {
				return ctx.Err()
			}
			if err != nil {
				if !errors.Is(err, gorm.ErrRecordNotFound) {
					logx.From(ctx).Error("switch preview failed", slog.String("event", "workout.preview_failed"), slog.Any("err", err))
				}
				continue
			}
			out[i] = &preview
		}
		return nil
	})
	return out, err
}

// previewPlans returns what SetDayPlans would, without keeping it: the change is made and undone, so
// the two can't disagree. Ids of blocks it would add are provisional.
func previewPlans(ctx context.Context, log models.WorkoutLog, planIDs []uint, pm *prevMax) (DayPreview, error) {
	var out DayPreview
	err := dryRun(ctx, func() (err error) {
		if out.Day, err = setLogPlans(ctx, log, planIDs, pm); err != nil || len(planIDs) == 0 {
			return err
		}
		stats, err := GetWorkoutTimingStats(ctx, TimingQuery{Days: usualTimeDays, PlanIDs: planIDs, Before: &log.Date})
		out.Timing = &stats
		return err
	})
	return out, err
}

// dryRun runs fn in a savepoint and always rolls it back.
func dryRun(ctx context.Context, fn func() error) error {
	err := database.From(ctx).Transaction(func(*gorm.DB) error {
		if err := fn(); err != nil {
			return err
		}
		return errDryRun
	})
	if errors.Is(err, errDryRun) {
		return nil
	}
	return err
}

func exerciseNames(log models.WorkoutLog) []string {
	var names []string
	for _, l := range log.Exercises {
		if l.Exercise != nil {
			names = append(names, l.Exercise.Name)
		}
	}
	for _, p := range log.WorkoutPlans {
		for _, e := range p.Exercises {
			names = append(names, e.Name)
		}
		for _, b := range p.Blocks {
			for _, e := range b.Exercises {
				names = append(names, e.Name)
			}
		}
	}
	return names
}

type ExerciseGroup struct {
	Planned  *models.Exercise       `json:"planned,omitempty"`
	Logged   *models.LoggedExercise `json:"logged,omitempty"`
	Previous *models.LoggedExercise `json:"previous,omitempty"`
	Max      *models.LoggedExercise `json:"max,omitempty"`
}

type DayRange struct {
	Start clock.Day `json:"start"`
	End   clock.Day `json:"end"`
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

const (
	maxActivityRollingDays = 730
	maxActivityWeeks       = 104
)

var ErrInvalidActivityMode = apierr.Invalid("mode must be year or rolling")

type WorkoutActivityResponse struct {
	ActiveDates []string            `json:"active_dates"`
	DayPlans    map[string][]string `json:"day_plans"`
	Range       DayRange            `json:"range"`
	Mode        string              `json:"mode"`
}

func GetWorkoutActivity(ctx context.Context, mode string, weeks int) (WorkoutActivityResponse, error) {
	if mode != "year" && mode != "rolling" {
		return WorkoutActivityResponse{}, ErrInvalidActivityMode
	}
	end, err := userday.Today(ctx)
	if err != nil {
		return WorkoutActivityResponse{}, err
	}
	var start clock.Day

	switch mode {
	case "year":
		y := end.Time().Year()
		start = clock.DayOf(time.Date(y, 1, 1, 0, 0, 0, 0, time.UTC))
		end = clock.DayOf(time.Date(y, 12, 31, 0, 0, 0, 0, time.UTC))
	case "rolling":
		w := weeks
		if w < 1 {
			w = 52
		}
		if w > maxActivityWeeks {
			w = maxActivityWeeks
		}
		start = end.AddDays(-(w*7 - 1))
	}

	dates, err := workoutrepo.DatesWithLoggedSets(ctx, start, end)
	if err != nil {
		return WorkoutActivityResponse{}, err
	}
	active := make([]string, 0, len(dates))
	for _, d := range dates {
		active = append(active, d.String())
	}
	byDate, err := workoutrepo.LogPlanNames(ctx, start, end)
	if err != nil {
		return WorkoutActivityResponse{}, err
	}
	dayPlans := make(map[string][]string, len(byDate))
	for d, names := range byDate {
		dayPlans[d.String()] = names
	}
	return WorkoutActivityResponse{
		ActiveDates: active,
		DayPlans:    dayPlans,
		Range:       DayRange{Start: start, End: end},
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

func GetPreviousWorkoutView(ctx context.Context, day clock.Day) (PreviousWorkoutResponse, error) {
	return viewDay(ctx, day, newPrevMax(ctx, day))
}

func viewDay(ctx context.Context, day clock.Day, pm *prevMax) (PreviousWorkoutResponse, error) {
	log, err := GetOrCreateDay(ctx, day)
	if err != nil {
		return PreviousWorkoutResponse{}, err
	}
	today, err := userday.Today(ctx)
	if err != nil {
		return PreviousWorkoutResponse{}, err
	}
	// A viewer sees the log as it is; the next person who can log syncs it.
	if len(log.WorkoutPlans) > 0 && !day.Before(today) && auth.Can(ctx, sharing.Gym, sharing.Write) {
		planIDs := make([]uint, 0, len(log.WorkoutPlans))
		for _, p := range log.WorkoutPlans {
			planIDs = append(planIDs, p.ID)
		}
		changed, err := workoutrepo.SyncUntouchedLog(ctx, log.ID, planIDs)
		if err != nil {
			return PreviousWorkoutResponse{}, err
		}
		if changed {
			if log, err = workoutrepo.LoadByDate(ctx, day); err != nil {
				return PreviousWorkoutResponse{}, err
			}
		}
	}
	pm.load(exerciseNames(log)...)
	sessions, err := sessionsForDay(ctx, log.WorkoutPlans, day)
	if err != nil {
		return PreviousWorkoutResponse{}, err
	}
	logged := log.Exercises
	loggedMap := make(map[string]models.LoggedExercise)
	for _, l := range logged {
		if l.Exercise != nil {
			loggedMap[l.Exercise.Name] = l
		}
	}
	var planned []models.Exercise
	plannedNames := map[string]bool{}
	for _, p := range log.WorkoutPlans {
		for _, e := range p.Exercises {
			_, isLogged := loggedMap[e.Name]
			if _, off := sessions.exerciseNotDue(p.ID, e); off && !isLogged {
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
		if l, ok := loggedMap[p.Name]; ok {
			group.Logged = &l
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
	blocks, notDue := logBlockViews(&log, pm, sessions)
	return PreviousWorkoutResponse{
		Blocks:           blocks,
		Day:              log,
		PlannedExercises: results,
		NotDue:           notDue,
	}, nil
}

// ErrExerciseNotFound is returned when a set is logged for an exercise id that doesn't exist.
var ErrExerciseNotFound = apierr.New(http.StatusNotFound, "Exercise not found")

type LogSetInput struct {
	ClientID    string
	Day         clock.Day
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
	logID, err := getOrCreateDayID(ctx, in.Day)
	if err != nil {
		return LogSetResult{}, err
	}
	res, err := workoutrepo.CreateSet(ctx, workoutrepo.CreateSetInput{
		ClientID:     in.ClientID,
		WorkoutLogID: logID,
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
	if err := workoutrepo.ActivateWorkoutProgram(ctx, id); err != nil {
		return nil, err
	}
	program, err := workoutrepo.FindWorkoutProgramByID(ctx, id)
	if err != nil {
		return nil, err
	}
	return &program, nil
}

func planIDsOf(plans []models.WorkoutPlan) []uint {
	ids := make([]uint, 0, len(plans))
	for _, p := range plans {
		ids = append(ids, p.ID)
	}
	return ids
}

func RemoveExerciseFromPlan(ctx context.Context, planID uint, exerciseID uint) error {
	// The plan first, so someone else's plan answers like a missing one ("not found"), apart from
	// "that exercise isn't in your plan".
	if _, err := workoutrepo.FindWorkoutPlanByID(ctx, planID); err != nil {
		return err
	}
	return workoutrepo.RemoveExerciseFromPlan(ctx, planID, exerciseID)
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
	plans, err := activeProgramPlans(ctx)
	if err != nil {
		return nil, err
	}
	return duePlansInOrder(plans, day), nil
}

func activeProgramPlans(ctx context.Context) ([]models.WorkoutPlan, error) {
	program, err := workoutrepo.FindActiveWorkoutProgram(ctx)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return workoutrepo.FindWorkoutPlansByProgram(ctx, program.ID)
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

func RestoreWorkoutPlan(ctx context.Context, id uint) (*models.WorkoutPlan, error) {
	if err := workoutrepo.RestoreWorkoutPlan(ctx, id); err != nil {
		return nil, err
	}
	if err := workoutrepo.RefreshLegacyDay(ctx, id); err != nil {
		return nil, err
	}
	return workoutrepo.LoadPlanWithOrderedExercises(ctx, id)
}
