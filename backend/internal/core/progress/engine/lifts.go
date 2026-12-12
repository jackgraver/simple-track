package engine

import "be-simpletracker/internal/clock"

type sessionBest struct {
	date clock.Day
	e1rm float64
}

type liftState struct {
	goal       Goal
	summary    LiftSummary
	sessions   []sessionBest
	rising     bool
	stallPrior float64
}

func (c *calc) lift(g Goal) liftState {
	goalE1 := E1RM(g.WeightLbs, g.Reps)
	s := LiftSummary{
		GoalID: g.ID, ExerciseID: g.ExerciseID, ExerciseName: g.ExerciseName,
		GoalWeight: g.WeightLbs, GoalReps: g.Reps, GoalE1RM: r1(goalE1), Series: []LiftPoint{},
	}
	st := liftState{goal: g}
	windowStart := c.ref.AddDays(-BestWindowDays + 1)
	var best *BestSet
	for _, sess := range sortedByDate(c.in.Facts.Lifts) {
		if sess.ExerciseID != g.ExerciseID || sess.Date.After(c.ref) {
			continue
		}
		top := 0.0
		for _, set := range sess.Sets {
			if set.Reps >= g.Reps && set.WeightLbs >= g.WeightLbs && !s.Achieved && !sess.Date.Before(g.SetOn) {
				s.Achieved = true
				on := sess.Date
				s.AchievedOn = &on
			}
			if set.Reps < 1 || set.Reps > MaxLiftReps || set.WeightLbs <= 0 {
				continue
			}
			e := E1RM(set.WeightLbs, set.Reps)
			if e > top {
				top = e
			}
			if !sess.Date.Before(windowStart) && (best == nil || e >= best.E1RM) {
				best = &BestSet{Weight: set.WeightLbs, Reps: set.Reps, E1RM: e, Date: sess.Date}
			}
		}
		if top > 0 {
			st.sessions = append(st.sessions, sessionBest{sess.Date, top})
		}
		if !sess.Date.Before(c.in.WeekStart) {
			s.TrainedThisWeek = true
		}
	}
	if best != nil {
		best.E1RM = r1(best.E1RM)
		s.Best = best
		s.PercentOfGoal = ptrR(best.E1RM/goalE1*100, r1)
		s.BodyweightRatio = ratio(best.E1RM, c.trendOn(c.ref))
	}
	seriesStart := c.ref.AddDays(-LiftSeriesWeeks * 7)
	for _, b := range st.sessions {
		if !b.date.Before(seriesStart) {
			s.Series = append(s.Series, LiftPoint{Date: b.date, E1RM: r1(b.e1rm), Percent: r1(b.e1rm / goalE1 * 100),
				BodyweightRatio: ratio(b.e1rm, c.trendOn(b.date))})
		}
	}
	n := len(st.sessions)
	recent := n > 0 && daysBetween(st.sessions[n-1].date, c.ref) < StallRecencyDays
	if n >= 2 {
		st.rising = recent && st.sessions[n-1].e1rm > maxE1RM(st.sessions[:n-1])+1e-9
	}
	if n >= StallMinSessions && recent && !s.Achieved {
		if prior := maxE1RM(sessionsSince(st.sessions[:n-2], c.stallBarFrom(st.sessions[n-2].date))); prior > 0 {
			s.Stalled = st.sessions[n-2].e1rm <= prior+1e-9 && st.sessions[n-1].e1rm <= prior+1e-9 && !climbing(st.sessions)
			st.stallPrior = prior
		}
		if s.Stalled && c.in.Phase != nil && c.in.Phase.Kind == "cut" && st.sessions[n-1].e1rm >= st.stallPrior*CutStrengthLossFrac {
			s.Stalled, s.Holding = false, true
		}
	}
	st.summary = s
	c.trajectory(&st, goalE1)
	return st
}

// stallBarFrom is the first day whose sessions set the bar a stall is measured against: the last 12
// weeks, but in a gain or maintain phase nothing from before it started, since a lift being rebuilt
// after a cut is not stalled for falling short of what it was before the cut.
func (c *calc) stallBarFrom(before clock.Day) clock.Day {
	from := before.AddDays(-StallLookbackDays)
	if p := c.in.Phase; p != nil && p.Kind != "cut" && p.StartedOn.After(from) {
		return p.StartedOn
	}
	return from
}

// climbing reports whether the last session beat each of the StallClimbSessions before it: a lift
// working back up to an older best is progressing, not stalled.
func climbing(s []sessionBest) bool {
	n := len(s)
	from := max(0, n-1-StallClimbSessions)
	return s[n-1].e1rm > maxE1RM(s[from:n-1])+1e-9
}

func sessionsSince(s []sessionBest, from clock.Day) []sessionBest {
	for i, b := range s {
		if !b.date.Before(from) {
			return s[i:]
		}
	}
	return nil
}

func maxE1RM(s []sessionBest) float64 {
	m := 0.0
	for _, b := range s {
		if b.e1rm > m {
			m = b.e1rm
		}
	}
	return m
}
