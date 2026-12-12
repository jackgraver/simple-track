package workout

import (
	"context"
	"time"

	"be-simpletracker/internal/core/workout/models"
	workoutrepo "be-simpletracker/internal/core/workout/repository"
)

// NotDueItem is a plan block or exercise the day leaves out because it only comes up every few
// sessions. BlockID is the plan block's id (the day has no visible block for it).
type NotDueItem struct {
	PlanID     uint             `json:"plan_id"`
	BlockID    uint             `json:"block_id,omitempty"`
	BlockType  models.BlockType `json:"block_type,omitempty"`
	ExerciseID uint             `json:"exercise_id,omitempty"`
	Name       string           `json:"name"`
	NextIn     int              `json:"next_in"`
}

// planSessions maps each of the day's plans to which session of it the day is (1-based).
type planSessions map[uint]int

func sessionsForDay(ctx context.Context, plans []models.WorkoutPlan, day time.Time) (planSessions, error) {
	if !anyIntermittent(plans) {
		return planSessions{}, nil
	}
	ids := make([]uint, 0, len(plans))
	for _, p := range plans {
		ids = append(ids, p.ID)
	}
	before, err := workoutrepo.PlanSessionsBefore(ctx, ids, day)
	if err != nil {
		return nil, err
	}
	out := make(planSessions, len(plans))
	for _, id := range ids {
		out[id] = before[id] + 1
	}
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

// nextIn is 0 when an item with frequency f is due on the day's session of the plan, else how many
// sessions until it is.
func (s planSessions) nextIn(planID uint, f models.Frequency) int {
	session, ok := s[planID]
	if !ok {
		return 0
	}
	return f.SessionsUntilDue(session)
}

func (s planSessions) exerciseNextIn(planID uint, e models.Exercise) int {
	if e.Frequency == nil {
		return 0
	}
	return s.nextIn(planID, *e.Frequency)
}
