package ranking

import (
	"math"
	"math/rand/v2"
	"sort"
	"testing"
)

// simulate draws answers from the model itself with the given true strengths and tie parameter.
func simulate(r *rand.Rand, truth []float64, nu float64, rounds int) []Comparison {
	var cs []Comparison
	for range rounds {
		for i := range truth {
			for j := i + 1; j < len(truth); j++ {
				s := (truth[i] - truth[j]) / 2
				d := 2*math.Cosh(s) + nu
				u := r.Float64()
				o := Tie
				switch {
				case u < math.Exp(s)/d:
					o = Left
				case u < (math.Exp(s)+math.Exp(-s))/d:
					o = Right
				}
				cs = append(cs, Comparison{i, j, o})
			}
		}
	}
	return cs
}

func order(m Model) []int {
	idx := make([]int, len(m.Mean))
	for i := range idx {
		idx[i] = i
	}
	sort.SliceStable(idx, func(a, b int) bool { return m.Mean[idx[a]] > m.Mean[idx[b]] })
	return idx
}

func TestFitWithoutComparisonsKeepsThePrior(t *testing.T) {
	m := Fit(3, nil)
	for i := range 3 {
		if want := priorSD * math.Sqrt(2.0/3); m.Mean[i] != 0 || math.Abs(m.SD(i)-want) > 1e-9 {
			t.Fatalf("item %d: mean %v sd %v, want 0 and %v", i, m.Mean[i], m.SD(i), want)
		}
	}
	if math.Abs(m.Nu-0.5) > 1e-9 {
		t.Fatalf("nu %v, want the prior 0.5", m.Nu)
	}
}

func TestFitRecoversStrengthsAndTieRate(t *testing.T) {
	truth := []float64{1.5, 0.8, 0, -0.7, -1.6}
	r := rand.New(rand.NewPCG(1, 2))
	m := Fit(len(truth), simulate(r, truth, 1.2, 60))
	for k, i := range order(m) {
		if i != k {
			t.Fatalf("order %v, want items in index order", order(m))
		}
	}
	for i, want := range truth {
		if math.Abs(m.Mean[i]-want) > 0.3 {
			t.Errorf("item %d: mean %.2f, want about %.2f", i, m.Mean[i], want)
		}
	}
	for i := range truth {
		if m.SD(i) > 0.3 {
			t.Errorf("item %d: sd %.2f after 60 rounds", i, m.SD(i))
		}
	}
	if math.Abs(m.Nu-1.2) > 0.3 {
		t.Errorf("nu %.2f, want about 1.2", m.Nu)
	}
}

func TestOneAnswerMovesBothItems(t *testing.T) {
	m := Fit(3, []Comparison{{0, 1, Left}})
	if !(m.Mean[0] > 0 && m.Mean[1] < 0 && m.Mean[2] == 0) {
		t.Fatalf("means %v", m.Mean)
	}
	if math.Abs(m.Mean[0]+m.Mean[1]) > 1e-9 {
		t.Fatalf("means %v, want symmetric", m.Mean)
	}
	if none := Fit(3, nil); m.SD(0) >= none.SD(0) || math.Abs(m.SD(2)-none.SD(2)) > 0.05 {
		t.Fatalf("sds %v %v: compared items should be surer than the prior", m.SD(0), m.SD(2))
	}
	pi, pj, tie := m.Probs(0, 1)
	if math.Abs(pi+pj+tie-1) > 1e-12 || pi <= pj {
		t.Fatalf("probs %v %v %v", pi, pj, tie)
	}
}

func TestTiesPullItemsTogether(t *testing.T) {
	m := Fit(2, []Comparison{{0, 1, Left}, {0, 1, Tie}, {0, 1, Tie}, {0, 1, Tie}})
	alone := Fit(2, []Comparison{{0, 1, Left}})
	if !(m.Mean[0]-m.Mean[1] < alone.Mean[0]-alone.Mean[1]) {
		t.Fatalf("gap with ties %v, without %v", m.Mean[0]-m.Mean[1], alone.Mean[0]-alone.Mean[1])
	}
	if m.Nu <= alone.Nu {
		t.Fatalf("nu with ties %v, without %v", m.Nu, alone.Nu)
	}
}

func TestTiersSplitClearGaps(t *testing.T) {
	truth := []float64{3, 2.9, 0, -0.1, -3}
	r := rand.New(rand.NewPCG(3, 4))
	m := Fit(len(truth), simulate(r, truth, 0.5, 40))
	got := m.Tiers(order(m))
	want := []int{0, 0, 1, 1, 2}
	for k := range want {
		if got[k] != want[k] {
			t.Fatalf("tiers %v, want %v (means %v)", got, want, m.Mean)
		}
	}
	if tiers := Fit(4, nil).Tiers([]int{0, 1, 2, 3}); tiers[3] != 0 {
		t.Fatalf("no answers should be one tier, got %v", tiers)
	}
}

func TestNextPrefersWhatItKnowsLeastAbout(t *testing.T) {
	cs := []Comparison{{0, 1, Left}, {0, 1, Left}, {1, 2, Left}, {0, 2, Left}}
	m := Fit(4, cs)
	asked := map[Pair]int{{0, 1}: 2, {1, 2}: 1, {0, 2}: 1}
	p, ok := m.Next(asked, nil, nil)
	if !ok || (p.A != 3 && p.B != 3) {
		t.Fatalf("next %v, want a pair with the uncompared item 3", p)
	}
	p, ok = m.Next(asked, func(i, j int) bool { return i != 3 && j != 3 }, nil)
	if !ok || p == (Pair{0, 1}) {
		t.Fatalf("next %v without item 3, want anything but the twice-asked pair", p)
	}
	if _, ok := m.Next(asked, func(int, int) bool { return false }, nil); ok {
		t.Fatal("no allowed pair should give ok=false")
	}
}

func TestNextVariesWithRandomness(t *testing.T) {
	m := Fit(6, nil)
	seen := map[Pair]bool{}
	r := rand.New(rand.NewPCG(5, 6))
	for range 50 {
		p, _ := m.Next(nil, nil, r.Float64)
		seen[p] = true
	}
	if len(seen) < 5 {
		t.Fatalf("only %d distinct pairs among equally good ones", len(seen))
	}
}

func TestFitStaysFiniteWhenOneItemAlwaysWins(t *testing.T) {
	var cs []Comparison
	for range 200 {
		cs = append(cs, Comparison{0, 1, Left})
	}
	m := Fit(2, cs)
	for i := range 2 {
		if math.IsNaN(m.Mean[i]) || math.IsInf(m.Mean[i], 0) || math.IsNaN(m.SD(i)) {
			t.Fatalf("mean %v sd %v", m.Mean, m.SD(i))
		}
	}
	if m.Above(0, 1, 0) < 0.99 {
		t.Fatalf("Above %v", m.Above(0, 1, 0))
	}
}

func BenchmarkFit200(b *testing.B) {
	truth := make([]float64, 200)
	r := rand.New(rand.NewPCG(7, 8))
	for i := range truth {
		truth[i] = r.NormFloat64()
	}
	var cs []Comparison
	for range 1000 {
		i, j := r.IntN(200), r.IntN(200)
		if i != j {
			cs = append(cs, Comparison{i, j, Left})
		}
	}
	for b.Loop() {
		m := Fit(200, cs)
		m.Next(nil, nil, nil)
	}
}
