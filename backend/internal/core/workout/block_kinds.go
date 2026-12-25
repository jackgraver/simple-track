package workout

import (
	"maps"
	"slices"
	"strings"

	"be-simpletracker/internal/api/apierr"
	"be-simpletracker/internal/core/workout/models"
	workoutrepo "be-simpletracker/internal/core/workout/repository"
)

// blockKind is what differs between block types. A new type also needs a migration: the type and
// config CHECKs on workout_plan_blocks and workout_log_blocks.
type blockKind interface {
	// cleanPlan validates the type's own fields of in and copies them to nb.
	cleanPlan(in BlockInput, nb *workoutrepo.NewPlanBlock) error
	cleanLog(in LogBlockInput, nb *workoutrepo.NewLogBlock) error
	// fillView adds the block's planned and logged data to v and returns what isn't due that day.
	fillView(v *LogBlockView, day blockDay) []NotDueItem
}

var blockKinds = map[models.BlockType]blockKind{
	models.BlockTypeMobility: mobilityKind{},
	models.BlockTypeLifts:    liftsKind{},
	models.BlockTypeCardio:   cardioKind{},
}

// blockDay is one log block's data for the day. plan is nil when the block isn't from a plan.
type blockDay struct {
	plan     *models.WorkoutPlanBlock
	logged   []models.LoggedExercise
	cardio   *models.Cardio
	prevMax  *prevMax
	sessions planSessions
}

func blockTypes() []models.BlockType {
	return slices.Sorted(maps.Keys(blockKinds))
}

func kindOf(t models.BlockType) (blockKind, error) {
	kind, ok := blockKinds[t]
	if !ok {
		names := []string{}
		for _, known := range blockTypes() {
			names = append(names, string(known))
		}
		return nil, apierr.Invalidf("type must be one of: %s", strings.Join(names, ", "))
	}
	return kind, nil
}

// blockField is a request field that only one block type has.
type blockField struct {
	owner models.BlockType
	name  string
}

var (
	mobilityItemsField = blockField{models.BlockTypeMobility, "mobility items"}
	cardioField        = blockField{models.BlockTypeCardio, "a cardio type and minutes"}
	exercisesField     = blockField{models.BlockTypeLifts, "exercises"}
	exerciseSkipsField = blockField{models.BlockTypeLifts, "exercises to skip"}
)

func checkFields(t models.BlockType, given ...blockField) error {
	for _, f := range given {
		if f.owner != t {
			return apierr.Invalidf("only a %s block has %s", f.owner, f.name)
		}
	}
	return nil
}

const (
	maxMobilityItems    = 50
	maxMobilityItemText = 100
)

type mobilityKind struct{}

func (mobilityKind) cleanPlan(in BlockInput, nb *workoutrepo.NewPlanBlock) (err error) {
	nb.MobilityItems, err = normalizeMobilityItems(in.MobilityItems)
	return err
}

func (mobilityKind) cleanLog(in LogBlockInput, nb *workoutrepo.NewLogBlock) (err error) {
	nb.MobilityItems, err = normalizeMobilityItems(in.MobilityItems)
	return err
}

func (mobilityKind) fillView(v *LogBlockView, _ blockDay) []NotDueItem {
	if v.MobilityItems == nil {
		v.MobilityItems = []string{}
	}
	if v.MobilityChecked == nil {
		v.MobilityChecked = []string{}
	}
	return nil
}

// normalizeMobilityItems trims, drops blanks and case-insensitive repeats.
func normalizeMobilityItems(items []string) ([]string, error) {
	result := make([]string, 0, len(items))
	seen := make(map[string]struct{}, len(items))
	for _, item := range items {
		item = strings.TrimSpace(item)
		if item == "" {
			continue
		}
		if len([]rune(item)) > maxMobilityItemText {
			return nil, apierr.Invalidf("mobility items are at most %d characters", maxMobilityItemText)
		}
		key := strings.ToLower(item)
		if _, exists := seen[key]; exists {
			continue
		}
		seen[key] = struct{}{}
		result = append(result, item)
	}
	if len(result) > maxMobilityItems {
		return nil, apierr.Invalidf("a mobility block has at most %d items", maxMobilityItems)
	}
	return result, nil
}

