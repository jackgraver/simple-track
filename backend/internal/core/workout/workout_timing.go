package workout

import (
	"context"
	"sort"
	"time"

	"be-simpletracker/internal/clock"
	workoutrepo "be-simpletracker/internal/core/workout/repository"
	"be-simpletracker/internal/userday"
)

const (
	// Sets saved outside [log date's midnight, + window) were logged after the
	// fact (e.g. backfilling a past day), so their timestamps mean nothing.
	timingSameDayWindow = 36 * time.Hour
	// A session whose median gap is below this was bulk-entered, not logged live.
	timingBulkEntryMedianGap = 15 * time.Second
	timingMinSetGap          = 5 * time.Second
	timingMaxSetGap          = 20 * time.Minute
	timingMaxTransitionGap   = 30 * time.Minute
	timingMaxWorkout         = 4 * time.Hour

	defaultTimingDays = 90
	maxTimingDays     = 730
)

type DurationStat struct {
	Count         int     `json:"count"`
	AvgSeconds    float64 `json:"avg_seconds"`
	MedianSeconds float64 `json:"median_seconds"`
}

type ExerciseTimingStat struct {
	ExerciseID  uint         `json:"exercise_id"`
	Name        string       `json:"name"`
	SetInterval DurationStat `json:"set_interval"`
	Transition  DurationStat `json:"transition"`
}

type WorkoutTimingStats struct {
	Days             int                  `json:"days"`
	Start            clock.Day            `json:"start"`
	Workout          DurationStat         `json:"workout"`
	SetInterval      DurationStat         `json:"set_interval"`
	Transition       DurationStat         `json:"transition"`
	Exercises        []ExerciseTimingStat `json:"exercises"`
	ExcludedWorkouts int                  `json:"excluded_workouts"`
}

type TimingQuery struct {
	Days    int
	PlanIDs []uint
	Before  *clock.Day
}

func GetWorkoutTimingStats(ctx context.Context, q TimingQuery) (WorkoutTimingStats, error) {
	days := q.Days
	if days <= 0 {
		days = defaultTimingDays
	}
	if days > maxTimingDays {
		days = maxTimingDays
	}
	zone, err := userday.Zone(ctx)
	if err != nil {
		return WorkoutTimingStats{}, err
	}
	var end clock.Day
	if q.Before != nil {
		end = *q.Before
	} else if end, err = userday.Today(ctx); err != nil {
		return WorkoutTimingStats{}, err
	}
	start := end.AddDays(-(days - 1))
	filter := workoutrepo.TimedSetsFilter{Start: start, Before: q.Before, PlanIDs: q.PlanIDs}
	rows, err := workoutrepo.TimedSets(ctx, filter)
	if err != nil {
		return WorkoutTimingStats{}, err
	}
	cardio, err := workoutrepo.TimedCardio(ctx, filter)
	if err != nil {
		return WorkoutTimingStats{}, err
	}
	stats := ComputeWorkoutTimingStats(zone, rows, cardio...)
	stats.Days = days
	stats.Start = start
	return stats, nil
}

type exerciseAccumulator struct {
	id          uint
	name        string
	setGaps     []time.Duration
	transitions []time.Duration
}

