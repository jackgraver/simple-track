package engine

import (
	"math"

	"be-simpletracker/internal/clock"
	"be-simpletracker/internal/core/progress/models"
)

const (
	// TrajectoryDays is the window of sessions a lift's e1RM trend is fitted over. It needs
	// TrajectoryMinSessions sessions spanning at least TrajectoryMinSpanDays.
	TrajectoryDays        = 56
	TrajectoryMinSessions = 4
	TrajectoryMinSpanDays = 14
)

// slope is the least-squares fit of e1RM against day: its rise per day and its value on ref.
func slope(s []sessionBest, ref clock.Day) (perDay, atRef float64) {
	n := float64(len(s))
	var sx, sy, sxx, sxy float64
	for _, b := range s {
		x := float64(-daysBetween(b.date, ref))
		sx += x
		sy += b.e1rm
		sxx += x * x
		sxy += x * b.e1rm
	}
	den := n*sxx - sx*sx
	if den == 0 {
		return 0, sy / n
	}
	perDay = (n*sxy - sx*sy) / den
	return perDay, (sy - perDay*sx) / n
}

// trajectory sets the lift's weekly e1RM trend and, when the goal isn't met and the strength goal is
// to progress, the day that trend reaches the goal.
func (c *calc) trajectory(st *liftState, goalE1 float64) {
	recent := sessionsSince(st.sessions, c.ref.AddDays(-TrajectoryDays+1))
	n := len(recent)
	if n < TrajectoryMinSessions || daysBetween(recent[0].date, recent[n-1].date) < TrajectoryMinSpanDays ||
		daysBetween(recent[n-1].date, c.ref) >= StallRecencyDays {
		return
	}
	perDay, atRef := slope(recent, c.ref)
	s := &st.summary
	s.E1RMPerWeek = ptrR(perDay*7, r1)
	if s.Achieved || perDay <= 0 || c.strength() != models.StrengthProgress {
		return
	}
	days := max(0, int(math.Ceil((goalE1-atRef)/perDay)))
	if days > MaxFinishDays {
		return
	}
	s.ProjectedOn = ptr(c.ref.AddDays(days))
}

// trendOn is the weight trend on d, if there is one.
func (c *calc) trendOn(d clock.Day) *float64 {
	if t, ok := c.trend[d]; ok {
		return &t
	}
	return nil
}

func ratio(e1rm float64, bw *float64) *float64 {
	if bw == nil || *bw <= 0 {
		return nil
	}
	return ptrR(e1rm / *bw, r2)
}
