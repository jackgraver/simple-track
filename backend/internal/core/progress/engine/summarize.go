package engine

import (
	"be-simpletracker/internal/clock"
	"be-simpletracker/internal/core/progress/models"
	"fmt"
	"math"
	"sort"
)

const (
	// TrendAlpha is the weight given to each new weigh-in in the smoothed weight trend.
	TrendAlpha = 0.2
	// MinWeighIns is the weigh-ins a week needs for its rate to be trusted.
	MinWeighIns = 3
	// TrendGapDays is the longest break between weigh-ins the trend smooths over. After a longer one
	// the trend restarts from the next weigh-in, and no rate is measured across the break.
	TrendGapDays = 7

	// RateBandFraction and MinRateBandLbs set the on-pace band around a cut or gain's target rate:
	// the larger of that fraction of the target and the minimum, either side. MaintainBandLbs is the
	// flat band around zero for a maintain phase.
	RateBandFraction = 0.5
	MinRateBandLbs   = 0.25
	MaintainBandLbs  = 0.25
	// FlatRateLbs is the rate below which weight is described as flat.
	FlatRateLbs = 0.15

	MaxLiftReps        = 12
	BestWindowDays     = 28
	StallMinSessions   = 3
	StallRecencyDays   = 28
	StallLookbackDays  = 84
	StallClimbSessions = 3
	// HoldStrengthFrac and AcceptLossStrengthFrac are the share of its recent best a stalled lift may
	// fall to and still count as holding, for a hold and an accept_loss strength goal.
	HoldStrengthFrac       = 0.95
	AcceptLossStrengthFrac = 0.90
	LiftSeriesWeeks        = 26

	CompleteDayFraction = 0.6
	MinCompleteDays     = 4
	DietAdherenceMax    = 2

	WeightSeriesWeeks = 8
	MaxFinishDays     = 730

	CalorieStepKcal = 150
	StepsStep       = 1000
	CardioStepMins  = 30
	MaxStepsPerDay  = 25000
	MaxCardioPerDay = 120
	MinStepsDays    = 3
)

// Summarize computes the summary of the gym week in.WeekStart as of in.Today. Nothing after the
// week's last day (or today, if the week is still running) is looked at, so a closed week summarises
// the same whenever it is computed.
func Summarize(in Input) Summary {
	c := newCalc(in)
	s := Summary{
		WeekStart:     in.WeekStart,
		WeekEnd:       c.weekEnd,
		EngineVersion: EngineVersion,
		Phase:         c.phaseInfo(),
		Lifts:         []LiftSummary{},
		Highlights:    []Highlight{},
		Signals:       []Signal{},
	}
	s.Weight = c.weight()
	s.Week = c.week()
	var lifts []liftState
	for _, g := range in.Goals {
		l := c.lift(g)
		lifts = append(lifts, l)
		s.Lifts = append(s.Lifts, l.summary)
	}
	s.Highlights = c.highlights(s, lifts)
	s.Signals = c.signals(s, lifts)
	return s
}

type calc struct {
	in       Input
	weekEnd  clock.Day
	ref      clock.Day
	closed   bool
	days     map[clock.Day]*DailyFacts
	trend    map[clock.Day]float64
	segment  map[clock.Day]clock.Day
	lastDays []clock.Day
}

func newCalc(in Input) *calc {
	c := &calc{in: in, weekEnd: in.WeekStart.AddDays(6), days: map[clock.Day]*DailyFacts{}, trend: map[clock.Day]float64{}, segment: map[clock.Day]clock.Day{}}
	c.closed = in.Today.After(c.weekEnd)
	c.ref = in.Today
	if c.closed {
		c.ref = c.weekEnd
	}
	facts := in.Facts.Days
	var cur *float64
	var lastWeighIn, segment clock.Day
	for i := range facts {
		d := &facts[i]
		if d.Date.After(c.ref) {
			break
		}
		c.days[d.Date] = d
		c.lastDays = append(c.lastDays, d.Date)
		if d.WeightLbs != nil {
			if cur == nil || daysBetween(lastWeighIn, d.Date) > TrendGapDays {
				v := *d.WeightLbs
				cur = &v
				segment = d.Date
			} else {
				v := *cur + TrendAlpha*(*d.WeightLbs-*cur)
				cur = &v
			}
			lastWeighIn = d.Date
		}
		if cur != nil {
			c.trend[d.Date] = *cur
			c.segment[d.Date] = segment
		}
	}
	return c
}

func daysBetween(a, b clock.Day) int { return int(math.Round(b.Time().Sub(a.Time()).Hours() / 24)) }

func r1(x float64) float64 { return math.Round(x*10) / 10 }
func r2(x float64) float64 { return math.Round(x*100) / 100 }

func ptr[T any](v T) *T { return &v }

func ptrR(v float64, round func(float64) float64) *float64 { return ptr(round(v)) }

// remaining is the days of the week that can still add to a total, today included.
func (c *calc) remaining() int {
	switch {
	case c.closed:
		return 0
	case c.in.Today.Before(c.in.WeekStart):
		return 7
	}
	return daysBetween(c.in.Today, c.weekEnd) + 1
}

func (c *calc) weekDays() []*DailyFacts {
	var out []*DailyFacts
	for d := c.in.WeekStart; !d.After(c.ref); d = d.AddDays(1) {
		if f := c.days[d]; f != nil {
			out = append(out, f)
		} else {
			out = append(out, &DailyFacts{Date: d})
		}
	}
	return out
}

func (c *calc) phaseInfo() *PhaseInfo {
	p := c.in.Phase
	if p == nil {
		return nil
	}
	back := (int(p.StartedOn.Weekday()) - int(c.in.WeekStart.Weekday()) + 7) % 7
	n := daysBetween(p.StartedOn.AddDays(-back), c.in.WeekStart)/7 + 1
	if n < 1 {
		n = 1
	}
	return &PhaseInfo{Kind: p.Kind, StartedOn: p.StartedOn, WeekNumber: n, TargetRateLbs: p.TargetRateLbs, TargetWeightLbs: p.TargetWeightLbs, StrengthGoal: p.Strength()}
}

// strength is the phase's strength goal; with no phase lifts are expected to progress.
func (c *calc) strength() string {
	if c.in.Phase == nil {
		return models.StrengthProgress
	}
	return c.in.Phase.Strength()
}

// holdFloor is the share of its recent best a stalled lift may fall to and count as holding, or 0
// when the strength goal is to progress and a stall is a stall.
func (c *calc) holdFloor() float64 {
	switch c.strength() {
	case models.StrengthAcceptLoss:
		return AcceptLossStrengthFrac
	case models.StrengthHold:
		return HoldStrengthFrac
	}
	return 0
}

func epley(weight float64, reps int) float64 {
	if reps <= 1 {
		return weight
	}
	return weight * (1 + float64(reps)/30)
}

// E1RM is the Epley estimate of a one-rep max: w*(1+r/30), and w itself for a single.
func E1RM(weight float64, reps int) float64 { return epley(weight, reps) }

func sortedByDate(s []LiftSession) []LiftSession {
	out := append([]LiftSession(nil), s...)
	sort.SliceStable(out, func(i, j int) bool { return out[i].Date.Before(out[j].Date) })
	return out
}

func fmtInt(n int) string {
	neg := n < 0
	if neg {
		n = -n
	}
	s := fmt.Sprint(n)
	for i := len(s) - 3; i > 0; i -= 3 {
		s = s[:i] + "," + s[i:]
	}
	if neg {
		s = "-" + s
	}
	return s
}
