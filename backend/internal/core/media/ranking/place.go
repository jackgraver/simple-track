package ranking

// Placement is a binary search for an item's slot among the ranked items (strongest first, as
// ranked before any answer about the item). Slot s means just above ranked[s], so the slots run
// from 0 to len(ranked). Opponent is the item to ask about next, -1 once no unasked item is left
// between the bounds.
type Placement struct {
	BestSlot, WorstSlot int
	Opponent            int
}

// Place narrows the slot from the user's answers about the item. balance[k] > 0: the item was
// preferred over k more often than not; < 0: k was; 0: about the same; no key: never asked. The
// next opponent is the unasked, unskipped item nearest the middle of the open range. Answers that
// contradict each other close it.
func Place(ranked []int, balance map[int]int, skipped map[int]bool) Placement {
	placement := Placement{BestSlot: 0, WorstSlot: len(ranked), Opponent: -1}
	for slot, other := range ranked {
		net, asked := balance[other]
		switch {
		case !asked:
		case net == 0:
			placement.BestSlot = max(placement.BestSlot, slot)
			placement.WorstSlot = min(placement.WorstSlot, slot+1)
		case net < 0:
			placement.BestSlot = max(placement.BestSlot, slot+1)
		default:
			placement.WorstSlot = min(placement.WorstSlot, slot)
		}
	}
	middle := float64(placement.BestSlot+placement.WorstSlot-1) / 2
	closest := -1.0
	for slot := placement.BestSlot; slot < placement.WorstSlot; slot++ {
		other := ranked[slot]
		if _, asked := balance[other]; asked || skipped[other] {
			continue
		}
		if dist := max(float64(slot)-middle, middle-float64(slot)); closest < 0 || dist < closest {
			closest, placement.Opponent = dist, other
		}
	}
	return placement
}

// Order ranks the items strongest first by posterior mean, but never above an item the user
// preferred over it more often than not (directly or through a chain of such answers). Where
// those answers form a cycle the mean decides. A sparse fit can put B above A after "A over B";
// a ranking shown to the user should not.
func (m Model) Order(comparisons []Comparison) []int {
	n := len(m.Mean)
	balance := map[Pair]int{}
	for _, c := range comparisons {
		first, second, net := c.A, c.B, 0
		switch c.Outcome {
		case Left:
			net = 1
		case Right:
			net = -1
		}
		if first > second {
			first, second, net = second, first, -net
		}
		balance[Pair{first, second}] += net
	}
	beats := make([][]int, n)
	beatenBy := make([]int, n)
	for pair, net := range balance {
		winner, loser := pair.A, pair.B
		switch {
		case net == 0:
			continue
		case net < 0:
			winner, loser = loser, winner
		}
		beats[winner] = append(beats[winner], loser)
		beatenBy[loser]++
	}
	placed := make([]bool, n)
	order := make([]int, 0, n)
	for len(order) < n {
		pick, pickFree := -1, false
		for i := range n {
			if placed[i] {
				continue
			}
			free := beatenBy[i] == 0
			if pick < 0 || (free && !pickFree) || (free == pickFree && m.Mean[i] > m.Mean[pick]) {
				pick, pickFree = i, free
			}
		}
		placed[pick] = true
		order = append(order, pick)
		for _, loser := range beats[pick] {
			beatenBy[loser]--
		}
	}
	return order
}
