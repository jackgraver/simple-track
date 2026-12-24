package engine

import (
	"fmt"
	"math"
)

func newSignal(kind, title string) Signal {
	return Signal{Kind: kind, Title: title, Evidence: []string{}, Actions: []Action{}}
}

func (c *calc) signals(s Summary, lifts []liftState) []Signal {
	out := []Signal{}
	reached := c.targetReached(s)
	offPace := false
	if reached != nil {
		out = append(out, *reached)
	} else if sig := c.offPaceSignal(s); sig != nil {
		out = append(out, *sig)
		offPace = true
	}
	if sig := c.compositionSignal(s, c.composition(lifts), offPace); sig != nil {
		out = append(out, *sig)
	}
	out = append(out, c.stalledSignals(lifts)...)
	out = append(out, c.habitSignals(s)...)
	out = append(out, c.dietSignals(s)...)
	return out
}

func (c *calc) targetReached(s Summary) *Signal {
	p := c.in.Phase
	if p == nil || p.TargetWeightLbs == nil || s.Weight.TrendLbs == nil || s.Weight.LowConfidence {
		return nil
	}
	t, target := *s.Weight.TrendLbs, *p.TargetWeightLbs
	if !(p.Kind == "cut" && t <= target) && !(p.Kind == "gain" && t >= target) {
		return nil
	}
	sig := newSignal(SignalPhaseTargetReached, fmt.Sprintf("The %s target weight is reached", p.Kind))
	sig.Evidence = append(sig.Evidence, fmt.Sprintf("Trend weight %.1f lb against a %.1f lb target", t, target))
	reason := fmt.Sprintf("reached %s lb target", fmtWeight(target))
	sig.Actions = append(sig.Actions,
		Action{Kind: ActionEndPhase, Label: "End " + p.Kind, Params: map[string]any{}, Reason: reason},
		Action{Kind: ActionStartPhase, Label: "Start maintain", Params: map[string]any{"kind": "maintain"}, Reason: reason},
	)
	return &sig
}

func (c *calc) offPaceSignal(s Summary) *Signal {
	p := c.in.Phase
	if p == nil || s.Weight.RateLbsPerWeek == nil {
		return nil
	}
	prevStart := c.in.WeekStart.AddDays(-7)
	if p.StartedOn.After(prevStart) {
		return nil
	}
	cur := c.offPace(c.in.WeekStart, c.ref)
	prev := c.offPace(prevStart, c.in.WeekStart.AddDays(-1))
	if cur == 0 || cur != prev {
		return nil
	}
	rate := *s.Weight.RateLbsPerWeek
	prevRate := c.rateAt(prevStart, c.in.WeekStart.AddDays(-1)).rate
	sig := newSignal(SignalWeightOffPace, "Weight is off pace")
	sig.Evidence = append(sig.Evidence, fmt.Sprintf("Trend moved %+.2f lb this week and %+.2f lb the week before", rate, *prevRate))
	if b := s.Weight.Band; b != nil {
		sig.Evidence = append(sig.Evidence, fmt.Sprintf("Target %+.2f lb/wk, on pace is %+.2f to %+.2f", p.TargetRateLbs, b.Min, b.Max))
	}
	d := s.Week.Diet
	if d.Enough && d.KcalAvg != nil && d.KcalTarget != nil {
		sig.Evidence = append(sig.Evidence, fmt.Sprintf("Logged diet averaged %s kcal against a %s kcal target (%d complete days)",
			fmtInt(int(*d.KcalAvg)), fmtInt(int(*d.KcalTarget)), d.CompleteDays))
	}
	if d.Rating != nil {
		sig.Evidence = append(sig.Evidence, fmt.Sprintf("Diet rated %d/5", *d.Rating))
	}

	reason := fmt.Sprintf("weight %+.2f lb/wk vs %+.2f target, 2 wks", rate, p.TargetRateLbs)
	if math.Abs(rate) < FlatRateLbs && math.Abs(*prevRate) < FlatRateLbs {
		reason = "weight flat 2 wks"
	}
	delta := -CalorieStepKcal
	if cur < 0 {
		delta = CalorieStepKcal
	}
	if delta < 0 && d.Rating != nil && *d.Rating <= DietAdherenceMax {
		sig.Evidence = append(sig.Evidence, fmt.Sprintf("Calorie cut held back: diet rated %d/5, so adherence is the issue", *d.Rating))
	} else {
		label := fmt.Sprintf("Cut %d kcal", CalorieStepKcal)
		if delta > 0 {
			label = fmt.Sprintf("Add %d kcal", CalorieStepKcal)
		}
		sig.Actions = append(sig.Actions, Action{Kind: ActionCalories, Label: label, Params: map[string]any{"delta_kcal": delta}, Reason: reason})
	}
	w := s.Week
	stepsMet := w.StepsTarget != nil && w.StepsAvg != nil && w.StepsDaysLogged >= MinStepsDays && *w.StepsAvg >= float64(*w.StepsTarget)
	if delta < 0 && stepsMet {
		n := *w.StepsTarget + StepsStep
		sig.Actions = append(sig.Actions, Action{Kind: ActionStepsTarget, Label: "Raise steps to " + fmtInt(n),
			Params: map[string]any{"steps_per_day": n}, Reason: reason})
	}
	return &sig
}

