package workout

import (
	"context"
	"slices"

	"be-simpletracker/internal/clock"
	"be-simpletracker/internal/core/auth"
	"be-simpletracker/internal/core/workout/models"
	workoutrepo "be-simpletracker/internal/core/workout/repository"
	"be-simpletracker/internal/sharing"
	"be-simpletracker/internal/userday"
)

// followSchedule runs change (an edit to what's due when) and moves the days already opened, from
// daysAhead days after today on, to the routines now due. A day is left alone once anything is
// logged or edited in it, or when its routines weren't the scheduled ones (picked for that day).
func followSchedule(ctx context.Context, daysAhead int, change func() error) error {
	// Someone who may edit the routines but not the log can't write the owner's days.
	if !auth.Can(ctx, sharing.Gym, sharing.Write) {
		return change()
	}
	today, err := userday.Today(ctx)
	if err != nil {
		return err
	}
	following, err := logsOnSchedule(ctx, today.AddDays(daysAhead))
	if err != nil {
		return err
	}
	if err := change(); err != nil || len(following) == 0 {
		return err
	}
	plans, err := activeProgramPlans(ctx)
	if err != nil {
		return err
	}
	for _, l := range following {
		due := duePlanIDs(plans, l.log.Date)
		if slices.Equal(due, l.planIDs) {
			continue
		}
		started, err := workoutrepo.LogStarted(ctx, l.log.ID)
		if err != nil {
			return err
		}
		if started {
			continue
		}
		if err := workoutrepo.SetLogPlans(ctx, l.log.ID, due); err != nil {
			return err
		}
	}
	return nil
}

type scheduledLog struct {
	log     models.WorkoutLog
	planIDs []uint
}

func logsOnSchedule(ctx context.Context, from clock.Day) ([]scheduledLog, error) {
	logs, err := workoutrepo.LogsFrom(ctx, from)
	if err != nil || len(logs) == 0 {
		return nil, err
	}
	plans, err := activeProgramPlans(ctx)
	if err != nil {
		return nil, err
	}
	var out []scheduledLog
	for _, log := range logs {
		ids, err := workoutrepo.LogPlanIDs(ctx, log)
		if err != nil {
			return nil, err
		}
		if slices.Equal(ids, duePlanIDs(plans, log.Date)) {
			out = append(out, scheduledLog{log, ids})
		}
	}
	return out, nil
}

func duePlanIDs(plans []models.WorkoutPlan, day clock.Day) []uint {
	ids := []uint{}
	for _, p := range duePlansInOrder(plans, day) {
		ids = append(ids, p.ID)
	}
	return ids
}
