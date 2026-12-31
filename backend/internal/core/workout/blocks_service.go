package workout

import (
	"context"
	"errors"
	"strings"

	"be-simpletracker/internal/api/apierr"
	"be-simpletracker/internal/clock"
	"be-simpletracker/internal/core/workout/models"
	workoutrepo "be-simpletracker/internal/core/workout/repository"
	"be-simpletracker/internal/database"
)

const maxBlockLabel = 60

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

func (in BlockInput) typeFields() []blockField {
	var fields []blockField
	if len(in.MobilityItems) > 0 {
		fields = append(fields, mobilityItemsField)
	}
	if strings.TrimSpace(in.CardioType) != "" || in.CardioMinutes != 0 {
		fields = append(fields, cardioField)
	}
	if len(in.ExerciseIDs) > 0 {
		fields = append(fields, exercisesField)
	}
	return fields
}

func cleanFrequency(f *models.Frequency) (models.Frequency, error) {
	if f == nil {
		return models.EverySession, nil
	}
	if f.EveryN < 1 || f.EveryN > models.MaxEveryN {
		return models.Frequency{}, apierr.Invalidf("every_n must be between 1 and %d", models.MaxEveryN)
	}
	if f.EveryOffset < 0 || f.EveryOffset >= f.EveryN {
		return models.Frequency{}, apierr.Invalidf("every_offset must be between 0 and every_n - 1")
	}
	out := *f
	out.EveryUnit = f.Unit()
	if out.EveryUnit != models.UnitSession && out.EveryUnit != models.UnitWeek && out.EveryUnit != models.UnitMonth {
		return models.Frequency{}, apierr.Invalid("every_unit must be session, week or month")
	}
	return out, nil
}

func cleanLabel(label string) (string, error) {
	label = strings.TrimSpace(label)
	if len([]rune(label)) > maxBlockLabel {
		return "", apierr.Invalidf("block label is at most %d characters", maxBlockLabel)
	}
	return label, nil
}

func CreatePlanBlock(ctx context.Context, planID uint, in BlockInput) (*models.WorkoutPlan, models.WorkoutPlanBlock, error) {
	kind, err := kindOf(in.Type)
	if err != nil {
		return nil, models.WorkoutPlanBlock{}, err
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
	if err := kind.cleanPlan(in, &nb); err != nil {
		return nil, models.WorkoutPlanBlock{}, err
	}
	if err := checkFields(in.Type, in.typeFields()...); err != nil {
		return nil, models.WorkoutPlanBlock{}, err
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
		if err := checkFields(block.Type, mobilityItemsField); err != nil {
			return nil, err
		}
		items, err := normalizeMobilityItems(*patch.MobilityItems)
		if err != nil {
			return nil, err
		}
		block.MobilityItems = items
		updates["mobility_items"] = block.MobilityItems
	}
	if patch.CardioType != nil || patch.CardioMinutes != nil {
		if err := checkFields(block.Type, cardioField); err != nil {
			return nil, err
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
func AddLogBlock(ctx context.Context, day clock.Day, in LogBlockInput) (models.WorkoutLogBlock, error) {
	kind, err := kindOf(in.Type)
	if err != nil {
		return models.WorkoutLogBlock{}, err
	}
	label, err := cleanLabel(in.Label)
	if err != nil {
		return models.WorkoutLogBlock{}, err
	}
	nb := workoutrepo.NewLogBlock{Type: in.Type, Label: label}
	if err := kind.cleanLog(in, &nb); err != nil {
		return models.WorkoutLogBlock{}, err
	}
	if len(in.MobilityItems) > 0 {
		if err := checkFields(in.Type, mobilityItemsField); err != nil {
			return models.WorkoutLogBlock{}, err
		}
	}
	logID, err := getOrCreateDayID(ctx, day)
	if err != nil {
		return models.WorkoutLogBlock{}, err
	}
	return workoutrepo.AddLogBlock(ctx, logID, nb)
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
		if err := checkFields(block.Type, exerciseSkipsField); err != nil {
			return models.WorkoutLogBlock{}, err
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
		if err := checkFields(block.Type, mobilityItemsField); err != nil {
			return models.WorkoutLogBlock{}, err
		}
		items, err := normalizeMobilityItems(*patch.MobilityItems)
		if err != nil {
			return models.WorkoutLogBlock{}, err
		}
		rp.MobilityItems = &items
	}
	return workoutrepo.UpdateLogBlock(ctx, block, rp, clock.Now())
}

// SetLogBlockMobility stores the ticked items of a mobility block; items it doesn't list are
// dropped.
func SetLogBlockMobility(ctx context.Context, blockID uint, checked []string) (models.WorkoutLogBlock, error) {
	block, err := workoutrepo.FindLogBlock(ctx, blockID)
	if err != nil {
		return models.WorkoutLogBlock{}, err
	}
	if block.Type != models.BlockTypeMobility {
		return models.WorkoutLogBlock{}, apierr.Invalidf("only a mobility block has items to tick")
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
		return nil, apierr.Invalidf("cardio is logged in a cardio block")
	}
	if minutes < 0 || minutes > maxCardioMinutes {
		return nil, apierr.Invalidf("cardio minutes must be between 0 and %d", maxCardioMinutes)
	}
	ctype := strings.TrimSpace(cardioType)
	if len([]rune(ctype)) > maxCardioType {
		return nil, apierr.Invalidf("cardio type is at most %d characters", maxCardioType)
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
		if kind, ok := blockKinds[b.Type]; ok {
			notDue = append(notDue, kind.fillView(&v, blockDay{
				plan: plan, logged: loggedIn[b.ID], cardio: cardioIn[b.ID], prevMax: pm, sessions: sessions,
			})...)
		}
		views = append(views, v)
	}
	return views, notDue
}

type prevMaxEntry struct{ previous, max *models.LoggedExercise }

// prevMax holds exercises' previous and best logs before day. Changing the day's plans doesn't
// change them, so views of the same day under different plans can share one.
type prevMax struct {
	ctx   context.Context
	day   clock.Day
	cache map[string]prevMaxEntry
}

func newPrevMax(ctx context.Context, day clock.Day) *prevMax {
	return &prevMax{ctx: ctx, day: day, cache: map[string]prevMaxEntry{}}
}

// load fetches the exercises not held yet together. It is best effort: after a failed lookup they
// have neither log, and Optional keeps it from aborting the request transaction.
func (p *prevMax) load(exercises ...string) {
	var missing []string
	for _, name := range exercises {
		if _, ok := p.cache[name]; !ok {
			p.cache[name] = prevMaxEntry{}
			missing = append(missing, name)
		}
	}
	if len(missing) == 0 {
		return
	}
	var history workoutrepo.ExerciseHistory
	err := database.Optional(p.ctx, func() (err error) {
		history, err = workoutrepo.LoadExerciseHistory(p.ctx, p.day, missing)
		return err
	})
	if err != nil {
		return
	}
	for _, name := range missing {
		// The API gives an exercise never logged before an empty previous and no max.
		previous := history.Previous[name]
		entry := prevMaxEntry{previous: &previous}
		if best, ok := history.Best[name]; ok {
			entry.max = &best
		}
		p.cache[name] = entry
	}
}

func (p *prevMax) get(exercise string) (*models.LoggedExercise, *models.LoggedExercise) {
	p.load(exercise)
	e := p.cache[exercise]
	return e.previous, e.max
}
