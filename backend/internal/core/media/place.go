package media

import (
	"context"

	"be-simpletracker/internal/core/media/ranking"
	"be-simpletracker/internal/database"
)

// Placement is a binary search for where one completed save belongs in its type's ranking,
// derived from the answers about it so far (nothing about it is stored). Ranks count from 1
// among Of items (the ranked others plus this one).
type Placement struct {
	Item Entry `json:"item"`
	// Opponent is the item to compare with next; nil once the spot is found.
	Opponent *Entry `json:"opponent"`
	// The item belongs somewhere from rank Best to Worst.
	Best    int `json:"best"`
	Worst   int `json:"worst"`
	Of      int `json:"of"`
	Answers int `json:"answers"`
	// Once done, the item's rank in the ranking with its answers, and its neighbours there.
	Rank  int    `json:"rank,omitempty"`
	Above *Entry `json:"above"`
	Below *Entry `json:"below"`
}

// PlaceItem searches for save id's spot among the ranked saves of its type (those with an
// answer), in their order before any answer about id. With none ranked yet, one answer starts the
// ranking: against the most recently finished other save not skipped. skip: saves not to ask
// about now.
func PlaceItem(ctx context.Context, id uint, skip []uint) (*Placement, error) {
	var rows []struct {
		Type   string
		Status MediaStatus
	}
	if err := saves(ctx).Where("user_media.id = ?", id).
		Select("media_items.type AS type, user_media.status AS status").Scan(&rows).Error; err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return nil, database.ErrNotFound
	}
	if rows[0].Status != MediaStatusCompleted {
		return nil, ErrInvalid.Withf("only completed items can be ranked")
	}
	t, err := parseType(rows[0].Type)
	if err != nil {
		return nil, err
	}
	f, err := fitType(ctx, t)
	if err != nil {
		return nil, err
	}
	me := f.index[id]

	var without []ranking.Comparison
	net := map[int]int{}
	for _, c := range f.cs {
		switch me {
		case c.A:
			net[c.B] += outcomeFor(c.Outcome, true)
		case c.B:
			net[c.A] += outcomeFor(c.Outcome, false)
		default:
			without = append(without, c)
		}
	}
	before := ranking.Fit(len(f.entries), without)
	ranked := make([]bool, len(f.entries))
	anyRanked := false
	for _, c := range without {
		ranked[c.A], ranked[c.B], anyRanked = true, true, true
	}
	skipped := map[int]bool{}
	for _, s := range skip {
		if k, ok := f.index[s]; ok {
			skipped[k] = true
		}
	}
	var others []int
	if anyRanked {
		for _, k := range before.Order(without) {
			if k != me && ranked[k] {
				others = append(others, k)
			}
		}
	} else if k, ok := f.starter(me, net, skipped); ok {
		others = []int{k}
	}

	p := ranking.Place(others, net, skipped)
	out := &Placement{Item: f.entries[me], Best: p.Lo + 1, Worst: p.Hi + 1, Of: len(others) + 1, Answers: f.counts()[me]}
	if p.Next >= 0 {
		out.Opponent = &f.entries[p.Next]
		return out, nil
	}
	if out.Answers == 0 {
		return out, nil
	}
	counts := f.counts()
	var order []int
	for _, k := range f.model.Order(f.cs) {
		if counts[k] > 0 {
			order = append(order, k)
		}
	}
	for r, k := range order {
		if k != me {
			continue
		}
		out.Rank = r + 1
		if r > 0 {
			out.Above = &f.entries[order[r-1]]
		}
		if r+1 < len(order) {
			out.Below = &f.entries[order[r+1]]
		}
	}
	return out, nil
}

// outcomeFor is +1 when the save on side A (mine true) or B was preferred, -1 when the other
// one was, 0 for a tie.
func outcomeFor(o ranking.Outcome, mine bool) int {
	d := 0
	switch o {
	case ranking.Left:
		d = 1
	case ranking.Right:
		d = -1
	}
	if !mine {
		d = -d
	}
	return d
}

// starter is who to ask about first when nothing of the type is ranked yet: the save already
// answered against me if there is one, else the most recently finished other save not skipped.
func (f *fitted) starter(me int, net map[int]int, skipped map[int]bool) (int, bool) {
	for k := range net {
		return k, true
	}
	pick := -1
	for k, e := range f.entries {
		if k != me && !skipped[k] && (pick < 0 || recentFirst(e, f.entries[pick]) < 0) {
			pick = k
		}
	}
	return pick, pick >= 0
}
