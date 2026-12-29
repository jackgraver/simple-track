// Package ranking turns pairwise preferences into a ranking: a Bradley-Terry model with Davidson
// ties, fitted as a Bayesian posterior (Gaussian prior on log-strengths, Laplace approximation).
//
// Item i has log-strength θi. For a pair, with s = (θi-θj)/2 and tie parameter ν:
//
//	P(i preferred) = e^s / D, P(j preferred) = e^-s / D, P(tie) = ν / D, D = 2cosh(s) + ν
//
// The package knows nothing about media or the database: items are indexes 0..n-1.
package ranking

import (
	"math"
)

type Outcome int8

const (
	Left Outcome = iota
	Right
	Tie
)

// Comparison is one answer about items A and B (indexes); Left means A was preferred.
type Comparison struct {
	A, B    int
	Outcome Outcome
}

// Model is the fitted posterior: Mean log-strengths, their covariance, and the tie parameter.
type Model struct {
	Mean []float64
	Cov  [][]float64
	Nu   float64
}

const (
	priorSD   = 1.5
	nuPrior   = -0.6931471805599453 // log(0.5): a 20% tie rate between equal items
	nuPriorSD = 1.0
	maxIter   = 100
	tolerance = 1e-9
)

// Fit returns the posterior over n items given the comparisons. Items nobody compared keep the
// prior (mean 0, sd priorSD) and are independent of the rest, so only the compared ones are
// fitted: the cost grows with the ranked items, not the whole library.
func Fit(n int, comparisons []Comparison) Model {
	model := Model{Mean: make([]float64, n), Cov: priorCov(n)}
	fitIndex := make([]int, n)
	for i := range fitIndex {
		fitIndex[i] = -1
	}
	var compared []int
	local := make([]Comparison, len(comparisons))
	for k, c := range comparisons {
		for _, i := range [2]int{c.A, c.B} {
			if fitIndex[i] < 0 {
				fitIndex[i] = len(compared)
				compared = append(compared, i)
			}
		}
		local[k] = Comparison{A: fitIndex[c.A], B: fitIndex[c.B], Outcome: c.Outcome}
	}
	fitted := fitAll(len(compared), local)
	model.Nu = fitted.Nu
	for a, i := range compared {
		model.Mean[i] = fitted.Mean[a]
		for b, j := range compared {
			model.Cov[i][j] = fitted.Cov[a][b]
		}
	}
	return model
}

func priorCov(n int) [][]float64 {
	cov := make([][]float64, n)
	for i := range cov {
		cov[i] = make([]float64, n)
		cov[i][i] = priorSD * priorSD
	}
	return cov
}

// fitAll is Fit with every item in at least one comparison: Newton steps on θ, halved until the
// log-posterior doesn't drop, alternating with a fit of η = log ν.
func fitAll(n int, comparisons []Comparison) Model {
	theta := make([]float64, n)
	eta := nuPrior
	ties := 0
	for _, c := range comparisons {
		if c.Outcome == Tie {
			ties++
		}
	}
	next := make([]float64, n)
	for range maxIter {
		nu := math.Exp(eta)
		g, h := gradHess(theta, nu, comparisons)
		step, ok := solve(h, g)
		if !ok {
			break
		}
		base := logPost(theta, nu, comparisons)
		scale := 1.0
		for {
			for i := range theta {
				next[i] = theta[i] + scale*step[i]
			}
			if logPost(next, nu, comparisons) >= base-1e-12 {
				break
			}
			if scale /= 2; scale < 1e-6 {
				scale = 0
				break
			}
		}
		moved := 0.0
		if scale > 0 {
			copy(theta, next)
			for _, s := range step {
				moved = math.Max(moved, math.Abs(scale*s))
			}
		}
		newEta := fitEta(eta, theta, ties, comparisons)
		moved = math.Max(moved, math.Abs(newEta-eta))
		eta = newEta
		if moved < tolerance {
			break
		}
	}
	nu := math.Exp(eta)
	_, h := gradHess(theta, nu, comparisons)
	cov, ok := invert(h)
	if !ok {
		cov = priorCov(n)
	}
	return Model{Mean: theta, Cov: cov, Nu: nu}
}

func outcomeSign(o Outcome) float64 {
	switch o {
	case Left:
		return 1
	case Right:
		return -1
	}
	return 0
}

