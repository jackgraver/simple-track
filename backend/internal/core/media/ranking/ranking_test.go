package ranking

import (
	"fmt"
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
		if want := priorSD * math.Sqrt(2.0/3); m.Mean[i] != 0 || math.Abs(m.SDs()[i]-want) > 1e-9 {
			t.Fatalf("item %d: mean %v sd %v, want 0 and %v", i, m.Mean[i], m.SDs()[i], want)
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
		if m.SDs()[i] > 0.3 {
			t.Errorf("item %d: sd %.2f after 60 rounds", i, m.SDs()[i])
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
	if none := Fit(3, nil); m.SDs()[0] >= none.SDs()[0] || math.Abs(m.SDs()[2]-none.SDs()[2]) > 0.05 {
		t.Fatalf("sds %v %v: compared items should be surer than the prior", m.SDs()[0], m.SDs()[2])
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
		if math.IsNaN(m.Mean[i]) || math.IsInf(m.Mean[i], 0) || math.IsNaN(m.SDs()[i]) {
			t.Fatalf("mean %v sd %v", m.Mean, m.SDs()[i])
		}
	}
	if m.Above(0, 1, 0) < 0.99 {
		t.Fatalf("Above %v", m.Above(0, 1, 0))
	}
}

func TestUncomparedItemsDontChangeTheFit(t *testing.T) {
	cs := []Comparison{{0, 1, Left}, {1, 2, Tie}, {2, 0, Right}}
	small, big := Fit(3, cs), Fit(6, cs)
	for i := range 3 {
		if math.Abs(small.Mean[i]-big.Mean[i]) > 1e-12 || math.Abs(small.Cov[i][0]-big.Cov[i][0]) > 1e-12 {
			t.Fatalf("item %d: %v vs %v", i, small.Mean, big.Mean)
		}
	}
	if big.Mean[4] != 0 || big.Cov[4][4] != priorSD*priorSD || big.Cov[4][0] != 0 {
		t.Fatalf("uncompared item: mean %v cov %v", big.Mean[4], big.Cov[4])
	}
}

// A large library where only some items are ranked: the fit covers the ranked ones.
func BenchmarkFit1000With200Ranked(b *testing.B) {
	r := rand.New(rand.NewPCG(7, 8))
	var cs []Comparison
	for range 1000 {
		i, j := r.IntN(200), r.IntN(200)
		if i != j {
			cs = append(cs, Comparison{i, j, Left})
		}
	}
	for b.Loop() {
		m := Fit(1000, cs)
		m.SDs()
		m.Next(nil, nil, nil)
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

// placeRun places newItem among the items in base by answering from truth, as the service
// does: order those items by the fit without newItem's answers, ask Place's pick until it is
// done. Returns base plus the new answers, and how many there were.
func placeRun(truth []float64, items []int, base []Comparison, newItem int) ([]Comparison, int) {
	in := map[int]bool{}
	for _, k := range items {
		in[k] = true
	}
	var others []int
	for _, k := range Fit(len(truth), base).Order(base) {
		if in[k] {
			others = append(others, k)
		}
	}
	cs := append([]Comparison(nil), base...)
	net := map[int]int{}
	for answers := 0; ; answers++ {
		p := Place(others, net, nil)
		if p.Opponent < 0 {
			return cs, answers
		}
		o, d := Left, 1
		if truth[p.Opponent] > truth[newItem] {
			o, d = Right, -1
		}
		net[p.Opponent] += d
		cs = append(cs, Comparison{newItem, p.Opponent, o})
	}
}

// Placing items one by one, each answered truthfully, should rank them all in true order (up
// in about log2(n) answers each.
func TestPlacingOneByOneRecoversTheOrder(t *testing.T) {
	const n = 24
	r := rand.New(rand.NewPCG(3, 4))
	truth := make([]float64, n)
	for k := range truth {
		truth[k] = float64(n-k) * 0.4
	}
	var cs []Comparison
	var placed []int
	most := 0
	for _, k := range r.Perm(n) {
		var answers int
		cs, answers = placeRun(truth, placed, cs, k)
		placed = append(placed, k)
		most = max(most, answers)
	}
	if most > 6 {
		t.Fatalf("an item took %d answers", most)
	}
	got := Fit(n, cs).Order(cs)
	t.Logf("%d answers, order %v", len(cs), got)
	for rank, k := range got {
		if rank != k {
			t.Fatalf("item %d ranked %d, order %v", k, rank, got)
		}
	}
}

func TestPlaceTieSettlesNextToTheItem(t *testing.T) {
	p := Place([]int{0, 1, 2, 3}, map[int]int{2: 0}, nil)
	if p.BestSlot != 2 || p.WorstSlot != 3 || p.Opponent != -1 {
		t.Fatalf("placement %+v, want slot 2-3 and done", p)
	}
	p = Place([]int{0, 1, 2, 3}, map[int]int{2: 1, 0: -1}, nil)
	if p.BestSlot != 1 || p.WorstSlot != 2 || p.Opponent != 1 {
		t.Fatalf("placement %+v, want slot 1-2 asking item 1", p)
	}
}

func TestOrderKeepsAnswersOverMeans(t *testing.T) {
	m := Model{Mean: []float64{0.2, 0.5, 0.1, 0.9}}
	cs := []Comparison{{0, 1, Left}, {2, 3, Left}, {3, 2, Right}, {2, 3, Right}}
	if got := fmt.Sprint(m.Order(cs)); got != "[0 1 2 3]" {
		t.Fatalf("order %s, want [0 1 2 3] (means alone give [3 1 0 2]): 0 over 1 and 2 over 3 (2 of 3 answers)", got)
	}
	cycle := []Comparison{{0, 1, Left}, {1, 2, Left}, {2, 0, Left}}
	if got := fmt.Sprint(m.Order(cycle)); got != "[3 1 2 0]" {
		t.Fatalf("order %s, want the cycle broken at the highest mean", got)
	}
}

func TestMovesSitNextToTheirNeighbour(t *testing.T) {
	m := Model{Mean: []float64{0.9, 0.5, 0.1, -0.3, -0.8}}
	all := []bool{true, true, true, true, true}
	cs := []Comparison{{1, 4, Left}, {2, 4, Left}}
	arrange := func(moves []Move, ranked []bool) string {
		order, moved := m.Arrange(cs, moves, ranked)
		return fmt.Sprint(order, moved)
	}
	if got := arrange([]Move{{Item: 4, Above: -1, Below: 0}}, all); got != "[4 0 1 2 3] [false false false false true]" {
		t.Fatalf("to the top against its answers: %s", got)
	}
	if got := arrange([]Move{{Item: 0, Above: 3, Below: 4}}, all); got != "[1 2 3 0 4] [true false false false false]" {
		t.Fatalf("down between 3 and 4: %s", got)
	}
	if got := arrange([]Move{{Item: 4, Above: 1, Below: -1}, {Item: 3, Above: 4, Below: 2}}, all); got != "[0 1 4 3 2] [false false false true true]" {
		t.Fatalf("a later move next to an earlier one: %s", got)
	}
	if got := arrange([]Move{{Item: 3, Above: 0, Below: -1}, {Item: 4, Above: 0, Below: -1}}, all); got != "[0 3 4 1 2] [false false false true true]" {
		t.Fatalf("two moves under one item keep their order: %s", got)
	}
	if got := fmt.Sprint(MovesFor([]int{4, 0, 3, 1, 2}, func(i int) bool { return i >= 3 })); got != "[{4 -1 0} {3 0 -1}]" {
		t.Fatalf("moves for an arrangement: %s", got)
	}
	if got := fmt.Sprint(MovesFor([]int{1, 0}, func(int) bool { return true })); got != "[{0 1 -1}]" {
		t.Fatalf("with every item moved the first one anchors: %s", got)
	}
	if got := arrange([]Move{{Item: 4, Above: -1, Below: -1}}, all); got != "[0 1 2 3 4] [false false false false false]" {
		t.Fatalf("a move whose neighbours left the ranking: %s", got)
	}
	unanswered := []bool{true, true, false, true, false}
	if got := arrange([]Move{{Item: 4, Above: -1, Below: 2}}, unanswered); got != "[0 1 4 2 3] [false false false false true]" {
		t.Fatalf("a move next to an unanswered item ranks it too: %s", got)
	}
	unranked := []bool{true, true, true, true, false}
	if got := arrange([]Move{{Item: 4, Above: 0, Below: 1}}, unranked); got != "[0 4 1 2 3] [false false false false true]" {
		t.Fatalf("placing an unranked item by hand: %s", got)
	}
}