// ComputeWorkoutTimingStats reads log dates as days in zone, to tell sets logged live from backfilled ones.
func ComputeWorkoutTimingStats(zone *time.Location, rows []workoutrepo.TimedSetRow, cardio ...workoutrepo.TimedCardioRow) WorkoutTimingStats {
	cardioByWorkout := map[uint][]time.Time{}
	for _, c := range cardio {
		if inLogDay(c.CreatedAt, c.LogDate, zone) {
			cardioByWorkout[c.WorkoutLogID] = append(cardioByWorkout[c.WorkoutLogID], c.CreatedAt)
		}
	}

	var workouts, setGaps, transitions []time.Duration
	perExercise := map[uint]*exerciseAccumulator{}
	excluded := 0

	for _, session := range groupByWorkout(rows) {
		sets := sameDaySets(session, zone)
		if len(sets) < 2 {
			excluded++
			continue
		}
		sort.SliceStable(sets, func(i, j int) bool { return sets[i].SetCreatedAt.Before(sets[j].SetCreatedAt) })
		if medianDuration(consecutiveGaps(sets)) < timingBulkEntryMedianGap {
			excluded++
			continue
		}
		first, last := sets[0].SetCreatedAt, sets[len(sets)-1].SetCreatedAt
		for _, at := range cardioByWorkout[sets[0].WorkoutLogID] {
			if at.Before(first) {
				first = at
			}
			if at.After(last) {
				last = at
			}
		}
		duration := last.Sub(first)
		if duration > timingMaxWorkout {
			excluded++
			continue
		}
		workouts = append(workouts, duration)

		lastByLogged := map[uint]time.Time{}
		for i, s := range sets {
			acc := perExercise[s.ExerciseID]
			if acc == nil {
				acc = &exerciseAccumulator{id: s.ExerciseID, name: s.ExerciseName}
				perExercise[s.ExerciseID] = acc
			}
			if prev, ok := lastByLogged[s.LoggedExerciseID]; ok {
				gap := s.SetCreatedAt.Sub(prev)
				if gap >= timingMinSetGap && gap <= timingMaxSetGap {
					setGaps = append(setGaps, gap)
					acc.setGaps = append(acc.setGaps, gap)
				}
			} else if i > 0 {
				gap := s.SetCreatedAt.Sub(sets[i-1].SetCreatedAt)
				if gap >= timingMinSetGap && gap <= timingMaxTransitionGap {
					transitions = append(transitions, gap)
					acc.transitions = append(acc.transitions, gap)
				}
			}
			lastByLogged[s.LoggedExerciseID] = s.SetCreatedAt
		}
	}

	exercises := make([]ExerciseTimingStat, 0, len(perExercise))
	for _, acc := range perExercise {
		if len(acc.setGaps) == 0 && len(acc.transitions) == 0 {
			continue
		}
		exercises = append(exercises, ExerciseTimingStat{
			ExerciseID:  acc.id,
			Name:        acc.name,
			SetInterval: summarize(acc.setGaps),
			Transition:  summarize(acc.transitions),
		})
	}
	sort.Slice(exercises, func(i, j int) bool { return exercises[i].Name < exercises[j].Name })

	return WorkoutTimingStats{
		Workout:          summarize(workouts),
		SetInterval:      summarize(setGaps),
		Transition:       summarize(transitions),
		Exercises:        exercises,
		ExcludedWorkouts: excluded,
	}
}

func groupByWorkout(rows []workoutrepo.TimedSetRow) [][]workoutrepo.TimedSetRow {
	var out [][]workoutrepo.TimedSetRow
	index := map[uint]int{}
	for _, r := range rows {
		i, ok := index[r.WorkoutLogID]
		if !ok {
			i = len(out)
			index[r.WorkoutLogID] = i
			out = append(out, nil)
		}
		out[i] = append(out[i], r)
	}
	return out
}

func sameDaySets(session []workoutrepo.TimedSetRow, zone *time.Location) []workoutrepo.TimedSetRow {
	out := make([]workoutrepo.TimedSetRow, 0, len(session))
	for _, r := range session {
		if !inLogDay(r.SetCreatedAt, r.LogDate, zone) {
			continue
		}
		out = append(out, r)
	}
	return out
}

func consecutiveGaps(sets []workoutrepo.TimedSetRow) []time.Duration {
	gaps := make([]time.Duration, 0, len(sets))
	for i := 1; i < len(sets); i++ {
		gaps = append(gaps, sets[i].SetCreatedAt.Sub(sets[i-1].SetCreatedAt))
	}
	return gaps
}

func medianDuration(ds []time.Duration) time.Duration {
	if len(ds) == 0 {
		return 0
	}
	sorted := append([]time.Duration(nil), ds...)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i] < sorted[j] })
	mid := len(sorted) / 2
	if len(sorted)%2 == 1 {
		return sorted[mid]
	}
	return (sorted[mid-1] + sorted[mid]) / 2
}

func summarize(ds []time.Duration) DurationStat {
	if len(ds) == 0 {
		return DurationStat{}
	}
	var total time.Duration
	for _, d := range ds {
		total += d
	}
	return DurationStat{
		Count:         len(ds),
		AvgSeconds:    (total / time.Duration(len(ds))).Seconds(),
		MedianSeconds: medianDuration(ds).Seconds(),
	}
}

func inLogDay(at time.Time, logDate clock.Day, zone *time.Location) bool {
	y, m, d := logDate.Time().Date()
	start := time.Date(y, m, d, 0, 0, 0, 0, zone)
	return !at.Before(start) && at.Before(start.Add(timingSameDayWindow))
}
