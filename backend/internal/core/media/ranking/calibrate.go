package ranking

import (
	"math"
	"slices"
)

// Anchor is a score the user gave one ranked item, at that item's fitted log-strength and its
// uncertainty (SD).
type Anchor struct {
	Strength, SD, Score float64
}

const (
	// DefaultSlope is score points per unit of log-strength when no type has the anchors to
	// measure it: a clearly preferred item (about 1 apart) is 1.5 points higher.
	DefaultSlope = 1.5
	minSlope     = 0.3
	maxSlope     = 4.0
	// minSpread is how far apart (log-strength) two anchors must be to say anything about slope.
	minSpread = 0.3
	// taper is the log-strength over which scores beyond the outermost anchors flatten out: past
	// an edge anchor a score moves at most slope·taper further.
	taper    = 1.5
	MinScore = 1.0
	MaxScore = 10.0
)

// AnchorSlope is the least-squares slope of score on strength across a type's anchors, clamped to
// a positive range, and how far to trust it: the share of the anchors' strength spread that is
// not their own uncertainty (0..1). Anchors close together, or barely compared, give a slope
// mostly made of noise. ok is false with fewer than two anchors or no spread in their strengths.
func AnchorSlope(anchors []Anchor) (slope, reliability float64, ok bool) {
	if len(anchors) < 2 {
		return 0, 0, false
	}
	var mx, my float64
	for _, a := range anchors {
		mx += a.Strength
		my += a.Score
	}
	n := float64(len(anchors))
	mx, my = mx/n, my/n
	var sxx, sxy, noise, lo, hi float64 = 0, 0, 0, math.Inf(1), math.Inf(-1)
	for _, a := range anchors {
		sxx += (a.Strength - mx) * (a.Strength - mx)
		sxy += (a.Strength - mx) * (a.Score - my)
		noise += a.SD * a.SD * (n - 1) / n
		lo, hi = math.Min(lo, a.Strength), math.Max(hi, a.Strength)
	}
	if hi-lo < minSpread {
		return 0, 0, false
	}
	return math.Max(minSlope, math.Min(maxSlope, sxy/sxx)), sxx / (sxx + noise), true
}

// TypeSlope is one type's measured slope and its reliability (AnchorSlope), for PooledSlope.
type TypeSlope struct {
	Slope, Reliability float64
}

// PooledSlope averages the types' slopes, shrunk towards DefaultSlope: each type counts by its
// reliability, the default by 1, so unreliable slopes barely move it.
func PooledSlope(types []TypeSlope) float64 {
	sum, weight := DefaultSlope, 1.0
	for _, t := range types {
		sum += t.Slope * t.Reliability
		weight += t.Reliability
	}
	return sum / weight
}

// Scale maps log-strength to a 1-10 score: a monotone line through the anchors (their scores
// made non-decreasing in strength first, so contradicting anchors average out), extended past
// the outermost anchors with a slope that flattens with distance. Build it with NewScale.
type Scale struct {
	strengths, scores []float64
	slope             float64
}

// NewScale builds the scale for one type: its own slope (from its anchors) weighted by its
// reliability against pooled. ok is false without anchors.
func NewScale(anchors []Anchor, pooled float64) (Scale, bool) {
	if len(anchors) == 0 {
		return Scale{}, false
	}
	slope := pooled
	if own, reliability, ok := AnchorSlope(anchors); ok {
		slope = reliability*own + (1-reliability)*pooled
	}
	sorted := slices.Clone(anchors)
	slices.SortStableFunc(sorted, func(a, b Anchor) int {
		switch {
		case a.Strength < b.Strength:
			return -1
		case a.Strength > b.Strength:
			return 1
		}
		return 0
	})
	s := Scale{slope: slope}
	for _, a := range sorted {
		s.strengths = append(s.strengths, a.Strength)
		s.scores = append(s.scores, a.Score)
	}
	s.scores = isotonic(s.scores)
	return s, true
}

// isotonic is the non-decreasing sequence closest to ys in least squares (pool adjacent
// violators).
func isotonic(ys []float64) []float64 {
	type block struct {
		sum  float64
		size int
	}
	var blocks []block
	for _, y := range ys {
		blocks = append(blocks, block{y, 1})
		for len(blocks) > 1 {
			a, b := blocks[len(blocks)-2], blocks[len(blocks)-1]
			if a.sum/float64(a.size) <= b.sum/float64(b.size) {
				break
			}
			blocks = append(blocks[:len(blocks)-2], block{a.sum + b.sum, a.size + b.size})
		}
	}
	out := make([]float64, 0, len(ys))
	for _, b := range blocks {
		for range b.size {
			out = append(out, b.sum/float64(b.size))
		}
	}
	return out
}

// Score is the 1-10 score at log-strength theta, and its slope there (points per unit of
// log-strength, for turning a strength uncertainty into a score one).
func (s Scale) Score(theta float64) (score, slope float64) {
	n := len(s.strengths)
	lo, hi := s.strengths[0], s.strengths[n-1]
	switch {
	case theta <= lo:
		d := lo - theta
		score = s.scores[0] - s.slope*taper*(1-math.Exp(-d/taper))
		slope = s.slope * math.Exp(-d/taper)
	case theta >= hi:
		d := theta - hi
		score = s.scores[n-1] + s.slope*taper*(1-math.Exp(-d/taper))
		slope = s.slope * math.Exp(-d/taper)
	default:
		k, _ := slices.BinarySearch(s.strengths, theta)
		k = max(k, 1)
		x0, x1 := s.strengths[k-1], s.strengths[k]
		y0, y1 := s.scores[k-1], s.scores[k]
		if x1-x0 < 1e-9 {
			return (y0 + y1) / 2, 0
		}
		slope = (y1 - y0) / (x1 - x0)
		score = y0 + slope*(theta-x0)
	}
	if score <= MinScore || score >= MaxScore {
		return math.Max(MinScore, math.Min(MaxScore, score)), 0
	}
	return score, slope
}
