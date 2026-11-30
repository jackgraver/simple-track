package services

import (
	"be-simpletracker/internal/clock"
	"be-simpletracker/internal/core/workout/models"
	workoutrepo "be-simpletracker/internal/core/workout/repository"
	"be-simpletracker/internal/database"
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"

	"gorm.io/gorm"
)

func GetOrCreateToday(ctx context.Context, offset int) (models.WorkoutLog, error) {
	return GetOrCreateDay(ctx, clock.ZerodTime(offset))
}

// GetOrCreateDay loads the workout log for day (local midnight), creating it with the plan
// assigned to that weekday if missing. Concurrent callers for the same day get one row.
func GetOrCreateDay(ctx context.Context, day time.Time) (models.WorkoutLog, error) {
	workoutDay, err := workoutrepo.LoadByDate(ctx, day)
	if err == nil {
		return workoutDay, nil
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return models.WorkoutLog{}, err
	}
	plan, err := GetPlanByDay(ctx, int(day.Weekday()))
	if err != nil {
		return models.WorkoutLog{}, err
	}
	var planID *uint
	if plan != nil {
		id := plan.ID
		planID = &id
	}
	newLog := models.WorkoutLog{
		Date:          day,
		WorkoutPlanID: planID,
	}
	if err := workoutrepo.CreateMinimalIfMissing(ctx, &newLog); err != nil {
		return models.WorkoutLog{}, err
	}
	return workoutrepo.LoadByDate(ctx, day)
}

