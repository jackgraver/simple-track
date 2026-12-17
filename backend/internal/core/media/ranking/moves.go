package ranking

import "slices"

// Move puts Item by hand directly below Above or, without one, directly above Below. Neighbours
// are items without a move of their own; -1 is none.
type Move struct{ Item, Above, Below int }

// Arrange ranks the items in ranked (those with answers), the moved ones and their neighbours:
// the unmoved by Order on the answers among them, then each moved item, in moves order, next to
// its neighbour (below the ones already put under the same item). A moved item's own answers
// don't place it. A move without either neighbour (both left the ranking) is skipped.
func (m Model) Arrange(comparisons []Comparison, moves []Move, ranked []bool) (order []int, moved []bool) {
	n := len(m.Mean)
	in := make([]bool, n)
	copy(in, ranked)
	live := make([]Move, 0, len(moves))
	moved = make([]bool, n)
	for _, mv := range moves {
		if mv.Above < 0 && mv.Below < 0 {
			continue
		}
		live = append(live, mv)
		moved[mv.Item] = true
		for _, i := range [3]int{mv.Item, mv.Above, mv.Below} {
			if i >= 0 {
				in[i] = true
			}
		}
	}
	var rest []Comparison
	for _, c := range comparisons {
		if !moved[c.A] && !moved[c.B] {
			rest = append(rest, c)
		}
	}
	for _, i := range m.Order(rest) {
		if in[i] && !moved[i] {
			order = append(order, i)
		}
	}
	under := make([]int, n)
	for i := range under {
		under[i] = -1
	}
	for _, mv := range live {
		at := slices.Index(order, mv.Above)
		if mv.Above >= 0 && at >= 0 {
			at++
			for at < len(order) && under[order[at]] == mv.Above {
				at++
			}
			under[mv.Item] = mv.Above
		} else if at = slices.Index(order, mv.Below); mv.Below < 0 || at < 0 {
			moved[mv.Item] = false
			at = len(order)
		}
		order = slices.Insert(order, at, mv.Item)
	}
	return order, moved
}

// MovesFor rewrites the moves for order, an arrangement in which the items marked moved were put by
// hand: each is tied to the nearest unmoved item above it, or (at the top) below it, in order. If
// no item is unmoved the first one in order stops counting as moved.
func MovesFor(order []int, moved func(int) bool) []Move {
	free := func(i int) bool { return !moved(i) }
	if !slices.ContainsFunc(order, free) && len(order) > 0 {
		first := order[0]
		free = func(i int) bool { return i == first || !moved(i) }
	}
	var moves []Move
	above := -1
	for k, i := range order {
		if free(i) {
			above = i
			continue
		}
		mv := Move{Item: i, Above: above, Below: -1}
		if above < 0 {
			for _, j := range order[k+1:] {
				if free(j) {
					mv.Below = j
					break
				}
			}
		}
		moves = append(moves, mv)
	}
	return moves
}