func logPost(theta []float64, nu float64, comparisons []Comparison) float64 {
	lp := 0.0
	for _, x := range theta {
		lp -= x * x / (2 * priorSD * priorSD)
	}
	for _, c := range comparisons {
		s := (theta[c.A] - theta[c.B]) / 2
		lp += outcomeSign(c.Outcome)*s - math.Log(2*math.Cosh(s)+nu)
	}
	return lp
}

// gradHess returns the gradient of the log-posterior in θ and its negated Hessian (positive
// definite: the prior alone contributes I/σ²).
func gradHess(theta []float64, nu float64, comparisons []Comparison) ([]float64, [][]float64) {
	n := len(theta)
	g := make([]float64, n)
	h := make([][]float64, n)
	for i := range h {
		h[i] = make([]float64, n)
		h[i][i] = 1 / (priorSD * priorSD)
		g[i] = -theta[i] / (priorSD * priorSD)
	}
	for _, c := range comparisons {
		s := (theta[c.A] - theta[c.B]) / 2
		d := 2*math.Cosh(s) + nu
		gd := (outcomeSign(c.Outcome) - 2*math.Sinh(s)/d) / 2
		w := info(s, nu)
		g[c.A] += gd
		g[c.B] -= gd
		h[c.A][c.A] += w
		h[c.B][c.B] += w
		h[c.A][c.B] -= w
		h[c.B][c.A] -= w
	}
	return g, h
}

// info is the Fisher information one comparison carries about θi-θj at half-difference s.
func info(s, nu float64) float64 {
	d := 2*math.Cosh(s) + nu
	return (4 + 2*nu*math.Cosh(s)) / (d * d) / 4
}

// fitEta maximises the log-posterior in η = log ν with θ fixed (concave; a few Newton steps).
func fitEta(eta float64, theta []float64, ties int, comparisons []Comparison) float64 {
	for range 20 {
		nu := math.Exp(eta)
		g := float64(ties) - (eta-nuPrior)/(nuPriorSD*nuPriorSD)
		h := -1 / (nuPriorSD * nuPriorSD)
		for _, c := range comparisons {
			k := 2 * math.Cosh((theta[c.A]-theta[c.B])/2)
			d := k + nu
			g -= nu / d
			h -= nu * k / (d * d)
		}
		step := math.Max(-1, math.Min(1, -g/h))
		eta += step
		if math.Abs(step) < tolerance {
			break
		}
	}
	return eta
}

// Probs returns P(i preferred), P(j preferred) and P(tie) at the posterior means.
func (m Model) Probs(i, j int) (pi, pj, tie float64) {
	s := (m.Mean[i] - m.Mean[j]) / 2
	d := 2*math.Cosh(s) + m.Nu
	return math.Exp(s) / d, math.Exp(-s) / d, m.Nu / d
}

// SDs is each item's posterior standard deviation of log-strength relative to the average item.
// The raw marginal would keep the prior's uncertainty about a shift shared by every item, which
// no comparison can reduce.
func (m Model) SDs() []float64 {
	n := len(m.Mean)
	rowSums := make([]float64, n)
	total := 0.0
	for i, row := range m.Cov {
		for _, c := range row {
			rowSums[i] += c
		}
		total += rowSums[i]
	}
	sds := make([]float64, n)
	fn := float64(n)
	for i := range sds {
		sds[i] = math.Sqrt(math.Max(m.Cov[i][i]-2*rowSums[i]/fn+total/(fn*fn), 0))
	}
	return sds
}

// diffVar is the posterior variance of θi-θj.
func (m Model) diffVar(i, j int) float64 {
	return math.Max(m.Cov[i][i]+m.Cov[j][j]-2*m.Cov[i][j], 1e-12)
}

// Above is the posterior probability that item i is stronger than item j by more than margin.
func (m Model) Above(i, j int, margin float64) float64 {
	z := (m.Mean[i] - m.Mean[j] - margin) / math.Sqrt(m.diffVar(i, j))
	return 0.5 * math.Erfc(-z/math.Sqrt2)
}

const (
	// TierGap is the smallest log-strength gap between tiers: 0.5 is a 62/38 preference
	// (without ties).
	TierGap = 0.5
	// TierConfidence is how sure the model must be of that gap.
	TierConfidence = 0.9
)