func (c *calc) stalledSignals(lifts []liftState) []Signal {
	var out []Signal
	for _, l := range lifts {
		n := len(l.sessions)
		if !l.summary.Stalled {
			continue
		}
		last, before := l.sessions[n-1].e1rm, l.sessions[n-2].e1rm
		sig := newSignal(SignalLiftStalled, l.goal.ExerciseName+" has stalled")
		sig.Evidence = append(sig.Evidence,
			fmt.Sprintf("Last 2 sessions: e1RM %.0f (%s) and %.0f (%s)", before, l.sessions[n-2].date, last, l.sessions[n-1].date),
			fmt.Sprintf("Best before them: e1RM %.0f", l.stallPrior))
		if l.summary.PercentOfGoal != nil {
			sig.Evidence = append(sig.Evidence, fmt.Sprintf("%.0f%% of the %s×%d goal", *l.summary.PercentOfGoal, fmtWeight(l.goal.WeightLbs), l.goal.Reps))
		}
		out = append(out, sig)
	}
	return out
}

func (c *calc) habitSignals(s Summary) []Signal {
	var out []Signal
	w, rem := s.Week, c.remaining()

	if t := w.SessionsTarget; t != nil && *t > 0 && (c.closed && w.Sessions < *t || !c.closed && w.Sessions+rem < *t) {
		sig := newSignal(SignalSessionsBelow, "Fewer sessions than planned")
		sig.Evidence = append(sig.Evidence, fmt.Sprintf("%d of %d sessions this week", w.Sessions, *t))
		out = append(out, sig)
	}

	if t := w.StepsTarget; t != nil && *t > 0 && w.StepsAvg != nil {
		sum := *w.StepsAvg * float64(w.StepsDaysLogged)
		unreachable := (sum+float64(rem*MaxStepsPerDay))/float64(w.StepsDaysLogged+rem) < float64(*t)
		if c.closed && w.StepsDaysLogged >= MinStepsDays && *w.StepsAvg < float64(*t) || !c.closed && unreachable {
			sig := newSignal(SignalStepsBelow, "Steps are below target")
			sig.Evidence = append(sig.Evidence, fmt.Sprintf("Averaged %s steps a day against %s (%d days logged)",
				fmtInt(int(*w.StepsAvg)), fmtInt(*t), w.StepsDaysLogged))
			if lower := int(*w.StepsAvg/500) * 500; lower > 0 && lower < *t {
				sig.Actions = append(sig.Actions, Action{Kind: ActionStepsTarget, Label: "Lower steps to " + fmtInt(lower),
					Params: map[string]any{"steps_per_day": lower},
					Reason: fmt.Sprintf("steps averaged %s vs %s target", fmtInt(int(*w.StepsAvg)), fmtInt(*t))})
			}
			out = append(out, sig)
		}
	}

	if t := w.CardioTarget; t != nil && *t > 0 && (c.closed && w.CardioMinutes < *t || !c.closed && w.CardioMinutes+rem*MaxCardioPerDay < *t) {
		sig := newSignal(SignalCardioBelow, "Cardio is below target")
		sig.Evidence = append(sig.Evidence, fmt.Sprintf("%d of %d minutes this week", w.CardioMinutes, *t))
		if lower := w.CardioMinutes / 15 * 15; lower > 0 && lower < *t {
			sig.Actions = append(sig.Actions, Action{Kind: ActionCardioTarget, Label: fmt.Sprintf("Lower cardio to %d min", lower),
				Params: map[string]any{"minutes_per_week": lower},
				Reason: fmt.Sprintf("cardio %d min vs %d target", w.CardioMinutes, *t)})
		}
		out = append(out, sig)
	}
	return out
}

func (c *calc) dietSignals(s Summary) []Signal {
	var out []Signal
	d := s.Week.Diet
	if d.Rating != nil && *d.Rating <= DietAdherenceMax {
		sig := newSignal(SignalDietAdherence, "Diet adherence is the issue")
		sig.Evidence = append(sig.Evidence, fmt.Sprintf("Rated %d/5 this week", *d.Rating),
			"Calorie cuts are held back until adherence improves")
		if d.Enough && d.KcalAvg != nil && d.KcalTarget != nil {
			sig.Evidence = append(sig.Evidence, fmt.Sprintf("Logged diet averaged %s kcal against a %s kcal target (%d complete days)",
				fmtInt(int(*d.KcalAvg)), fmtInt(int(*d.KcalTarget)), d.CompleteDays))
		}
		out = append(out, sig)
	}
	if !d.Enough && d.KcalTarget != nil && (c.closed || d.CompleteDays+c.remaining() < MinCompleteDays) {
		sig := newSignal(SignalDietNotEnoughData, "Not enough diet data")
		sig.Evidence = append(sig.Evidence,
			fmt.Sprintf("%d of %d days reached %d%% of the calorie target", d.CompleteDays, d.DaysElapsed, int(CompleteDayFraction*100)),
			fmt.Sprintf("%d complete days are needed, so diet is left out of the suggestions", MinCompleteDays))
		out = append(out, sig)
	}
	return out
}
