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
// answer or a manual move), in their order before any answer about id. With none ranked yet, one answer starts the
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
	item := f.index[id]

	var withoutItem []ranking.Comparison
	balance := map[int]int{}
	for _, c := range f.cs {
		switch item {
		case c.A:
			balance[c.B] += preference(c.Outcome, true)
		case c.B:
			balance[c.A] += preference(c.Outcome, false)
		default:
			withoutItem = append(withoutItem, c)
		}
	}
	isRanked := make([]bool, len(f.entries))
	for _, c := range withoutItem {
		isRanked[c.A], isRanked[c.B] = true, true
	}
	var movesWithoutItem []ranking.Move
	for _, mv := range f.moves {
		if mv.Item == item {
			continue
		}
		if mv.Above == item {
			mv.Above = -1
		}
		if mv.Below == item {
			mv.Below = -1
		}
		if mv.Above >= 0 || mv.Below >= 0 {
			movesWithoutItem = append(movesWithoutItem, mv)
		}
	}
	skipped := map[int]bool{}
	for _, s := range skip {
		if k, ok := f.index[s]; ok {
			skipped[k] = true
		}
	}
	var ranked []int
	if len(withoutItem) > 0 || len(movesWithoutItem) > 0 {
		ranked, _ = ranking.Fit(len(f.entries), withoutItem).Arrange(withoutItem, movesWithoutItem, isRanked)
	} else if k, ok := f.starter(item, balance, skipped); ok {
		ranked = []int{k}
	}

	counts := f.counts()
	placement := ranking.Place(ranked, balance, skipped)
	result := &Placement{
		Item:    f.entries[item],
		Best:    placement.BestSlot + 1,
		Worst:   placement.WorstSlot + 1,
		Of:      len(ranked) + 1,
		Answers: counts[item],
	}
	if placement.Opponent >= 0 {
		result.Opponent = &f.entries[placement.Opponent]
		return result, nil
	}
	if result.Answers == 0 {
		return result, nil
	}
	order, _ := f.order()
	for rank, k := range order {
		if k != item {
			continue
		}
		result.Rank = rank + 1
		if rank > 0 {
			result.Above = &f.entries[order[rank-1]]
		}
		if rank+1 < len(order) {
			result.Below = &f.entries[order[rank+1]]
		}
	}
	return result, nil
}

// preference is +1 when the item was preferred, -1 when the other save was, 0 for a tie.
func preference(o ranking.Outcome, itemOnLeft bool) int {
	net := 0
	switch o {
	case ranking.Left:
		net = 1
	case ranking.Right:
		net = -1
	}
	if !itemOnLeft {
		net = -net
	}
	return net
}

// starter is who to ask about first when nothing of the type is ranked yet: the save already
// answered against the item if there is one, else the most recently finished other save not
// skipped.
func (f *fitted) starter(item int, balance map[int]int, skipped map[int]bool) (int, bool) {
	for k := range balance {
		return k, true
	}
	pick := -1
	for k, e := range f.entries {
		if k != item && !skipped[k] && (pick < 0 || recentFirst(e, f.entries[pick]) < 0) {
			pick = k
		}
	}
	return pick, pick >= 0
}