// Tiers groups order (item indexes, strongest first) into tiers: an item starts a new tier once
// the model is TierConfidence sure the current tier's top item beats it by at least TierGap.
// Returns the tier number (0 = top) of each position in order.
func (m Model) Tiers(order []int) []int {
	tiers := make([]int, len(order))
	if len(order) == 0 {
		return tiers
	}
	top, tier := order[0], 0
	for k, i := range order {
		if m.Above(top, i, TierGap) >= TierConfidence {
			top, tier = i, tier+1
		}
		tiers[k] = tier
	}
	return tiers
}

// Pair is two item indexes.
type Pair struct{ A, B int }

// Next picks the pair whose answer is expected to teach the model the most: the largest
// reduction in the posterior variance of their strength difference, w·v²/(1+w·v) for prior
// variance v and Fisher information w, divided by 1 + times the pair was already asked. allowed
// filters candidates (nil allows every pair); rnd (in [0,1), nil for none) picks among pairs
// within 5% of the best so the questions vary. ok is false when no pair is allowed.
func (m Model) Next(asked map[Pair]int, allowed func(i, j int) bool, rnd func() float64) (Pair, bool) {
	n := len(m.Mean)
	gain := func(i, j int) float64 {
		v := m.diffVar(i, j)
		w := info((m.Mean[i]-m.Mean[j])/2, m.Nu)
		return w * v * v / (1 + w*v) / float64(1+asked[Pair{i, j}]+asked[Pair{j, i}])
	}
	best, found := 0.0, false
	for i := range n {
		for j := i + 1; j < n; j++ {
			if allowed == nil || allowed(i, j) {
				best, found = math.Max(best, gain(i, j)), true
			}
		}
	}
	if !found {
		return Pair{}, false
	}
	isNear := func(i, j int) bool { return (allowed == nil || allowed(i, j)) && gain(i, j) >= best*0.95 }
	count := 0
	for i := range n {
		for j := i + 1; j < n; j++ {
			if isNear(i, j) {
				count++
			}
		}
	}
	pick := 0
	if rnd != nil {
		pick = min(int(rnd()*float64(count)), count-1)
	}
	for i := range n {
		for j := i + 1; j < n; j++ {
			if isNear(i, j) {
				if pick == 0 {
					return Pair{i, j}, true
				}
				pick--
			}
		}
	}
	panic("unreachable")
}

// cholesky factors a symmetric positive definite a as L·Lᵀ.
func cholesky(a [][]float64) ([][]float64, bool) {
	n := len(a)
	l := make([][]float64, n)
	for i := range l {
		l[i] = make([]float64, n)
	}
	for j := range n {
		sum := a[j][j]
		for k := range j {
			sum -= l[j][k] * l[j][k]
		}
		if sum <= 0 {
			return nil, false
		}
		l[j][j] = math.Sqrt(sum)
		for i := j + 1; i < n; i++ {
			s := a[i][j]
			for k := range j {
				s -= l[i][k] * l[j][k]
			}
			l[i][j] = s / l[j][j]
		}
	}
	return l, true
}

func cholSolve(l [][]float64, b []float64) []float64 {
	n := len(b)
	y := make([]float64, n)
	for i := range n {
		s := b[i]
		for k := range i {
			s -= l[i][k] * y[k]
		}
		y[i] = s / l[i][i]
	}
	x := make([]float64, n)
	for i := n - 1; i >= 0; i-- {
		s := y[i]
		for k := i + 1; k < n; k++ {
			s -= l[k][i] * x[k]
		}
		x[i] = s / l[i][i]
	}
	return x
}

func solve(a [][]float64, b []float64) ([]float64, bool) {
	l, ok := cholesky(a)
	if !ok {
		return nil, false
	}
	return cholSolve(l, b), true
}

func invert(a [][]float64) ([][]float64, bool) {
	l, ok := cholesky(a)
	if !ok {
		return nil, false
	}
	n := len(a)
	inv := make([][]float64, n)
	for i := range inv {
		inv[i] = make([]float64, n)
	}
	e := make([]float64, n)
	for j := range n {
		clear(e)
		e[j] = 1
		col := cholSolve(l, e)
		for i := range n {
			inv[i][j] = col[i]
		}
	}
	return inv, true
}
