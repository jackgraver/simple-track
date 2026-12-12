package engine

import (
	"fmt"
	"math"
	"strings"
)

func (c *calc) highlights(s Summary, lifts []liftState) []Highlight {
	out := []Highlight{}
	add := func(kind, format string, args ...any) {
		out = append(out, Highlight{Kind: kind, Text: fmt.Sprintf(format, args...)})
	}
	if s.Weight.OnPace != nil && *s.Weight.OnPace {
		add("weight", "Weight: on pace")
	}
	var rising, holding []string
	trained := 0
	for _, l := range lifts {
		if l.rising {
			rising = append(rising, l.goal.ExerciseName)
		}
		if l.summary.Holding {
			holding = append(holding, l.goal.ExerciseName)
		}
		if l.summary.TrainedThisWeek {
			trained++
		}
		if l.summary.AchievedOn != nil && !l.summary.AchievedOn.Before(c.in.WeekStart) {
			add("goal_reached", "Goal reached: %s %s×%d", l.goal.ExerciseName, fmtWeight(l.goal.WeightLbs), l.goal.Reps)
		}
	}
	if len(rising) > 0 {
		add("lifts", "Lifts: on the up (%s)", strings.Join(rising, ", "))
	}
	if len(holding) > 0 {
		add("lifts_holding", "Strength held on the cut (%s)", strings.Join(holding, ", "))
	}
	if c.in.Phase != nil {
		if h := compositionHighlight(c.in.Phase.Kind, c.composition(lifts)); h != nil {
			out = append(out, *h)
		}
	}
	if len(lifts) > 0 && trained == len(lifts) {
		add("lifts_trained", "%d/%d goal lifts trained", trained, len(lifts))
	}
	w := s.Week
	if w.SessionsTarget != nil && *w.SessionsTarget > 0 && w.Sessions >= *w.SessionsTarget {
		add("sessions", "Sessions: %d/%d done", w.Sessions, *w.SessionsTarget)
	}
	if w.StepsTarget != nil && w.StepsAvg != nil && *w.StepsTarget > 0 && *w.StepsAvg >= float64(*w.StepsTarget) {
		over := int(math.Round((*w.StepsAvg-float64(*w.StepsTarget))/100) * 100)
		if over > 0 {
			add("steps", "Steps: over by %s", fmtInt(over))
		} else {
			add("steps", "Steps: on target")
		}
	}
	if w.CardioTarget != nil && *w.CardioTarget > 0 && w.CardioMinutes >= *w.CardioTarget {
		add("cardio", "Cardio: target hit (%d min)", w.CardioMinutes)
	}
	d := w.Diet
	if d.Rating != nil && *d.Rating >= 4 {
		add("diet", "Diet: rated %d/5", *d.Rating)
	} else if d.Enough && d.CompleteDays == d.DaysElapsed {
		add("diet", "Diet: logged all %d days", d.DaysElapsed)
	}
	return out
}

func fmtWeight(w float64) string {
	if w == math.Trunc(w) {
		return fmt.Sprint(int(w))
	}
	return fmt.Sprintf("%.1f", w)
}
