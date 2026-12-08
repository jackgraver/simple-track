package engine

// SidedSet is a logged set as stored. Side is "left", "right" or empty (bilateral). PairID is the
// ClientID of the side logged first, on both rows; ClientID is the row's own id.
type SidedSet struct {
	WeightLbs float64
	Reps      int
	Side      string
	PairID    string
	ClientID  string
}

type pair struct {
	left, right, both *SidedSet
	first             string
}

func other(side string) string {
	if side == "left" {
		return "right"
	}
	return "left"
}

func (p *pair) slot(side string) **SidedSet {
	if side == "left" {
		return &p.left
	}
	return &p.right
}

func (p *pair) open() bool { return p.first != "" && (p.left == nil || p.right == nil) }

func (p *pair) firstSet() *SidedSet {
	if p.first == "" {
		return nil
	}
	return *p.slot(p.first)
}

// pairSets groups rows (in log order) into set numbers. A side joins the pair its PairID names when
// that pair lacks the side, else starts a new one; a side without a PairID fills an open pair of the
// other side. It mirrors pairSets in frontend/src/pages/gym/logging/exercise/domain/unilateral.ts.
func pairSets(sets []SidedSet) []*pair {
	var pairs []*pair
	byID := map[string]*pair{}
	register := func(p *pair, ids ...string) {
		for _, id := range ids {
			if _, ok := byID[id]; id != "" && !ok {
				byID[id] = p
			}
		}
	}
	for i := range sets {
		s := &sets[i]
		if s.Side == "" {
			pairs = append(pairs, &pair{both: s})
			continue
		}
		if s.PairID != "" {
			if p := byID[s.PairID]; p != nil && *p.slot(s.Side) == nil && p.both == nil {
				*p.slot(s.Side) = s
				continue
			}
		} else if n := len(pairs); n > 0 {
			last := pairs[n-1]
			if first := last.firstSet(); last.open() && last.first == other(s.Side) && (first == nil || first.PairID == "") {
				*last.slot(s.Side) = s
				continue
			}
		}
		p := &pair{first: s.Side}
		*p.slot(s.Side) = s
		pairs = append(pairs, p)
		register(p, s.PairID, s.ClientID)
	}
	return pairs
}

// collapse is the weaker side: the lower weight, then the lower reps.
func (p *pair) collapse() SidedSet {
	if p.both != nil {
		return *p.both
	}
	weak := p.left
	if weak == nil || (p.right != nil && (p.right.WeightLbs < weak.WeightLbs ||
		(p.right.WeightLbs == weak.WeightLbs && p.right.Reps < weak.Reps))) {
		weak = p.right
	}
	return *weak
}

// SetsForProgression is the sets as progression sees them: one per set number, the weaker side of
// each pair when any set has a side. It mirrors setsForProgression in the same frontend file.
func SetsForProgression(sets []SidedSet) []Set {
	sided := false
	for _, s := range sets {
		if s.Side == "left" || s.Side == "right" {
			sided = true
			break
		}
	}
	out := make([]Set, 0, len(sets))
	if !sided {
		for _, s := range sets {
			out = append(out, Set{WeightLbs: s.WeightLbs, Reps: s.Reps})
		}
		return out
	}
	for _, p := range pairSets(sets) {
		c := p.collapse()
		out = append(out, Set{WeightLbs: c.WeightLbs, Reps: c.Reps})
	}
	return out
}
