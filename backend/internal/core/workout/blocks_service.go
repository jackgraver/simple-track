package workout

import (
	"context"
	"errors"
	"strings"
	"time"

	"be-simpletracker/internal/clock"
	"be-simpletracker/internal/core/workout/models"
	workoutrepo "be-simpletracker/internal/core/workout/repository"
)

const (
	defaultCardioType   = "Cardio"
	maxBlockLabel       = 60
	maxCardioType       = 60
	maxCardioMinutes    = 600
	maxMobilityItems    = 50
	maxMobilityItemText = 100
)

type BlockInput struct {
	Type          models.BlockType
	Label         string
	MobilityItems []string
	CardioType    string
	CardioMinutes int
	Position      *int
	ExerciseIDs   []uint
	// Frequency nil means every session. ExerciseFrequency carries the exercises' own when
	// recreating a deleted block.
	Frequency         *models.Frequency
	ExerciseFrequency map[uint]models.Frequency
}

// BlockPatch: nil fields stay. An empty CardioType or a zero CardioMinutes clears it.
type BlockPatch struct {
	Label         *string
	MobilityItems *[]string
	CardioType    *string
	CardioMinutes *int
	Frequency     *models.Frequency
}

func cleanFrequency(f *models.Frequency) (models.Frequency, error) {
	if f == nil {
		return models.EverySession, nil
	}
	if f.EveryN < 1 || f.EveryN > models.MaxEveryN {
		return models.Frequency{}, workoutrepo.Invalid("every_n must be between 1 and %d", models.MaxEveryN)
	}
	if f.EveryOffset < 0 || f.EveryOffset >= f.EveryN {
		return models.Frequency{}, workoutrepo.Invalid("every_offset must be between 0 and every_n - 1")
	}
	out := *f
	out.EveryUnit = f.Unit()
	if out.EveryUnit != models.UnitSession && out.EveryUnit != models.UnitWeek && out.EveryUnit != models.UnitMonth {
		return models.Frequency{}, workoutrepo.Invalid("every_unit must be session, week or month")
	}
	return out, nil
}

func cleanLabel(label string) (string, error) {
	label = strings.TrimSpace(label)
	if len([]rune(label)) > maxBlockLabel {
		return "", workoutrepo.Invalid("block label is at most %d characters", maxBlockLabel)
	}
	return label, nil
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
			return nil, workoutrepo.Invalid("mobility items are at most %d characters", maxMobilityItemText)
		}
		key := strings.ToLower(item)
		if _, exists := seen[key]; exists {
			continue
		}
		seen[key] = struct{}{}
		result = append(result, item)
	}
	if len(result) > maxMobilityItems {
		return nil, workoutrepo.Invalid("a mobility block has at most %d items", maxMobilityItems)
	}
	return result, nil
}

