package media

import (
	"context"
	"slices"
	"time"

	"be-simpletracker/internal/core/media/mediatype"
	"be-simpletracker/internal/core/media/ranking"
	"be-simpletracker/internal/database"

	"gorm.io/gorm/clause"
)

// MediaRankMove is a manual move in a ranking: save MovedID sits directly below AboveID or,
// without one, directly above BelowID. Neighbours are saves without a move of their own.
type MediaRankMove struct {
	ID        uint `gorm:"primarykey"`
	CreatedAt time.Time
	database.Owner
	MovedID uint `gorm:"not null"`
	AboveID *uint
	BelowID *uint
}

func (MediaRankMove) TableName() string { return "media_rank_moves" }

// MoveInput puts save ID directly below AboveID and above BelowID in its type's ranking. Either
// neighbour may be left out (the top or bottom of the ranking), not both.
type MoveInput struct {
	ID      uint  `json:"id" binding:"required"`
	AboveID *uint `json:"above_id"`
	BelowID *uint `json:"below_id"`
}

// loadMoves reads the caller's moves of the saves in f, oldest first, as ranking moves. A
// neighbour outside f (left the ranking or another type) counts as none.
func (f *fitted) loadMoves(ctx context.Context, ids []uint) error {
	if len(ids) < 2 {
		return nil
	}
	var rows []MediaRankMove
	if err := database.From(ctx).Scopes(database.Owned(ctx)).Where("moved_id IN ?", ids).
		Order("id").Find(&rows).Error; err != nil {
		return err
	}
	neighbour := func(id *uint) int {
		if id == nil {
			return -1
		}
		if k, ok := f.index[*id]; ok {
			return k
		}
		return -1
	}
	for _, r := range rows {
		f.moves = append(f.moves, ranking.Move{Item: f.index[r.MovedID], Above: neighbour(r.AboveID), Below: neighbour(r.BelowID)})
	}
	return nil
}

// MoveInRanking puts a completed save directly between two others of its type by hand. The other
// moved saves keep their spot: every move of the type is written again from the new order (see
// ranking.MovesFor). Returns the new ranking.
func MoveInRanking(ctx context.Context, in MoveInput) (*Ranking, error) {
	if in.AboveID == nil && in.BelowID == nil {
		return nil, ErrInvalid.Withf("give the item to go below, above, or both")
	}
	ids := []uint{in.ID}
	for _, n := range []*uint{in.AboveID, in.BelowID} {
		if n != nil {
			if slices.Contains(ids, *n) {
				return nil, ErrInvalid.Withf("move between two other items")
			}
			ids = append(ids, *n)
		}
	}
	var rows []struct {
		ID     uint
		Type   mediatype.Type
		Status MediaStatus
	}
	if err := saves(ctx).Where("user_media.id IN ?", ids).
		Select("user_media.id AS id, media_items.type AS type, user_media.status AS status").
		Scan(&rows).Error; err != nil {
		return nil, err
	}
	if len(rows) != len(ids) {
		return nil, database.ErrNotFound
	}
	t := rows[0].Type
	for _, r := range rows {
		if r.Type != t {
			return nil, ErrInvalid.Withf("move among items of the same type")
		}
		if r.Status != MediaStatusCompleted {
			return nil, ErrInvalid.Withf("only completed items can be ranked")
		}
	}
	db := database.From(ctx)
	if err := database.XactLock(ctx, db, "media-rank-moves", string(t)); err != nil {
		return nil, err
	}
	f, err := fitType(ctx, t)
	if err != nil {
		return nil, err
	}
	order, moved := f.order()
	item := f.index[in.ID]
	order = slices.DeleteFunc(order, func(i int) bool { return i == item })
	at := len(order)
	if in.AboveID != nil {
		above := f.index[*in.AboveID]
		if k := slices.Index(order, above); k >= 0 {
			at = k + 1
		} else {
			order = append(order, above)
			at = len(order)
		}
	} else if k := slices.Index(order, f.index[*in.BelowID]); k >= 0 {
		at = k
	}
	order = slices.Insert(order, at, item)
	if in.AboveID == nil {
		if below := f.index[*in.BelowID]; !slices.Contains(order, below) {
			order = append(order, below)
		}
	} else if in.BelowID != nil {
		if below := f.index[*in.BelowID]; !slices.Contains(order, below) {
			order = slices.Insert(order, at+1, below)
		}
	}

	var write []MediaRankMove
	for _, mv := range ranking.MovesFor(order, func(i int) bool { return i == item || moved[i] }) {
		row := MediaRankMove{MovedID: f.entries[mv.Item].ID}
		if mv.Above >= 0 {
			row.AboveID = &f.entries[mv.Above].ID
		}
		if mv.Below >= 0 {
			row.BelowID = &f.entries[mv.Below].ID
		}
		write = append(write, row)
	}
	saveIDs := make([]uint, len(f.entries))
	for i, e := range f.entries {
		saveIDs[i] = e.ID
	}
	if err := db.Scopes(database.Owned(ctx)).Where("moved_id IN ?", saveIDs).Delete(&MediaRankMove{}).Error; err != nil {
		return nil, err
	}
	if len(write) > 0 {
		if err := db.Omit(clause.Associations).Create(&write).Error; err != nil {
			return nil, err
		}
	}
	return GetRanking(ctx, string(t))
}

// ClearMove undoes the caller's manual move of save id, leaving its place to its answers.
func ClearMove(ctx context.Context, id uint) error {
	return database.From(ctx).Scopes(database.Owned(ctx)).Where("moved_id = ?", id).Delete(&MediaRankMove{}).Error
}
