package ranking

// Placement is a binary search for an item's slot in order (the other items, strongest first,
// as ranked before any answer about the item). Slot s means just above order[s]; the item
// belongs in a slot from Lo to Hi. Next is the item to ask about next, -1 once no unasked item
// is left between the bounds.
type Placement struct {
	Lo, Hi int
	Next   int
}

// Place narrows the slot from the user's answers about the item: net[k] > 0 the item was
// preferred over k, < 0 k was preferred, 0 about the same; k absent was never asked. The next
// question is the unasked, unskipped item nearest the middle of the open range. Answers that
// contradict each other close it.
func Place(order []int, net map[int]int, skip map[int]bool) Placement {
	p := Placement{Lo: 0, Hi: len(order), Next: -1}
	for s, k := range order {
		d, asked := net[k]
		switch {
		case !asked:
		case d == 0:
			p.Lo, p.Hi = max(p.Lo, s), min(p.Hi, s+1)
		case d < 0:
			p.Lo = max(p.Lo, s+1)
		default:
			p.Hi = min(p.Hi, s)
		}
	}
	mid := float64(p.Lo+p.Hi-1) / 2
	best := -1.0
	for s := p.Lo; s < p.Hi; s++ {
		if _, asked := net[order[s]]; asked || skip[order[s]] {
			continue
		}
		if dist := max(float64(s)-mid, mid-float64(s)); best < 0 || dist < best {
			best, p.Next = dist, order[s]
		}
	}
	return p
}

// Order ranks the items strongest first by posterior mean, but never above an item the user
// preferred over it more often than not (directly or through a chain of such answers). Where
// those answers form a cycle the mean decides. A sparse fit can put B above A after "A over B";
// a ranking shown to the user should not.
func (m Model) Order(cs []Comparison) []int {
	n := len(m.Mean)
	net := map[Pair]int{}
	for _, c := range cs {
		a, b, d := c.A, c.B, 0
		switch c.Outcome {
		case Left:
			d = 1
		case Right:
			d = -1
		}
		if a > b {
			a, b, d = b, a, -d
		}
		net[Pair{a, b}] += d
	}
	below := make([][]int, n)
	indeg := make([]int, n)
	for p, d := range net {
		hi, lo := p.A, p.B
		switch {
		case d < 0:
			hi, lo = lo, hi
		case d == 0:
			continue
		}
		below[hi] = append(below[hi], lo)
		indeg[lo]++
	}
	done := make([]bool, n)
	out := make([]int, 0, n)
	for len(out) < n {
		pick, free := -1, false
		for i := range n {
			if done[i] {
				continue
			}
			f := indeg[i] == 0
			if pick < 0 || (f && !free) || (f == free && m.Mean[i] > m.Mean[pick]) {
				pick, free = i, f
			}
		}
		done[pick] = true
		out = append(out, pick)
		for _, k := range below[pick] {
			indeg[k]--
		}
	}
	return out
}