func cleanCardio(cardioType string, minutes int) (*string, *int, error) {
	cardioType = strings.TrimSpace(cardioType)
	if len([]rune(cardioType)) > maxCardioType {
		return nil, nil, workoutrepo.Invalid("cardio type is at most %d characters", maxCardioType)
	}
	if minutes < 0 || minutes > maxCardioMinutes {
		return nil, nil, workoutrepo.Invalid("cardio minutes must be between 0 and %d", maxCardioMinutes)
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

func CreatePlanBlock(ctx context.Context, planID uint, in BlockInput) (*models.WorkoutPlan, models.WorkoutPlanBlock, error) {
	if !in.Type.Valid() {
		return nil, models.WorkoutPlanBlock{}, workoutrepo.Invalid("type must be mobility, lifts or cardio")
	}
	label, err := cleanLabel(in.Label)
	if err != nil {
		return nil, models.WorkoutPlanBlock{}, err
	}
	frequency, err := cleanFrequency(in.Frequency)
	if err != nil {
		return nil, models.WorkoutPlanBlock{}, err
	}
	nb := workoutrepo.NewPlanBlock{Type: in.Type, Label: label, Position: in.Position, Frequency: frequency}
	switch in.Type {
	case models.BlockTypeMobility:
		if nb.MobilityItems, err = normalizeMobilityItems(in.MobilityItems); err != nil {
			return nil, models.WorkoutPlanBlock{}, err
		}
	case models.BlockTypeCardio:
		if nb.CardioType, nb.CardioMinutes, err = cleanCardio(in.CardioType, in.CardioMinutes); err != nil {
			return nil, models.WorkoutPlanBlock{}, err
		}
	case models.BlockTypeLifts:
		nb.ExerciseIDs = in.ExerciseIDs
		nb.ExerciseFrequency = make(map[uint]models.Frequency, len(in.ExerciseFrequency))
		for id, f := range in.ExerciseFrequency {
			if nb.ExerciseFrequency[id], err = cleanFrequency(&f); err != nil {
				return nil, models.WorkoutPlanBlock{}, err
			}
		}
	}
	if in.Type != models.BlockTypeMobility && len(in.MobilityItems) > 0 {
		return nil, models.WorkoutPlanBlock{}, workoutrepo.Invalid("only a mobility block has mobility items")
	}
	if in.Type != models.BlockTypeCardio && (strings.TrimSpace(in.CardioType) != "" || in.CardioMinutes != 0) {
		return nil, models.WorkoutPlanBlock{}, workoutrepo.Invalid("only a cardio block has a cardio type and minutes")
	}
	if in.Type != models.BlockTypeLifts && len(in.ExerciseIDs) > 0 {
		return nil, models.WorkoutPlanBlock{}, workoutrepo.Invalid("only a lifts block has exercises")
	}
	block, err := workoutrepo.CreatePlanBlock(ctx, planID, nb)
	if err != nil {
		return nil, models.WorkoutPlanBlock{}, err
	}
	plan, err := workoutrepo.LoadPlanWithOrderedExercises(ctx, planID)
	return plan, block, err
}

func UpdatePlanBlock(ctx context.Context, planID, blockID uint, patch BlockPatch) (*models.WorkoutPlan, error) {
	block, err := workoutrepo.FindPlanBlock(ctx, planID, blockID)
	if err != nil {
		return nil, err
	}
	updates := map[string]any{}
	if patch.Label != nil {
		label, err := cleanLabel(*patch.Label)
		if err != nil {
			return nil, err
		}
		updates["label"] = label
	}
	if patch.MobilityItems != nil {
		if block.Type != models.BlockTypeMobility {
			return nil, workoutrepo.Invalid("only a mobility block has mobility items")
		}
		items, err := normalizeMobilityItems(*patch.MobilityItems)
		if err != nil {
			return nil, err
		}
		block.MobilityItems = items
		updates["mobility_items"] = block.MobilityItems
	}
	if patch.CardioType != nil || patch.CardioMinutes != nil {
		if block.Type != models.BlockTypeCardio {
			return nil, workoutrepo.Invalid("only a cardio block has a cardio type and minutes")
		}
		cardioType, minutes := "", 0
		if block.CardioType != nil {
			cardioType = *block.CardioType
		}
		if block.CardioMinutes != nil {
			minutes = *block.CardioMinutes
		}
		if patch.CardioType != nil {
			cardioType = *patch.CardioType
		}
		if patch.CardioMinutes != nil {
			minutes = *patch.CardioMinutes
		}
		t, m, err := cleanCardio(cardioType, minutes)
		if err != nil {
			return nil, err
		}
		updates["cardio_type"] = t
		updates["cardio_minutes"] = m
	}
	if patch.Frequency != nil {
		f, err := cleanFrequency(patch.Frequency)
		if err != nil {
			return nil, err
		}
		updates["every_n"] = f.EveryN
		updates["every_offset"] = f.EveryOffset
		updates["every_unit"] = f.EveryUnit
	}
	if items, ok := updates["mobility_items"]; ok {
		delete(updates, "mobility_items")
		if err := workoutrepo.UpdatePlanBlockMobilityItems(ctx, planID, blockID, items.([]string)); err != nil {
			return nil, err
		}
	}
	if err := workoutrepo.UpdatePlanBlock(ctx, planID, blockID, updates); err != nil {
		return nil, err
	}
	return workoutrepo.LoadPlanWithOrderedExercises(ctx, planID)
}

func DeletePlanBlock(ctx context.Context, planID, blockID uint) (*models.WorkoutPlan, models.WorkoutPlanBlock, error) {
	block, err := workoutrepo.DeletePlanBlock(ctx, planID, blockID)
	if err != nil {
		return nil, models.WorkoutPlanBlock{}, err
	}
	plan, err := workoutrepo.LoadPlanWithOrderedExercises(ctx, planID)
	return plan, block, err
}

func ReorderPlanBlocks(ctx context.Context, planID uint, ids []uint) (*models.WorkoutPlan, error) {
	if err := workoutrepo.ReorderPlanBlocks(ctx, planID, ids); err != nil {
		return nil, err
	}
	return workoutrepo.LoadPlanWithOrderedExercises(ctx, planID)
}

func AddExerciseToPlanBlock(ctx context.Context, planID, blockID, exerciseID uint) (*models.WorkoutPlan, error) {
	if err := workoutrepo.AddExerciseToPlanBlock(ctx, planID, blockID, exerciseID); err != nil {
		return nil, err
	}
	return workoutrepo.LoadPlanWithOrderedExercises(ctx, planID)
}

func RemoveExerciseFromPlanBlock(ctx context.Context, planID, blockID, exerciseID uint) (*models.WorkoutPlan, error) {
	if err := workoutrepo.RemoveExerciseFromPlanBlock(ctx, planID, blockID, exerciseID); err != nil {
		return nil, err
	}
	return workoutrepo.LoadPlanWithOrderedExercises(ctx, planID)
}

func SetPlanExerciseFrequency(ctx context.Context, planID, blockID, exerciseID uint, f models.Frequency) (*models.WorkoutPlan, error) {
	clean, err := cleanFrequency(&f)
	if err != nil {
		return nil, err
	}
	if err := workoutrepo.UpdatePlanExerciseFrequency(ctx, planID, blockID, exerciseID, clean); err != nil {
		return nil, err
	}
	return workoutrepo.LoadPlanWithOrderedExercises(ctx, planID)
}

func ReorderPlanBlockExercises(ctx context.Context, planID, blockID uint, ids []uint) (*models.WorkoutPlan, error) {
	if err := workoutrepo.ReorderPlanBlockExercises(ctx, planID, blockID, ids); err != nil {
		return nil, err
	}
	return workoutrepo.LoadPlanWithOrderedExercises(ctx, planID)
}

type LogBlockInput struct {
	Type          models.BlockType
	Label         string
	MobilityItems []string
}

// AddLogBlock adds a block to one day's workout only; the plan is never changed.
func AddLogBlock(ctx context.Context, offset int, in LogBlockInput) (models.WorkoutLogBlock, error) {
	if !in.Type.Valid() {
		return models.WorkoutLogBlock{}, workoutrepo.Invalid("type must be mobility, lifts or cardio")
	}
	label, err := cleanLabel(in.Label)
	if err != nil {
		return models.WorkoutLogBlock{}, err
	}
	nb := workoutrepo.NewLogBlock{Type: in.Type, Label: label}
	if in.Type == models.BlockTypeMobility {
		if nb.MobilityItems, err = normalizeMobilityItems(in.MobilityItems); err != nil {
			return models.WorkoutLogBlock{}, err
		}
	} else if len(in.MobilityItems) > 0 {
		return models.WorkoutLogBlock{}, workoutrepo.Invalid("only a mobility block has mobility items")
	}
	day, err := GetOrCreateToday(ctx, offset)
	if err != nil {
		return models.WorkoutLogBlock{}, err
	}
	return workoutrepo.AddLogBlock(ctx, day.ID, nb)
}

type LogBlockPatch struct {
	Label              *string
	Done               *bool
	Skipped            *bool
	SkippedExerciseIDs *[]uint
	MobilityItems      *[]string
}

func uniqueIDs(ids []uint) []uint {
	seen := make(map[uint]bool, len(ids))
	out := make([]uint, 0, len(ids))
	for _, id := range ids {
		if id != 0 && !seen[id] {
			seen[id] = true
			out = append(out, id)
		}
	}
	return out
}

func UpdateLogBlock(ctx context.Context, blockID uint, patch LogBlockPatch) (models.WorkoutLogBlock, error) {
	block, err := workoutrepo.FindLogBlock(ctx, blockID)
	if err != nil {
		return models.WorkoutLogBlock{}, err
	}
	rp := workoutrepo.LogBlockPatch{Done: patch.Done, Skipped: patch.Skipped}
	if patch.SkippedExerciseIDs != nil {
		if block.Type != models.BlockTypeLifts {
			return models.WorkoutLogBlock{}, workoutrepo.Invalid("only a lifts block has exercises to skip")
		}
		ids := uniqueIDs(*patch.SkippedExerciseIDs)
		rp.SkippedExerciseIDs = &ids
	}
	if patch.Label != nil {
		label, err := cleanLabel(*patch.Label)
		if err != nil {
			return models.WorkoutLogBlock{}, err
		}
		rp.Label = &label
	}
	if patch.MobilityItems != nil {
		if block.Type != models.BlockTypeMobility {
			return models.WorkoutLogBlock{}, workoutrepo.Invalid("only a mobility block has mobility items")
		}
		items, err := normalizeMobilityItems(*patch.MobilityItems)
		if err != nil {
			return models.WorkoutLogBlock{}, err
		}
		rp.MobilityItems = &items
	}
	return workoutrepo.UpdateLogBlock(ctx, block, rp, clock.Now())
}

func DeleteLogBlock(ctx context.Context, blockID uint) error {
	return workoutrepo.DeleteLogBlock(ctx, blockID)
}

// SetLogBlockMobility stores the ticked items of a mobility block; items it doesn't list are
// dropped.
func SetLogBlockMobility(ctx context.Context, blockID uint, checked []string) (models.WorkoutLogBlock, error) {
	block, err := workoutrepo.FindLogBlock(ctx, blockID)
	if err != nil {
		return models.WorkoutLogBlock{}, err
	}
	if block.Type != models.BlockTypeMobility {
		return models.WorkoutLogBlock{}, workoutrepo.Invalid("only a mobility block has items to tick")
	}
	if err := workoutrepo.SetLogBlockMobilityChecked(ctx, &block, filterCheckedToItems(block.MobilityItems, checked)); err != nil {
		return models.WorkoutLogBlock{}, err
	}
	return block, nil
}

// UpsertLogBlockCardio logs a cardio block. With no type it takes the plan block's, else
// "Cardio".
func UpsertLogBlockCardio(ctx context.Context, blockID uint, minutes int, cardioType, notes string) (*models.Cardio, error) {
	block, err := workoutrepo.FindLogBlock(ctx, blockID)
	if err != nil {
		return nil, err
	}
	if block.Type != models.BlockTypeCardio {
		return nil, workoutrepo.Invalid("cardio is logged in a cardio block")
	}
	if minutes < 0 || minutes > maxCardioMinutes {
		return nil, workoutrepo.Invalid("cardio minutes must be between 0 and %d", maxCardioMinutes)
	}
	ctype := strings.TrimSpace(cardioType)
	if len([]rune(ctype)) > maxCardioType {
		return nil, workoutrepo.Invalid("cardio type is at most %d characters", maxCardioType)
	}
	if ctype == "" && block.PlanBlockID != nil {
		if pb, err := workoutrepo.FindPlanBlockByID(ctx, *block.PlanBlockID); err == nil && pb.CardioType != nil {
			ctype = *pb.CardioType
		}
	}
	return upsertBlockCardio(ctx, block.WorkoutLogID, block.ID, minutes, ctype, notes)
}

// AddExerciseToLogBlock adds an exercise with no sets to a lifts block.
func AddExerciseToLogBlock(ctx context.Context, blockID, exerciseID uint) (models.LoggedExercise, error) {
	block, err := workoutrepo.FindLogBlock(ctx, blockID)
	if err != nil {
		return models.LoggedExercise{}, err
	}
	le := models.LoggedExercise{WorkoutLogID: block.WorkoutLogID, LogBlockID: &block.ID, ExerciseID: exerciseID, Sets: []models.LoggedSet{}}
	if err := workoutrepo.CreateLoggedExercise(ctx, &le); err != nil && !errors.Is(err, workoutrepo.ErrLoggedExerciseExists) {
		return models.LoggedExercise{}, err
	}
	return workoutrepo.LoadLoggedExercise(ctx, le.ID)
}

func RemoveExerciseFromLogBlock(ctx context.Context, blockID, exerciseID uint) error {
	if _, err := workoutrepo.FindLogBlock(ctx, blockID); err != nil {
		return err
	}
	return workoutrepo.RemoveLoggedExerciseFromBlock(ctx, blockID, exerciseID)
}

type PlannedCardio struct {
	Type    string `json:"type"`
	Minutes int    `json:"minutes"`
}

// LogBlockView is one block of the day as the logger shows it: the log block itself, plus for a
// lifts block its planned and logged exercises, for a cardio block its plan and its log.
type LogBlockView struct {
	models.WorkoutLogBlock
	Exercises     []ExerciseGroup `json:"exercises,omitempty"`
	PlannedCardio *PlannedCardio  `json:"planned_cardio,omitempty"`
	Cardio        *models.Cardio  `json:"cardio,omitempty"`
}

func logBlockViews(day *models.WorkoutLog, pm *prevMax, sessions planSessions) ([]LogBlockView, []NotDueItem) {
	planBlocks := map[uint]models.WorkoutPlanBlock{}
	for _, p := range day.WorkoutPlans {
		for _, b := range p.Blocks {
			planBlocks[b.ID] = b
		}
	}
	var firstLifts uint
	for _, b := range day.Blocks {
		if b.Type == models.BlockTypeLifts {
			firstLifts = b.ID
			break
		}
	}
	loggedIn := map[uint][]models.LoggedExercise{}
	for _, l := range day.Exercises {
		block := firstLifts
		if l.LogBlockID != nil {
			block = *l.LogBlockID
		}
		loggedIn[block] = append(loggedIn[block], l)
	}
	cardioIn := map[uint]*models.Cardio{}
	for i := range day.Cardios {
		if c := day.Cardios[i]; c.LogBlockID != nil {
			cardioIn[*c.LogBlockID] = &day.Cardios[i]
		}
	}
	views := make([]LogBlockView, 0, len(day.Blocks))
	notDue := []NotDueItem{}
	for _, b := range day.Blocks {
		v := LogBlockView{WorkoutLogBlock: b}
		var plan *models.WorkoutPlanBlock
		if b.PlanBlockID != nil {
			if pb, ok := planBlocks[*b.PlanBlockID]; ok {
				plan = &pb
			}
		}
		if plan != nil {
			untouched := b.DoneAt == nil && len(b.MobilityChecked) == 0 && len(loggedIn[b.ID]) == 0 && cardioIn[b.ID] == nil
			if item, off := sessions.notDue(plan.WorkoutPlanID, plan.Frequency); off && untouched {
				item.BlockID, item.BlockType, item.Name = plan.ID, plan.Type, plan.Label
				notDue = append(notDue, item)
				continue
			}
		}
		switch b.Type {
		case models.BlockTypeLifts:
			var skipped []NotDueItem
			v.Exercises, skipped = liftsGroups(plan, loggedIn[b.ID], pm, sessions)
			notDue = append(notDue, skipped...)
		case models.BlockTypeCardio:
			if plan != nil && (plan.CardioType != nil || plan.CardioMinutes != nil) {
				pc := PlannedCardio{Type: defaultCardioType}
				if plan.CardioType != nil {
					pc.Type = *plan.CardioType
				}
				if plan.CardioMinutes != nil {
					pc.Minutes = *plan.CardioMinutes
				}
				v.PlannedCardio = &pc
			}
			v.Cardio = cardioIn[b.ID]
		case models.BlockTypeMobility:
			if v.MobilityItems == nil {
				v.MobilityItems = []string{}
			}
			if v.MobilityChecked == nil {
				v.MobilityChecked = []string{}
			}
		}
		views = append(views, v)
	}
	return views, notDue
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
			if item, off := sessions.exerciseNotDue(plan.WorkoutPlanID, p); off && !isLogged {
				item.ExerciseID, item.Name = p.ID, p.Name
				notDue = append(notDue, item)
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

type prevMaxEntry struct{ previous, max *models.LoggedExercise }

type prevMax struct {
	ctx   context.Context
	day   time.Time
	cache map[string]prevMaxEntry
}

func newPrevMax(ctx context.Context, day time.Time) *prevMax {
	return &prevMax{ctx: ctx, day: day, cache: map[string]prevMaxEntry{}}
}

func (p *prevMax) get(exercise string) (*models.LoggedExercise, *models.LoggedExercise) {
	if e, ok := p.cache[exercise]; ok {
		return e.previous, e.max
	}
	prev, max := previousAndMax(p.ctx, p.day, exercise)
	p.cache[exercise] = prevMaxEntry{prev, max}
	return prev, max
}
