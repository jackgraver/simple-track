package ranking

import (
	"math"
	"testing"
)

func near(a, b float64) bool { return math.Abs(a-b) < 1e-6 }

func TestScale_passesThroughAnchorsAndInterpolates(t *testing.T) {
	s, ok := NewScale([]Anchor{{Strength: 1, Score: 9}, {Strength: -1, Score: 5}}, DefaultSlope)
	if !ok {
		t.Fatal("no scale")
	}
	for _, c := range []struct{ theta, want float64 }{{1, 9}, {-1, 5}, {0, 7}} {
		if got, _ := s.Score(c.theta); !near(got, c.want) {
			t.Errorf("Score(%v) = %v, want %v", c.theta, got, c.want)
		}
	}
}

func TestScale_tapersPastTheEdges(t *testing.T) {
	s, _ := NewScale([]Anchor{{Strength: 0, Score: 7}}, DefaultSlope)
	far, slope := s.Score(-100)
	if want := 7 - DefaultSlope*taper; !near(far, want) || slope > 1e-6 {
		t.Errorf("far below the only anchor: %v (slope %v), want %v", far, slope, want)
	}
	if _, slope := s.Score(0); !near(slope, DefaultSlope) {
		t.Errorf("slope at the anchor %v, want the pooled %v", slope, DefaultSlope)
	}
	prev := math.Inf(-1)
	for theta := -5.0; theta <= 5; theta += 0.25 {
		got, _ := s.Score(theta)
		if got < prev || got < MinScore || got > MaxScore {
			t.Fatalf("Score(%v) = %v after %v", theta, got, prev)
		}
		prev = got
	}
}

func TestScale_highAnchorsKeepScoresHigh(t *testing.T) {
	s, _ := NewScale([]Anchor{{Strength: 1.5, Score: 9}, {Strength: 0.5, Score: 8}, {Strength: -0.5, Score: 7}}, DefaultSlope)
	if got, _ := s.Score(-3); got < 5 {
		t.Errorf("least favourite scored %v; the lowest anchor is 7", got)
	}
}

func TestScale_contradictingAnchorsStayMonotone(t *testing.T) {
	s, _ := NewScale([]Anchor{{Strength: 1, Score: 6}, {Strength: -1, Score: 8}}, DefaultSlope)
	lo, _ := s.Score(-1)
	hi, _ := s.Score(1)
	if !near(lo, 7) || !near(hi, 7) {
		t.Errorf("contradicting anchors gave %v..%v, want both pooled to 7", lo, hi)
	}
}

func TestScale_ownSlopeCountsAsFarAsItsAnchorsAreSure(t *testing.T) {
	sure := []Anchor{{Strength: 1, Score: 10}, {Strength: -1, Score: 2}}
	own, reliability, ok := AnchorSlope(sure)
	if !ok || !near(own, 4) || !near(reliability, 1) {
		t.Fatalf("own slope %v reliability %v %v", own, reliability, ok)
	}
	// Spread sxx 2 against an SD of 1 on each (noise 1): two thirds of the spread is real.
	unsure := []Anchor{{Strength: 1, SD: 1, Score: 10}, {Strength: -1, SD: 1, Score: 2}}
	if _, r, _ := AnchorSlope(unsure); !near(r, 2.0/3) {
		t.Fatalf("reliability %v", r)
	}
	a, _ := NewScale(sure, 1)
	b, _ := NewScale(unsure, 1)
	if !near(a.slope, 4) || !near(b.slope, 2.0/3*4+1.0/3*1) {
		t.Errorf("slopes sure=%v unsure=%v", a.slope, b.slope)
	}
}

func TestAnchorSlope_needsSpread(t *testing.T) {
	if _, _, ok := AnchorSlope([]Anchor{{Strength: 0.1, Score: 9}, {Strength: 0, Score: 3}}); ok {
		t.Error("slope from anchors 0.1 apart")
	}
	if got := PooledSlope(nil); got != DefaultSlope {
		t.Errorf("pooled with no types %v", got)
	}
	if got := PooledSlope([]TypeSlope{{Slope: 3, Reliability: 1}, {Slope: 4, Reliability: 0}}); !near(got, 2.25) {
		t.Errorf("pooled %v", got)
	}
}

func TestNewScale_noAnchors(t *testing.T) {
	if _, ok := NewScale(nil, DefaultSlope); ok {
		t.Error("scale without anchors")
	}
}
