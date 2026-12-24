package engine

import (
	"fmt"
	"math"

	"be-simpletracker/internal/clock"
	"be-simpletracker/internal/core/progress/models"
)

const (
	// The weight change and goal-lift change are compared over the phase so far, capped at
	// CompositionMaxDays and needing at least CompositionMinDays. A lift's change is its best e1RM
	// in the window's last CompositionEdgeDays over its best in the first.
	CompositionMinDays  = 21
	CompositionMaxDays  = 42
	CompositionEdgeDays = 14
	// CompositionMinWeightLbs is the weight change below which the composition isn't read.
	CompositionMinWeightLbs = 1.0
	// StrengthHeldFrac and StrengthGainFrac are the lift changes that count as held on a cut and
	// rising on a gain. A cut is losing strength past its hold floor, or past StrengthHeldFrac when
	// the strength goal is to progress.
	StrengthHeldFrac = -0.02
	StrengthGainFrac = 0.02
	StrengthFlatFrac = 0.01
)

const (
	SignalStrengthDropping = "strength_dropping"
	SignalGainOutpacing    = "gain_outpacing_strength"
)

type composition struct {
	weeks       float64
	weightDelta float64
	liftChange  float64
	lifts       int
}

// composition compares the weight trend's change with the goal lifts' change over the phase so far,
// or nil when there isn't enough of either.
func (c *calc) composition(lifts []liftState) *composition {
	p := c.in.Phase
	if p == nil || p.Kind == "maintain" {
		return nil
	}
	from := c.ref.AddDays(-CompositionMaxDays + 1)
	if p.StartedOn.After(from) {
		from = p.StartedOn
	}
	end, ok := c.trend[c.ref]
	if !ok {
		return nil
	}
	var start *float64
	for d := from; !d.After(c.ref); d = d.AddDays(1) {
		if t, ok := c.trend[d]; ok && c.segment[d] == c.segment[c.ref] {
			start, from = &t, d
			break
		}
	}
	span := daysBetween(from, c.ref)
	if start == nil || span < CompositionMinDays {
		return nil
	}
	out := composition{weeks: float64(span) / 7, weightDelta: end - *start}
	var sum float64
	for _, l := range lifts {
		early := maxE1RM(between(l.sessions, from, from.AddDays(CompositionEdgeDays-1)))
		late := maxE1RM(between(l.sessions, c.ref.AddDays(-CompositionEdgeDays+1), c.ref))
		if early > 0 && late > 0 {
			sum += late/early - 1
			out.lifts++
		}
	}
	if out.lifts == 0 {
		return nil
	}
	out.liftChange = sum / float64(out.lifts)
	return &out
}

// lossLimit is the lift change at or below which a cut counts as costing strength.
func (c *calc) lossLimit() float64 {
	if f := c.holdFloor(); f > 0 {
		return f - 1
	}
	return StrengthHeldFrac
}

func between(s []sessionBest, from, to clock.Day) []sessionBest {
	var out []sessionBest
	for _, b := range s {
		if !b.date.Before(from) && !b.date.After(to) {
			out = append(out, b)
		}
	}
	return out
}

func (m composition) evidence() []string {
	return []string{
		fmt.Sprintf("Trend weight %+.1f lb over %.0f weeks", m.weightDelta, math.Round(m.weeks)),
		fmt.Sprintf("Goal lifts' e1RM %+.0f%% over the same weeks (%d %s)", m.liftChange*100, m.lifts, plural(m.lifts, "lift", "lifts")),
	}
}

func plural(n int, one, many string) string {
	if n == 1 {
		return one
	}
	return many
}

// compositionHighlight reads a cut losing weight with strength held, or a gain adding weight with
// lifts rising, as weight change of the kind the phase is after.
func compositionHighlight(kind string, m *composition) *Highlight {
	if m == nil {
		return nil
	}
	weeks := math.Round(m.weeks)
	switch {
	case kind == "cut" && m.weightDelta <= -CompositionMinWeightLbs && m.liftChange >= StrengthHeldFrac:
		return &Highlight{Kind: "composition", Text: fmt.Sprintf("Down %.1f lb in %.0f weeks with strength held: likely mostly fat", -m.weightDelta, weeks)}
	case kind == "gain" && m.weightDelta >= CompositionMinWeightLbs && m.liftChange >= StrengthGainFrac:
		return &Highlight{Kind: "composition", Text: fmt.Sprintf("Up %.1f lb in %.0f weeks with lifts up %.0f%%", m.weightDelta, weeks, m.liftChange*100)}
	}
	return nil
}

// compositionSignal flags a cut that is costing strength, suggesting a slower cut, or a gain adding
// weight without strength. The gain gets no suggestion: its rate is the user's choice, and flat lifts
// are as likely a training issue as a calorie one. The cut's is left out when the weight is off pace,
// since that signal's suggestion already moves calories.
func (c *calc) compositionSignal(s Summary, m *composition, offPace bool) *Signal {
	if m == nil {
		return nil
	}
	p := c.in.Phase
	var sig Signal
	switch {
	case p.Kind == "cut" && m.weightDelta <= -CompositionMinWeightLbs && m.liftChange <= c.lossLimit():
		sig = newSignal(SignalStrengthDropping, "Strength is dropping on the cut")
		sig.Evidence = append(sig.Evidence, m.evidence()...)
		d := s.Week.Diet
		if d.ProteinAvg != nil && d.ProteinTarget != nil && *d.ProteinAvg < *d.ProteinTarget {
			sig.Evidence = append(sig.Evidence, fmt.Sprintf("Protein averaged %s g against a %s g target", fmtInt(int(*d.ProteinAvg)), fmtInt(int(*d.ProteinTarget))))
		}
		if !offPace {
			sig.Actions = append(sig.Actions, Action{Kind: ActionCalories, Label: fmt.Sprintf("Add %d kcal", CalorieStepKcal),
				Params: map[string]any{"delta_kcal": CalorieStepKcal}, Reason: fmt.Sprintf("strength %+.0f%% on the cut", m.liftChange*100)})
		}
	case p.Kind == "gain" && c.strength() == models.StrengthProgress && m.weightDelta >= CompositionMinWeightLbs && m.liftChange < StrengthFlatFrac:
		sig = newSignal(SignalGainOutpacing, "Weight is rising faster than strength")
		sig.Evidence = append(sig.Evidence, m.evidence()...)
	default:
		return nil
	}
	return &sig
}
