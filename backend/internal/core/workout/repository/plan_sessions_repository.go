package workoutrepo

import (
	"context"
	"time"

	"be-simpletracker/internal/clock"
	"be-simpletracker/internal/database"
)

// PlanSessions is how many times a plan was trained before a day, and the latest of those days
// (zero when none).
type PlanSessions struct {
	Count  int
	LastOn clock.Day
}

// PlanSessionsBefore counts, per plan, the earlier days on which that plan was actually trained:
// one of its blocks on that day was marked done, had a mobility item checked, a set logged or
// cardio logged. A day only opened (opening one creates its log) or only skipped doesn't count.
func PlanSessionsBefore(ctx context.Context, planIDs []uint, day time.Time) (map[uint]PlanSessions, error) {
	out := make(map[uint]PlanSessions, len(planIDs))
	if len(planIDs) == 0 {
		return out, nil
	}
	uid, err := callerID(ctx)
	if err != nil {
		return nil, err
	}
	var rows []struct {
		PlanID   uint
		Sessions int
		LastOn   time.Time
	}
	err = database.From(ctx).Raw(`
SELECT pb.workout_plan_id AS plan_id, COUNT(DISTINCT b.workout_log_id) AS sessions, MAX(l.date) AS last_on
FROM workout_log_blocks b
JOIN workout_plan_blocks pb ON pb.id = b.plan_block_id
JOIN workout_logs l ON l.id = b.workout_log_id AND l.deleted_at IS NULL
WHERE b.user_id = ? AND pb.workout_plan_id IN ? AND l.date < ?
  AND (b.done_at IS NOT NULL
    OR (b.mobility_checked IS NOT NULL AND CAST(b.mobility_checked AS TEXT) NOT IN ('[]', 'null'))
    OR EXISTS (SELECT 1 FROM logged_exercises le
      JOIN logged_sets ls ON ls.logged_exercise_id = le.id AND ls.deleted_at IS NULL
      WHERE le.log_block_id = b.id AND le.deleted_at IS NULL)
    OR EXISTS (SELECT 1 FROM cardios c WHERE c.log_block_id = b.id AND c.deleted_at IS NULL))
GROUP BY pb.workout_plan_id`, uid, planIDs, day).Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	for _, r := range rows {
		out[r.PlanID] = PlanSessions{Count: r.Sessions, LastOn: clock.DayOf(r.LastOn.In(time.Local))}
	}
	return out, nil
}
