package engine

import (
	"math"

	"be-simpletracker/internal/core/progress/models"
)

type rateInfo struct {
	trend    *float64
	rate     *float64
	weighIns int
	low      bool
}

// rateAt is the trend on ref and how far it moved over the 7 days before (unless the trend restarted
// in between), with the weigh-ins from start (the week's first day) to ref.
func (c *calc) rateAt(start, ref models.Day) rateInfo {
	var r rateInfo
	for d := start; !d.After(ref); d = d.AddDays(1) {
		if f := c.days[d]; f != nil && f.WeightLbs != nil {
			r.weighIns++
		}
	}
	r.low = r.weighIns < MinWeighIns
	if t, ok := c.trend[ref]; ok {
		r.trend = &t
		if prev, ok := c.trend[ref.AddDays(-7)]; ok && c.segment[ref.AddDays(-7)] == c.segment[ref] {
			r.rate = ptr(t - prev)
		}
	}
	return r
}

// band is the rate range that is on pace for the phase, or nil with no phase.
func (c *calc) band() *RateBand {
	p := c.in.Phase
	if p == nil {
		return nil
	}
	if p.Kind == "maintain" {
		return &RateBand{Min: -MaintainBandLbs, Max: MaintainBandLbs}
	}
	tol := math.Max(MinRateBandLbs, RateBandFraction*math.Abs(p.TargetRateLbs))
	return &RateBand{Min: p.TargetRateLbs - tol, Max: p.TargetRateLbs + tol}
}

// position is -1 below the band, 0 inside it, +1 above it.
func position(b *RateBand, rate float64) int {
	switch {
	case rate < b.Min-1e-9:
		return -1
	case rate > b.Max+1e-9:
		return 1
	}
	return 0
}

func (c *calc) weight() WeightSummary {
	w := WeightSummary{Series: []WeightPoint{}}
	cur := c.rateAt(c.in.WeekStart, c.ref)
	w.WeighIns = cur.weighIns
	w.LowConfidence = cur.low
	if cur.trend != nil {
		w.TrendLbs = ptrR(*cur.trend, r2)
	}
	if cur.rate != nil {
		w.RateLbsPerWeek = ptrR(*cur.rate, r2)
	}
	if b := c.band(); b != nil {
		w.Band = &RateBand{Min: r2(b.Min), Max: r2(b.Max)}
		if cur.rate != nil && !w.LowConfidence {
			w.OnPace = ptr(position(b, *cur.rate) == 0)
		}
	}
	w.FinishEstimate = c.finishEstimate(cur, w.LowConfidence)
	start := c.ref.AddDays(-WeightSeriesWeeks*7 + 1)
	for _, d := range c.lastDays {
		if d.Before(start) {
			continue
		}
		p := WeightPoint{Date: d}
		if f := c.days[d]; f.WeightLbs != nil {
			p.Weight = ptrR(*f.WeightLbs, r2)
		}
		if t, ok := c.trend[d]; ok {
			p.Trend = ptrR(t, r2)
		}
		w.Series = append(w.Series, p)
	}
	return w
}

func (c *calc) finishEstimate(r rateInfo, low bool) *models.Day {
	p := c.in.Phase
	if p == nil || p.TargetWeightLbs == nil || r.trend == nil || r.rate == nil || low {
		return nil
	}
	gap := *p.TargetWeightLbs - *r.trend
	if gap == 0 || *r.rate == 0 || (gap > 0) != (*r.rate > 0) {
		return nil
	}
	days := int(math.Ceil(gap / *r.rate * 7))
	if days > MaxFinishDays {
		return nil
	}
	d := c.ref.AddDays(days)
	return &d
}

// offPace is the direction (-1 or +1) the weekly rate is outside the band for the week ending on
// ref, or 0 when it is inside, unknown or too thinly measured.
func (c *calc) offPace(start, ref models.Day) int {
	b := c.band()
	r := c.rateAt(start, ref)
	if b == nil || r.rate == nil || r.low {
		return 0
	}
	return position(b, *r.rate)
}