type liftsKind struct{}

func (liftsKind) cleanPlan(in BlockInput, nb *workoutrepo.NewPlanBlock) (err error) {
	nb.ExerciseIDs = in.ExerciseIDs
	nb.ExerciseFrequency = make(map[uint]models.Frequency, len(in.ExerciseFrequency))
	for id, f := range in.ExerciseFrequency {
		if nb.ExerciseFrequency[id], err = cleanFrequency(&f); err != nil {
			return err
		}
	}
	return nil
}

func (liftsKind) cleanLog(LogBlockInput, *workoutrepo.NewLogBlock) error { return nil }

func (liftsKind) fillView(v *LogBlockView, day blockDay) (notDue []NotDueItem) {
	v.Exercises, notDue = liftsGroups(day.plan, day.logged, day.prevMax, day.sessions)
	return notDue
}

func liftsGroups(plan *models.WorkoutPlanBlock, logged []models.LoggedExercise, pm *prevMax, sessions planSessions) ([]ExerciseGroup, []NotDueItem) {
	byExercise := make(map[uint]int, len(logged))
	for i, l := range logged {
		byExercise[l.ExerciseID] = i
	}
	used := make([]bool, len(logged))
	groups := []ExerciseGroup{}
	notDue := []NotDueItem{}
	if plan != nil {
		for i := range plan.Exercises {
			p := plan.Exercises[i]
			g := ExerciseGroup{Planned: &p}
			j, isLogged := byExercise[p.ID]
			if next := sessions.exerciseNextIn(plan.WorkoutPlanID, p); next > 0 && !isLogged {
				notDue = append(notDue, NotDueItem{PlanID: plan.WorkoutPlanID, ExerciseID: p.ID, Name: p.Name, NextIn: next})
				continue
			}
			if isLogged {
				l := logged[j]
				g.Logged = &l
				used[j] = true
			}
			g.Previous, g.Max = pm.get(p.Name)
			groups = append(groups, g)
		}
	}
	for j := range logged {
		if used[j] {
			continue
		}
		l := logged[j]
		g := ExerciseGroup{Logged: &l}
		if l.Exercise != nil {
			g.Previous, g.Max = pm.get(l.Exercise.Name)
		}
		groups = append(groups, g)
	}
	return groups, notDue
}

const (
	defaultCardioType = "Cardio"
	maxCardioType     = 60
	maxCardioMinutes  = 600
)

type cardioKind struct{}

func (cardioKind) cleanPlan(in BlockInput, nb *workoutrepo.NewPlanBlock) (err error) {
	nb.CardioType, nb.CardioMinutes, err = cleanCardio(in.CardioType, in.CardioMinutes)
	return err
}

func (cardioKind) cleanLog(LogBlockInput, *workoutrepo.NewLogBlock) error { return nil }

func (cardioKind) fillView(v *LogBlockView, day blockDay) []NotDueItem {
	v.Cardio = day.cardio
	if day.plan == nil || (day.plan.CardioType == nil && day.plan.CardioMinutes == nil) {
		return nil
	}
	v.PlannedCardio = &PlannedCardio{Type: defaultCardioType}
	if day.plan.CardioType != nil {
		v.PlannedCardio.Type = *day.plan.CardioType
	}
	if day.plan.CardioMinutes != nil {
		v.PlannedCardio.Minutes = *day.plan.CardioMinutes
	}
	return nil
}

func cleanCardio(cardioType string, minutes int) (*string, *int, error) {
	cardioType = strings.TrimSpace(cardioType)
	if len([]rune(cardioType)) > maxCardioType {
		return nil, nil, apierr.Invalidf("cardio type is at most %d characters", maxCardioType)
	}
	if minutes < 0 || minutes > maxCardioMinutes {
		return nil, nil, apierr.Invalidf("cardio minutes must be between 0 and %d", maxCardioMinutes)
	}
	var t *string
	if cardioType != "" {
		t = &cardioType
	}
	var m *int
	if minutes > 0 {
		m = &minutes
	}
	return t, m, nil
}
