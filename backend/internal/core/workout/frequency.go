package workout

import (
	"context"
	"time"

	"be-simpletracker/internal/clock"
	"be-simpletracker/internal/core/workout/models"
	workoutrepo "be-simpletracker/internal/core/workout/repository"
)

// NotDueItem is a plan block or exercise the day leaves out because it only comes up every few
// sessions, weeks or months. BlockID is the plan block's id (the day has no visible block for it).
// NextIn counts sessions (every_unit session); NextOn is the first day of the period it next comes
// up in (week or month).
type NotDueItem struct {
	PlanID     uint                 `json:"plan_id"`
	BlockID    uint                 `json:"block_id,omitempty"`
	BlockType  models.BlockType     `json:"block_type,omitempty"`
	ExerciseID uint                 `json:"exercise_id,omitempty"`
	Name       string               `json:"name"`
	EveryUnit  models.FrequencyUnit `json:"every_unit"`
	NextIn     int                  `json:"next_in,omitempty"`
	NextOn     *clock.Day           `json:"next_on,omitempty"`
}

// planSessions is, per plan, which session of it the day is and when it was last trained before.
type planSessions struct {
	day    clock.Day
	byPlan map[uint]workoutrepo.PlanSessions
}

func sessionsForDay(ctx context.Context, plans []models.WorkoutPlan, day time.Time) (planSessions, error) {
	out := planSessions{day: clock.DayOf(day)}
	if !anyIntermittent(plans) {
		return out, nil
	}
	ids := make([]uint, 0, len(plans))
	for _, p := range plans {
		ids = append(ids, p.ID)
	}
	before, err := workoutrepo.PlanSessionsBefore(ctx, ids, day)
	if err != nil {
		return planSessions{}, err
	}
	out.byPlan = before
	return out, nil
}

func anyIntermittent(plans []models.WorkoutPlan) bool {
	for _, p := range plans {
		for _, b := range p.Blocks {
			if !b.Frequency.Always() {
				return true
			}
		}
		for _, e := range p.Exercises {
			if e.Frequency != nil && !e.Frequency.Always() {
				return true
			}
		}
	}
	return false
}

// notDue reports whether an item with frequency f is left out of the day's session of the plan,
// and if so when it next comes up.
func (s planSessions) notDue(planID uint, f models.Frequency) (NotDueItem, bool) {
	if f.Always() || s.byPlan == nil {
		return NotDueItem{}, false
	}
	past := s.byPlan[planID]
	unit := f.Unit()
	if unit == models.UnitSession {
		next := f.SessionsUntilDue(past.Count + 1)
		return NotDueItem{PlanID: planID, EveryUnit: unit, NextIn: next}, next > 0
	}
	p := periodOf(s.day, unit)
	next := f.PeriodsUntilDue(p)
	if next == 0 && !past.LastOn.IsZero() && periodOf(past.LastOn, unit) == p {
		next = max(f.EveryN, 1)
	}
	if next == 0 {
		return NotDueItem{}, false
	}
	on := periodStart(p+next, unit)
	return NotDueItem{PlanID: planID, EveryUnit: unit, NextOn: &on}, true
}

func (s planSessions) exerciseNotDue(planID uint, e models.Exercise) (NotDueItem, bool) {
	if e.Frequency == nil {
		return NotDueItem{}, false
	}
	return s.notDue(planID, *e.Frequency)
}

// epochSunday starts week 0; month 0 is January of year 0.
var epochSunday = clock.DayOf(time.Date(1970, time.January, 4, 0, 0, 0, 0, time.UTC))

func periodOf(d clock.Day, unit models.FrequencyUnit) int {
	if unit == models.UnitMonth {
		y, m, _ := d.Time().Date()
		return y*12 + int(m) - 1
	}
	return weekStart(d).DaysSince(epochSunday) / 7
}

func periodStart(p int, unit models.FrequencyUnit) clock.Day {
	if unit == models.UnitMonth {
		return clock.DayOf(time.Date(p/12, time.Month(p%12+1), 1, 0, 0, 0, 0, time.UTC))
	}
	return epochSunday.AddDays(7 * p)
}

// PlanSessionInfo is what the routine editor needs to say when a repeating item next comes up:
// which session of the plan the next one is, and the last day it was trained. A session already
// trained on date counts as past, so "next" is the one after it.
type PlanSessionInfo struct {
	NextSession int        `json:"next_session"`
	LastOn      *clock.Day `json:"last_on"`
}

// Only the caller's sessions count, so a plan that isn't theirs (or was just deleted) reads as never
// trained rather than failing: the editor asks again right after a routine is deleted.
func PlanSessionsAsOf(ctx context.Context, planID uint, date clock.Day) (PlanSessionInfo, error) {
	y, m, d := date.Time().Date()
	before, err := workoutrepo.PlanSessionsBefore(ctx, []uint{planID}, time.Date(y, m, d+1, 0, 0, 0, 0, time.Local))
	if err != nil {
		return PlanSessionInfo{}, err
	}
	past := before[planID]
	info := PlanSessionInfo{NextSession: past.Count + 1}
	if !past.LastOn.IsZero() {
		info.LastOn = &past.LastOn
	}
	return info, nil
}