func SwitchPlan(ctx context.Context, offset int, planID *uint) (PreviousWorkoutResponse, error) {
	day, err := GetOrCreateToday(ctx, offset)
	if err != nil {
		return PreviousWorkoutResponse{}, err
	}
	if planID != nil {
		exists, err := workoutrepo.WorkoutPlanExists(ctx, *planID)
		if err != nil {
			return PreviousWorkoutResponse{}, err
		}
		if !exists {
			return PreviousWorkoutResponse{}, fmt.Errorf("workout plan not found: %w", gorm.ErrRecordNotFound)
		}
	}
	if err := workoutrepo.UpdateWorkoutPlanID(ctx, day.ID, planID); err != nil {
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
	Day                 models.WorkoutLog    `json:"day"`
	PlannedExercises    []ExerciseGroup      `json:"planned_exercises"`
	PlannedCardio       any                  `json:"planned_cardio"`
	LoggedCardio        *models.Cardio       `json:"logged_cardio"`
	PlannedPreMobility  *MobilityRoutineView `json:"planned_pre_mobility"`
	LoggedPreMobility   *MobilityLoggedView  `json:"logged_pre_mobility"`
	PlannedPostMobility *MobilityRoutineView `json:"planned_post_mobility"`
	LoggedPostMobility  *MobilityLoggedView  `json:"logged_post_mobility"`
}

type MobilityRoutineView struct {
	Title string   `json:"title"`
	Items []string `json:"items"`
}

type MobilityLoggedView struct {
	Title   string   `json:"title"`
	Items   []string `json:"items"`
	Checked []string `json:"checked"`
}

const (
	preMobilityTitle  = "Dynamic warmup"
	postMobilityTitle = "Static stretching"
)

func plannedPreMobilityFromPlan(plan *models.WorkoutPlan) *MobilityRoutineView {
	if plan == nil || len(plan.PreMobilityItems) == 0 {
		return nil
	}
	return &MobilityRoutineView{Title: preMobilityTitle, Items: append([]string{}, plan.PreMobilityItems...)}
}

func plannedPostMobilityFromPlan(plan *models.WorkoutPlan) *MobilityRoutineView {
	if plan == nil || len(plan.PostMobilityItems) == 0 {
		return nil
	}
	return &MobilityRoutineView{Title: postMobilityTitle, Items: append([]string{}, plan.PostMobilityItems...)}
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

func loggedPreMobilityView(plan *models.WorkoutPlan, log *models.WorkoutLog) *MobilityLoggedView {
	var items []string
	if plan != nil {
		items = append([]string{}, plan.PreMobilityItems...)
	}
	checked := append([]string{}, log.PreMobilityChecked...)
	if len(items) == 0 && len(checked) == 0 {
		return nil
	}
	if len(items) == 0 {
		items = append([]string{}, checked...)
	}
	checked = filterCheckedToItems(items, checked)
	return &MobilityLoggedView{Title: preMobilityTitle, Items: items, Checked: checked}
}

func loggedPostMobilityView(plan *models.WorkoutPlan, log *models.WorkoutLog) *MobilityLoggedView {
	var items []string
	if plan != nil {
		items = append([]string{}, plan.PostMobilityItems...)
	}
	checked := append([]string{}, log.PostMobilityChecked...)
	if len(items) == 0 && len(checked) == 0 {
		return nil
	}
	if len(items) == 0 {
		items = append([]string{}, checked...)
	}
	checked = filterCheckedToItems(items, checked)
	return &MobilityLoggedView{Title: postMobilityTitle, Items: items, Checked: checked}
}

func plannedCardioFromPlan(plan *models.WorkoutPlan) any {
	if plan == nil {
		return nil
	}
	t := strings.TrimSpace(plan.PlannedCardioType)
	if t == "" {
		return nil
	}
	return map[string]any{
		"type":    t,
		"minutes": plan.PlannedCardioMinutes,
	}
}

func GetMonthWorkoutLogs(ctx context.Context, monthOffset int) (MonthWorkoutLogsResponse, error) {
	today := clock.Now()
	target := today.AddDate(0, monthOffset, 0)
	startOfMonth := time.Date(target.Year(), target.Month(), 1, 0, 0, 0, 0, target.Location())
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
		Month:  target.Month(),
		Offset: monthOffset,
	}, nil
}

const (
	maxActivityRollingDays = 730
	maxActivityWeeks       = 104
)

var ErrInvalidActivityMode = errors.New("invalid activity mode")

type WorkoutActivityResponse struct {
	ActiveDates []string   `json:"active_dates"`
	Range       MonthRange `json:"range"`
	Mode        string     `json:"mode"`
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
	return WorkoutActivityResponse{
		ActiveDates: active,
		Range:       MonthRange{Start: start, End: end},
		Mode:        mode,
	}, nil
}

func UpsertCardio(ctx context.Context, offset int, minutes int, cardioType string, notes string) (*models.Cardio, error) {
	t, err := GetOrCreateToday(ctx, offset)
	if err != nil {
		return nil, err
	}
	ctype := strings.TrimSpace(cardioType)
	if ctype == "" && t.WorkoutPlan != nil {
		ctype = strings.TrimSpace(t.WorkoutPlan.PlannedCardioType)
	}
	if ctype == "" {
		return nil, workoutrepo.Invalid("cardio type is required when the plan has no planned cardio")
	}
	existing, err := workoutrepo.FirstCardioByWorkoutLogID(ctx, t.ID)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		row := models.Cardio{
			WorkoutLogID: t.ID,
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

func UpsertCardioForWorkoutLog(ctx context.Context, offset int, minutes int, cardioType string, notes string) (*models.Cardio, error) {
	return UpsertCardio(ctx, offset, minutes, cardioType, notes)
}

func GetPreviousWorkoutView(ctx context.Context, offset int) (PreviousWorkoutResponse, error) {
	today, err := GetOrCreateToday(ctx, offset)
	if err != nil {
		return PreviousWorkoutResponse{}, err
	}
	logged := today.Exercises
	var planned []models.Exercise
	if today.WorkoutPlan != nil {
		planned = today.WorkoutPlan.Exercises
	}
	loggedMap := make(map[string]models.LoggedExercise)
	for _, l := range logged {
		if l.Exercise != nil {
			loggedMap[l.Exercise.Name] = l
		}
	}
	results := make([]ExerciseGroup, 0)
	for _, p := range planned {
		group := ExerciseGroup{Planned: &p}
		if log, ok := loggedMap[p.Name]; ok {
			group.Logged = &log
			delete(loggedMap, p.Name)
		}
		group.Previous, group.Max = previousAndMax(ctx, today.Date, p.Name)
		results = append(results, group)
	}
	for _, l := range loggedMap {
		if l.Exercise == nil {
			results = append(results, ExerciseGroup{Logged: &l})
			continue
		}
		group := ExerciseGroup{Logged: &l}
		group.Previous, group.Max = previousAndMax(ctx, today.Date, l.Exercise.Name)
		results = append(results, group)
	}
	return PreviousWorkoutResponse{
		Day:                 today,
		PlannedExercises:    results,
		PlannedCardio:       plannedCardioFromPlan(today.WorkoutPlan),
		LoggedCardio:        today.Cardio,
		PlannedPreMobility:  plannedPreMobilityFromPlan(today.WorkoutPlan),
		LoggedPreMobility:   loggedPreMobilityView(today.WorkoutPlan, &today),
		PlannedPostMobility: plannedPostMobilityFromPlan(today.WorkoutPlan),
		LoggedPostMobility:  loggedPostMobilityView(today.WorkoutPlan, &today),
	}, nil
}

func UpsertMobilityPre(ctx context.Context, offset int, checked []string) (*MobilityLoggedView, error) {
	t, err := GetOrCreateToday(ctx, offset)
	if err != nil {
		return nil, err
	}
	var items []string
	if t.WorkoutPlan != nil {
		items = append([]string{}, t.WorkoutPlan.PreMobilityItems...)
	}
	if len(items) == 0 {
		return nil, workoutrepo.Invalid("no dynamic warmup planned for this day")
	}
	filtered := filterCheckedToItems(items, checked)
	if err := workoutrepo.UpdatePreMobilityChecked(ctx, t.ID, filtered); err != nil {
		return nil, err
	}
	reloaded, err := workoutrepo.LoadByDate(ctx, clock.ZerodTime(offset))
	if err != nil {
		return nil, err
	}
	return loggedPreMobilityView(reloaded.WorkoutPlan, &reloaded), nil
}

func UpsertMobilityPost(ctx context.Context, offset int, checked []string) (*MobilityLoggedView, error) {
	t, err := GetOrCreateToday(ctx, offset)
	if err != nil {
		return nil, err
	}
	var items []string
	if t.WorkoutPlan != nil {
		items = append([]string{}, t.WorkoutPlan.PostMobilityItems...)
	}
	if len(items) == 0 {
		return nil, workoutrepo.Invalid("no static stretching planned for this day")
	}
	filtered := filterCheckedToItems(items, checked)
	if err := workoutrepo.UpdatePostMobilityChecked(ctx, t.ID, filtered); err != nil {
		return nil, err
	}
	reloaded, err := workoutrepo.LoadByDate(ctx, clock.ZerodTime(offset))
	if err != nil {
		return nil, err
	}
	return loggedPostMobilityView(reloaded.WorkoutPlan, &reloaded), nil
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
var ErrExerciseNotFound = errors.New("exercise not found")

type LogSetInput struct {
	ClientID    string
	Day         time.Time // local midnight of the workout day
	ExerciseID  uint
	Reps        uint
	Weight      float32
	WeightSetup string
	Side        *string
	PairID      *string
}

type LogSetResult struct {
	Exercise      models.LoggedExercise
	Set           models.LoggedSet
	Created       bool
	FirstSetOfDay bool
}

// LogSet creates one set idempotently (keyed by client_id), creating the day's workout log and
// the logged exercise when needed, and returns the full logged exercise.
func LogSet(ctx context.Context, in LogSetInput) (LogSetResult, error) {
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
		ExerciseID:   in.ExerciseID,
		Reps:         in.Reps,
		Weight:       in.Weight,
		WeightSetup:  in.WeightSetup,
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

// SaveMachineSettings stores the caller's own machine settings for a shared exercise. Blank rows
// (no label and no value) are dropped; an empty result clears them.
func SaveMachineSettings(ctx context.Context, exerciseID uint, settings []models.MachineSetting) (*models.Exercise, error) {
	clean := make([]models.MachineSetting, 0, len(settings))
	for _, m := range settings {
		m.Label, m.Value = strings.TrimSpace(m.Label), strings.TrimSpace(m.Value)
		if m.Label == "" && m.Value == "" {
			continue
		}
		if m.Label == "" {
			return nil, workoutrepo.Invalid("every machine setting needs a label")
		}
		if len(m.Label) > 60 || len(m.Value) > 60 {
			return nil, workoutrepo.Invalid("machine setting labels and values are at most 60 characters")
		}
		clean = append(clean, m)
	}
	if len(clean) > 20 {
		return nil, workoutrepo.Invalid("at most 20 machine settings per exercise")
	}
	return workoutrepo.SaveMachineSettings(ctx, exerciseID, clean)
}

func GetAllExercises(ctx context.Context, excludeIDs []uint) ([]models.Exercise, error) {
	return workoutrepo.FindAllExercises(ctx, excludeIDs)
}

// ValidationError and ErrForbidden come from the repository; handlers map them to 400 and 403.
type ValidationError = workoutrepo.ValidationError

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
		return nil, workoutrepo.Invalid("program name is required")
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
		return nil, workoutrepo.Invalid("plan name is required")
	}
	if _, err := workoutrepo.FindWorkoutProgramByID(ctx, programID); err != nil {
		return nil, fmt.Errorf("program not found: %w", err)
	}
	if dayOfWeek != nil && (*dayOfWeek < 0 || *dayOfWeek > 6) {
		return nil, workoutrepo.Invalid("day_of_week must be between 0 and 6")
	}
	plan := &models.WorkoutPlan{Name: name, WorkoutProgramID: &programID}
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
		return nil, workoutrepo.Invalid("program name is required")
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
	loadType := models.ExerciseLoadType("")
	if len(loadTypes) > 0 {
		loadType = loadTypes[0]
	}
	exercise := models.Exercise{
		Name:        name,
		RepRollover: repRollover,
		Cues:        cues,
		LoadType:    models.NormalizeExerciseLoadType(loadType),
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
		return nil, workoutrepo.Invalid("day_of_week must be between 0 (Sunday) and 6 (Saturday)")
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
	if err := workoutrepo.UnassignOtherPlansFromProgramDay(ctx, *plan.WorkoutProgramID, dayOfWeek, planID); err != nil {
		return nil, fmt.Errorf("failed to unassign existing plan: %w", err)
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
	return unassignPlanFromDay(ctx, planID, nil)
}

func UnassignPlanFromSpecificDay(ctx context.Context, planID uint, dayOfWeek int) (*models.WorkoutPlan, error) {
	if dayOfWeek < 0 || dayOfWeek > 6 {
		return nil, workoutrepo.Invalid("day_of_week must be between 0 (Sunday) and 6 (Saturday)")
	}
	return unassignPlanFromDay(ctx, planID, &dayOfWeek)
}

func unassignPlanFromDay(ctx context.Context, planID uint, dayOfWeek *int) (*models.WorkoutPlan, error) {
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

func GetPlanByDay(ctx context.Context, dayOfWeek int) (*models.WorkoutPlan, error) {
	if dayOfWeek < 0 || dayOfWeek > 6 {
		return nil, workoutrepo.Invalid("day_of_week must be between 0 (Sunday) and 6 (Saturday)")
	}
	program, err := workoutrepo.FindActiveWorkoutProgram(ctx)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	plan, err := workoutrepo.FindWorkoutPlanByProgramAndDay(ctx, program.ID, dayOfWeek)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return workoutrepo.LoadPlanWithOrderedExercises(ctx, plan.ID)
}

func UpdateExerciseCues(ctx context.Context, exerciseID uint, cues string) (*models.Exercise, error) {
	return workoutrepo.UpdateExerciseCues(ctx, exerciseID, cues)
}

type ExerciseListResult = workoutrepo.ExerciseListResult

func ListExercises(ctx context.Context, page, pageSize int, search string) (ExerciseListResult, error) {
	return workoutrepo.ListExercises(ctx, page, pageSize, search)
}

func LoadLoggedExercise(ctx context.Context, id uint) (models.LoggedExercise, error) {
	return workoutrepo.LoadLoggedExercise(ctx, id)
}

func SetPlannedCardio(ctx context.Context, planID uint, cardioType string, minutes int) (*models.WorkoutPlan, error) {
	if minutes < 0 {
		return nil, workoutrepo.Invalid("planned cardio minutes cannot be negative")
	}
	cardioType = strings.TrimSpace(cardioType)
	if cardioType == "" {
		minutes = 0
	}
	if err := workoutrepo.UpdatePlannedCardio(ctx, planID, cardioType, minutes); err != nil {
		return nil, err
	}
	return workoutrepo.LoadPlanWithOrderedExercises(ctx, planID)
}

func SetPlannedMobility(ctx context.Context, planID uint, preItems, postItems []string) (*models.WorkoutPlan, error) {
	normalize := func(items []string) []string {
		result := make([]string, 0, len(items))
		seen := make(map[string]struct{}, len(items))
		for _, item := range items {
			item = strings.TrimSpace(item)
			if item == "" {
				continue
			}
			key := strings.ToLower(item)
			if _, exists := seen[key]; exists {
				continue
			}
			seen[key] = struct{}{}
			result = append(result, item)
		}
		return result
	}
	preItems = normalize(preItems)
	postItems = normalize(postItems)
	if err := workoutrepo.UpdateMobilityItems(ctx, planID, preItems, postItems); err != nil {
		return nil, err
	}
	return workoutrepo.LoadPlanWithOrderedExercises(ctx, planID)
}

func RenameWorkoutPlan(ctx context.Context, id uint, name string) (*models.WorkoutPlan, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, workoutrepo.Invalid("routine name is required")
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

var stepKeyPattern = regexp.MustCompile(`^(lift-\d+|cardio|warmup|cooldown)$`)

func validStepKeys(keys []string) error {
	for _, k := range keys {
		if !stepKeyPattern.MatchString(k) {
			return workoutrepo.Invalid("unknown step %q", k)
		}
	}
	return nil
}

func withKeys(have []string, add []string, skipped bool) []string {
	out := make([]string, 0, len(have)+len(add))
	drop := make(map[string]bool, len(add))
	for _, k := range add {
		drop[k] = true
	}
	for _, k := range have {
		if !drop[k] {
			out = append(out, k)
		}
	}
	if skipped {
		for _, k := range add {
			if drop[k] { // first occurrence only: a key repeated in one request is stored once
				out = append(out, k)
				delete(drop, k)
			}
		}
	}
	return out
}

// SetStepsSkipped marks steps as "won't do today" (or takes the mark off). Idempotent.
func SetStepsSkipped(ctx context.Context, offset int, keys []string, skipped bool) (models.WorkoutLog, error) {
	if err := validStepKeys(keys); err != nil {
		return models.WorkoutLog{}, err
	}
	day, err := GetOrCreateToday(ctx, offset)
	if err != nil {
		return models.WorkoutLog{}, err
	}
	if err := workoutrepo.UpdateDayState(ctx, day.ID, day.CompletedAt, withKeys(day.SkippedSteps, keys, skipped)); err != nil {
		return models.WorkoutLog{}, err
	}
	return workoutrepo.LoadByDate(ctx, clock.ZerodTime(offset))
}

// CompleteDay stamps the day as finished, marking skipSteps skipped in the same write. Stamping an
// already finished day keeps its first time. Rows already written stay as they are: the stamp is a
// marker the UI reads, and the place later "day finished" processing hangs off.
func CompleteDay(ctx context.Context, offset int, skipSteps []string) (models.WorkoutLog, error) {
	if err := validStepKeys(skipSteps); err != nil {
		return models.WorkoutLog{}, err
	}
	day, err := GetOrCreateToday(ctx, offset)
	if err != nil {
		return models.WorkoutLog{}, err
	}
	at := day.CompletedAt
	if at == nil {
		now := clock.Now()
		at = &now
	}
	if err := workoutrepo.UpdateDayState(ctx, day.ID, at, withKeys(day.SkippedSteps, skipSteps, true)); err != nil {
		return models.WorkoutLog{}, err
	}
	return workoutrepo.LoadByDate(ctx, clock.ZerodTime(offset))
}

// ReopenDay clears the done stamp so the day can be amended. Skipped steps stay.
func ReopenDay(ctx context.Context, offset int) (models.WorkoutLog, error) {
	day, err := GetOrCreateToday(ctx, offset)
	if err != nil {
		return models.WorkoutLog{}, err
	}
	if err := workoutrepo.UpdateDayState(ctx, day.ID, nil, day.SkippedSteps); err != nil {
		return models.WorkoutLog{}, err
	}
	return workoutrepo.LoadByDate(ctx, clock.ZerodTime(offset))
}
