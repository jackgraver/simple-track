package media

import (
	"context"
	"slices"
	"strings"
	"time"

	"be-simpletracker/internal/core/media/mediatype"
	"be-simpletracker/internal/core/media/ranking"
	"be-simpletracker/internal/database"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type ComparisonOutcome string

const (
	OutcomeLeft  ComparisonOutcome = "left"
	OutcomeRight ComparisonOutcome = "right"
	OutcomeTie   ComparisonOutcome = "tie"
)

var comparisonOutcomes = []ComparisonOutcome{OutcomeLeft, OutcomeRight, OutcomeTie}

// MediaComparison is one answer to "which did you prefer?" between two of the user's saves
// (user_media ids).
type MediaComparison struct {
	gorm.Model
	database.Owner
	LeftID  uint              `gorm:"not null"`
	RightID uint              `gorm:"not null"`
	Outcome ComparisonOutcome `gorm:"type:varchar(8);not null"`
}

func (MediaComparison) TableName() string { return "media_comparisons" }

type ComparisonInput struct {
	LeftID  uint              `json:"left_id" binding:"required"`
	RightID uint              `json:"right_id" binding:"required"`
	Outcome ComparisonOutcome `json:"outcome" binding:"required"`
}

type ComparisonSide struct {
	ID       uint           `json:"id"`
	Title    string         `json:"title"`
	CoverURL string         `json:"cover_url"`
	Type     mediatype.Type `json:"type"`
}

type ComparisonEntry struct {
	ID        uint              `json:"id"`
	CreatedAt time.Time         `json:"created_at"`
	Outcome   ComparisonOutcome `json:"outcome"`
	Left      ComparisonSide    `json:"left"`
	Right     ComparisonSide    `json:"right"`
}

// RankedEntry is a save in a ranking. Score is the fitted log-strength (0 = the average item;
// +1 against 0 is preferred about 3 times in 4, ties aside), SD its uncertainty, Tier counts
// from 0 at the top. Points is the 1-10 score from the type's anchors (nil until it has one),
// PointsSD its uncertainty (0 for an anchor itself).
type RankedEntry struct {
	Entry
	Rank        int      `json:"rank"`
	Score       float64  `json:"score"`
	SD          float64  `json:"sd"`
	Tier        int      `json:"tier"`
	Comparisons int      `json:"comparisons"`
	Points      *float64 `json:"points"`
	PointsSD    float64  `json:"points_sd"`
	// Moved is true when the user put this item where it is by hand.
	Moved bool `json:"moved"`
}

// Ranking is the caller's completed saves of one type: Items have at least one answer or manual
// move and are ranked, Unplaced have neither yet (most recently finished first).
type Ranking struct {
	Type        mediatype.Type `json:"type"`
	Items       []RankedEntry  `json:"items"`
	Unplaced    []Entry        `json:"unplaced"`
	Comparisons int            `json:"comparisons"`
	// TieRate is the fitted chance of "about the same" between two equally liked items.
	TieRate float64 `json:"tie_rate"`
	// SuggestedAnchors is ranked saves worth giving a score: spread over the ranking and
	// well compared, while the type has fewer than suggestAnchorsUntil anchors.
	SuggestedAnchors []uint `json:"suggested_anchors"`
}

// SavePair is two save ids in either order, for the skip list of NextComparison.
type SavePair [2]uint

func parseType(raw string) (mediatype.Type, error) {
	t := mediatype.Type(raw)
	if !slices.Contains(mediatype.All, t) {
		return "", ErrInvalid.Withf("unknown type %q", raw)
	}
	return t, nil
}

// fitted is the model for one type: the eligible saves (model index = slice index), the live
// comparisons among them and the manual moves that still hold.
type fitted struct {
	entries []Entry
	index   map[uint]int
	comps   []MediaComparison
	cs      []ranking.Comparison
	moves   []ranking.Move
	model   ranking.Model
}

func fitType(ctx context.Context, t mediatype.Type) (*fitted, error) {
	var entries []Entry
	if err := saves(ctx).Where("media_items.type = ? AND user_media.status = ?", t, MediaStatusCompleted).
		Order("user_media.id").Select(entryColumns).Scan(&entries).Error; err != nil {
		return nil, err
	}
	f := &fitted{entries: entries, index: make(map[uint]int, len(entries))}
	ids := make([]uint, len(entries))
	for i, e := range entries {
		f.index[e.ID] = i
		ids[i] = e.ID
	}
	if len(ids) > 1 {
		if err := database.From(ctx).Scopes(database.Owned(ctx)).
			Where("left_id IN ? AND right_id IN ?", ids, ids).
			Order("id").Find(&f.comps).Error; err != nil {
			return nil, err
		}
	}
	cs := make([]ranking.Comparison, len(f.comps))
	for k, c := range f.comps {
		o := ranking.Tie
		switch c.Outcome {
		case OutcomeLeft:
			o = ranking.Left
		case OutcomeRight:
			o = ranking.Right
		}
		cs[k] = ranking.Comparison{A: f.index[c.LeftID], B: f.index[c.RightID], Outcome: o}
	}
	f.cs = cs
	if err := f.loadMoves(ctx, ids); err != nil {
		return nil, err
	}
	f.model = ranking.Fit(len(entries), cs)
	fillEntries(ctx, f.entries)
	return f, nil
}

// recentFirst orders saves by finish date, newest first (undated last), then title.
func recentFirst(a, b Entry) int {
	switch {
	case a.FinishedAt != nil && b.FinishedAt != nil && !a.FinishedAt.Equal(*b.FinishedAt):
		return b.FinishedAt.Compare(*a.FinishedAt)
	case a.FinishedAt != nil && b.FinishedAt == nil:
		return -1
	case a.FinishedAt == nil && b.FinishedAt != nil:
		return 1
	}
	return strings.Compare(strings.ToLower(a.Title), strings.ToLower(b.Title))
}

// order is the ranked saves, strongest first (ranking.Model.Arrange: saves with an answer, and
// those moved by hand), and which of them sit where a move put them.
func (f *fitted) order() ([]int, []bool) {
	answered := make([]bool, len(f.entries))
	for _, c := range f.cs {
		answered[c.A], answered[c.B] = true, true
	}
	return f.model.Arrange(f.cs, f.moves, answered)
}

func (f *fitted) counts() []int {
	counts := make([]int, len(f.entries))
	for _, c := range f.cs {
		counts[c.A]++
		counts[c.B]++
	}
	return counts
}

// GetRanking ranks the caller's completed saves of one type from their comparisons, strongest
// first (ranking.Model.Order: by score, never against the caller's own answers or moves).
func GetRanking(ctx context.Context, rawType string) (*Ranking, error) {
	t, err := parseType(rawType)
	if err != nil {
		return nil, err
	}
	f, err := fitType(ctx, t)
	if err != nil {
		return nil, err
	}
	return f.ranking(ctx, t)
}

func (f *fitted) ranking(ctx context.Context, t mediatype.Type) (*Ranking, error) {
	counts := f.counts()
	order, moved := f.order()
	unplaced := []Entry{}
	for i, e := range f.entries {
		if !slices.Contains(order, i) {
			unplaced = append(unplaced, e)
		}
	}
	slices.SortStableFunc(unplaced, recentFirst)
	tiers := f.model.Tiers(order)
	sds := f.model.SDs()
	items := make([]RankedEntry, len(order))
	for k, i := range order {
		items[k] = RankedEntry{
			Entry:       f.entries[i],
			Rank:        k + 1,
			Score:       f.model.Mean[i],
			SD:          sds[i],
			Tier:        tiers[k],
			Comparisons: counts[i],
			Moved:       moved[i],
		}
	}
	if anchors := f.anchors(order); len(anchors) > 0 {
		pooled, err := pooledSlope(ctx, t)
		if err != nil {
			return nil, err
		}
		if scale, ok := ranking.NewScale(anchors, pooled); ok {
			for k := range items {
				points, slope := scale.Score(items[k].Score)
				items[k].Points = &points
				if items[k].AnchorScore == nil {
					items[k].PointsSD = slope * items[k].SD
				}
			}
		}
	}
	return &Ranking{
		Type:             t,
		Items:            items,
		Unplaced:         unplaced,
		Comparisons:      len(f.comps),
		TieRate:          f.model.Nu / (2 + f.model.Nu),
		SuggestedAnchors: suggestAnchors(items),
	}, nil
}

// anchors is the scores the user gave to items in order (ranked ones), at their fitted strengths.
// A save ranked by a manual move alone is left out: its strength is only the prior.
func (f *fitted) anchors(order []int) []ranking.Anchor {
	sds := f.model.SDs()
	counts := f.counts()
	var anchors []ranking.Anchor
	for _, i := range order {
		if a := f.entries[i].AnchorScore; a != nil && counts[i] > 0 {
			anchors = append(anchors, ranking.Anchor{Strength: f.model.Mean[i], SD: sds[i], Score: float64(*a)})
		}
	}
	return anchors
}

// pooledSlope is the score-per-strength slope the other types' anchors measure (those with at
// least two ranked anchors), for t to fall back on.
func pooledSlope(ctx context.Context, t mediatype.Type) (float64, error) {
	var slopes []ranking.TypeSlope
	var others []mediatype.Type
	if err := saves(ctx).Where("media_items.type <> ? AND user_media.status = ? AND user_media.anchor_score IS NOT NULL", t, MediaStatusCompleted).
		Group("media_items.type").Having("COUNT(*) >= 2").Order("media_items.type").
		Pluck("media_items.type", &others).Error; err != nil {
		return 0, err
	}
	for _, other := range others {
		f, err := fitType(ctx, other)
		if err != nil {
			return 0, err
		}
		order, _ := f.order()
		if s, r, ok := ranking.AnchorSlope(f.anchors(order)); ok {
			slopes = append(slopes, ranking.TypeSlope{Slope: s, Reliability: r})
		}
	}
	return ranking.PooledSlope(slopes), nil
}

const suggestAnchorsUntil = 3

// suggestAnchors picks ranked items to score while the type has fewer than suggestAnchorsUntil
// anchors: for the top, middle and bottom of the ranking that no anchor covers yet, the most
// compared unanchored item near it. With two or three items that is all of them.
func suggestAnchors(items []RankedEntry) []uint {
	n := len(items)
	anchored := 0
	for _, it := range items {
		if it.AnchorScore != nil {
			anchored++
		}
	}
	if n == 0 || anchored >= suggestAnchorsUntil {
		return []uint{}
	}
	window := n / 6
	covered := func(pos int) bool {
		for k := max(pos-window, 0); k <= min(pos+window, n-1); k++ {
			if items[k].AnchorScore != nil {
				return true
			}
		}
		return false
	}
	picked := map[int]bool{}
	out := []uint{}
	for _, pos := range []int{0, (n - 1) / 2, n - 1} {
		if len(out)+anchored >= suggestAnchorsUntil || covered(pos) {
			continue
		}
		best := -1
		for k := max(pos-window, 0); k <= min(pos+window, n-1); k++ {
			if !picked[k] && (best < 0 || items[k].Comparisons > items[best].Comparisons) {
				best = k
			}
		}
		if best >= 0 {
			picked[best] = true
			out = append(out, items[best].ID)
		}
	}
	return out
}

// NextComparison picks the most informative pair of the caller's completed saves of one type
// (see ranking.Model.Next), never one in skip. nil when there is no such pair. rnd varies the
// pick among near-equal pairs and which side each item is shown on.
func NextComparison(ctx context.Context, rawType string, skip []SavePair, rnd func() float64) (*[2]Entry, error) {
	t, err := parseType(rawType)
	if err != nil {
		return nil, err
	}
	f, err := fitType(ctx, t)
	if err != nil {
		return nil, err
	}
	asked := map[ranking.Pair]int{}
	for _, c := range f.comps {
		asked[ranking.Pair{A: f.index[c.LeftID], B: f.index[c.RightID]}]++
	}
	skipped := map[ranking.Pair]bool{}
	for _, p := range skip {
		a, okA := f.index[p[0]]
		b, okB := f.index[p[1]]
		if okA && okB {
			skipped[ranking.Pair{A: min(a, b), B: max(a, b)}] = true
		}
	}
	p, ok := f.model.Next(asked, func(i, j int) bool { return !skipped[ranking.Pair{A: i, B: j}] }, rnd)
	if !ok {
		return nil, nil
	}
	pair := [2]Entry{f.entries[p.A], f.entries[p.B]}
	if rnd != nil && rnd() < 0.5 {
		pair[0], pair[1] = pair[1], pair[0]
	}
	return &pair, nil
}

// CreateComparison records an answer. Both saves must be the caller's, completed, of one type.
func CreateComparison(ctx context.Context, in ComparisonInput) (*ComparisonEntry, error) {
	if !slices.Contains(comparisonOutcomes, in.Outcome) {
		return nil, ErrInvalid.Withf("outcome must be left, right or tie")
	}
	if in.LeftID == in.RightID {
		return nil, ErrInvalid.Withf("compare two different items")
	}
	var rows []struct {
		ID     uint
		Type   mediatype.Type
		Status MediaStatus
	}
	if err := saves(ctx).Where("user_media.id IN ?", []uint{in.LeftID, in.RightID}).
		Select("user_media.id AS id, media_items.type AS type, user_media.status AS status").
		Scan(&rows).Error; err != nil {
		return nil, err
	}
	if len(rows) != 2 {
		return nil, database.ErrNotFound
	}
	if rows[0].Type != rows[1].Type {
		return nil, ErrInvalid.Withf("compare items of the same type")
	}
	if rows[0].Status != MediaStatusCompleted || rows[1].Status != MediaStatusCompleted {
		return nil, ErrInvalid.Withf("only completed items can be compared")
	}
	c := MediaComparison{LeftID: in.LeftID, RightID: in.RightID, Outcome: in.Outcome}
	if err := database.From(ctx).Omit(clause.Associations).Create(&c).Error; err != nil {
		return nil, err
	}
	return getComparison(ctx, c.ID)
}

// UpdateComparison changes the answer of one of the caller's comparisons.
func UpdateComparison(ctx context.Context, id uint, outcome ComparisonOutcome) (*ComparisonEntry, error) {
	if !slices.Contains(comparisonOutcomes, outcome) {
		return nil, ErrInvalid.Withf("outcome must be left, right or tie")
	}
	if err := database.Affected(database.From(ctx).Model(&MediaComparison{}).Scopes(database.Owned(ctx)).
		Where("id = ?", id).Update("outcome", outcome)); err != nil {
		return nil, err
	}
	return getComparison(ctx, id)
}

func DeleteComparison(ctx context.Context, id uint) error {
	return database.Affected(database.From(ctx).Scopes(database.Owned(ctx)).Delete(&MediaComparison{}, id))
}

const comparisonColumns = `media_comparisons.id AS id, media_comparisons.created_at AS created_at,
	media_comparisons.outcome AS outcome,
	lm.id AS left_id, li.title AS left_title, li.cover_url AS left_cover_url, li.type AS left_type,
	rm.id AS right_id, ri.title AS right_title, ri.cover_url AS right_cover_url, ri.type AS right_type`

type comparisonRow struct {
	ID            uint
	CreatedAt     time.Time
	Outcome       ComparisonOutcome
	LeftID        uint
	LeftTitle     string
	LeftCoverURL  string
	LeftType      mediatype.Type
	RightID       uint
	RightTitle    string
	RightCoverURL string
	RightType     mediatype.Type
}

// comparisons is the caller's live comparisons whose saves and catalog entries are all live.
func comparisons(ctx context.Context) *gorm.DB {
	return database.From(ctx).Model(&MediaComparison{}).Scopes(database.Owned(ctx)).
		Joins("JOIN user_media lm ON lm.id = media_comparisons.left_id AND lm.deleted_at IS NULL").
		Joins("JOIN media_items li ON li.id = lm.media_item_id AND li.deleted_at IS NULL").
		Joins("JOIN user_media rm ON rm.id = media_comparisons.right_id AND rm.deleted_at IS NULL").
		Joins("JOIN media_items ri ON ri.id = rm.media_item_id AND ri.deleted_at IS NULL")
}

func (r comparisonRow) entry() ComparisonEntry {
	return ComparisonEntry{
		ID:        r.ID,
		CreatedAt: r.CreatedAt,
		Outcome:   r.Outcome,
		Left:      ComparisonSide{ID: r.LeftID, Title: r.LeftTitle, CoverURL: r.LeftCoverURL, Type: r.LeftType},
		Right:     ComparisonSide{ID: r.RightID, Title: r.RightTitle, CoverURL: r.RightCoverURL, Type: r.RightType},
	}
}

func getComparison(ctx context.Context, id uint) (*ComparisonEntry, error) {
	var rows []comparisonRow
	if err := comparisons(ctx).Where("media_comparisons.id = ?", id).Select(comparisonColumns).Scan(&rows).Error; err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return nil, database.ErrNotFound
	}
	e := rows[0].entry()
	return &e, nil
}

const comparisonHistoryLimit = 200

// ListComparisons is the caller's answers, newest first, optionally for one type.
func ListComparisons(ctx context.Context, rawType string) ([]ComparisonEntry, error) {
	q := comparisons(ctx)
	if rawType != "" {
		t, err := parseType(rawType)
		if err != nil {
			return nil, err
		}
		q = q.Where("li.type = ?", t)
	}
	var rows []comparisonRow
	if err := q.Order("media_comparisons.created_at DESC, media_comparisons.id DESC").
		Limit(comparisonHistoryLimit).Select(comparisonColumns).Scan(&rows).Error; err != nil {
		return nil, err
	}
	out := make([]ComparisonEntry, len(rows))
	for i, r := range rows {
		out[i] = r.entry()
	}
	return out, nil
}
