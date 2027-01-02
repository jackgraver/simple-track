package media

import (
	"context"
	"errors"
	"fmt"
	"math"
	"slices"
	"strings"
	"testing"

	"be-simpletracker/internal/core/media/ranking"
	"be-simpletracker/internal/database"
	"be-simpletracker/internal/database/pgtest"
)

func saveAs(t *testing.T, ctx context.Context, typ, title, status string) uint {
	t.Helper()
	e, err := create(ctx, decode(t, `{"type":"`+typ+`","title":"`+title+`","status":"`+status+`"}`))
	if err != nil {
		t.Fatal(err)
	}
	return e.ID
}

func answer(t *testing.T, ctx context.Context, left, right uint, o ComparisonOutcome) *ComparisonEntry {
	t.Helper()
	c, err := CreateComparison(ctx, ComparisonInput{LeftID: left, RightID: right, Outcome: o})
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func titles(r *Ranking) []string {
	out := make([]string, len(r.Items))
	for i, it := range r.Items {
		out[i] = it.Title
	}
	return out
}

func TestComparisonsRankCompletedSavesOfOneType(t *testing.T) {
	db := setupTestDB(t)
	ctx := ctxFor(db, 1)
	dune := saveAs(t, ctx, "book", "Dune", "completed")
	emma := saveAs(t, ctx, "book", "Emma", "completed")
	ulysses := saveAs(t, ctx, "book", "Ulysses", "completed")
	saveAs(t, ctx, "book", "Planned Book", "planned")
	saveAs(t, ctx, "movie", "Heat", "completed")

	for range 3 {
		answer(t, ctx, dune, emma, OutcomeLeft)
		answer(t, ctx, ulysses, emma, OutcomeLeft)
		answer(t, ctx, dune, ulysses, OutcomeTie)
	}
	r, err := GetRanking(ctx, "book")
	if err != nil {
		t.Fatal(err)
	}
	got := titles(r)
	if len(got) != 3 || got[2] != "Emma" || r.Comparisons != 9 {
		t.Fatalf("ranking %v (%d comparisons), want 3 completed books with Emma last", got, r.Comparisons)
	}
	if r.Items[0].Rank != 1 || r.Items[2].Comparisons != 6 || r.Items[2].Score >= 0 || r.Items[2].SD <= 0 {
		t.Fatalf("ranked entries %+v", r.Items)
	}
	if r.TieRate <= 0 || r.TieRate >= 1 {
		t.Fatalf("tie rate %v", r.TieRate)
	}
	if _, err := GetRanking(ctx, "vhs"); !errors.Is(err, ErrInvalid) {
		t.Fatalf("unknown type: %v", err)
	}
}

func TestComparisonValidation(t *testing.T) {
	db := setupTestDB(t)
	alice, bob := ctxFor(db, 1), ctxFor(pgtest.SwitchUser(t, db, 2, false), 2)
	a := saveAs(t, alice, "book", "A", "completed")
	b := saveAs(t, alice, "book", "B", "completed")
	planned := saveAs(t, alice, "book", "P", "planned")
	movie := saveAs(t, alice, "movie", "M", "completed")
	bobs := saveAs(t, bob, "book", "Bob's", "completed")

	for name, in := range map[string]ComparisonInput{
		"same item":     {a, a, OutcomeLeft},
		"bad outcome":   {a, b, "both"},
		"not completed": {a, planned, OutcomeLeft},
		"other type":    {a, movie, OutcomeLeft},
	} {
		if _, err := CreateComparison(alice, in); !errors.Is(err, ErrInvalid) {
			t.Errorf("%s: %v, want ErrInvalid", name, err)
		}
	}
	if _, err := CreateComparison(alice, ComparisonInput{a, bobs, OutcomeLeft}); !errors.Is(err, database.ErrNotFound) {
		t.Errorf("someone else's save: %v, want not found", err)
	}
	c := answer(t, alice, a, b, OutcomeLeft)
	if c.Left.Title != "A" || c.Right.Title != "B" || c.Outcome != OutcomeLeft {
		t.Fatalf("created %+v", c)
	}
	if _, err := UpdateComparison(bob, c.ID, OutcomeRight); !errors.Is(err, database.ErrNotFound) {
		t.Errorf("Bob changing Alice's answer: %v", err)
	}
	if err := DeleteComparison(bob, c.ID); !errors.Is(err, database.ErrNotFound) {
		t.Errorf("Bob deleting Alice's answer: %v", err)
	}
	if hist, _ := ListComparisons(bob, ""); len(hist) != 0 {
		t.Errorf("Bob sees %+v", hist)
	}
}

func TestComparisonsCanBeRevisited(t *testing.T) {
	db := setupTestDB(t)
	ctx := ctxFor(db, 1)
	a := saveAs(t, ctx, "game", "A", "completed")
	b := saveAs(t, ctx, "game", "B", "completed")
	c := answer(t, ctx, a, b, OutcomeLeft)

	r, _ := GetRanking(ctx, "game")
	if r.Items[0].Title != "A" {
		t.Fatalf("ranking %v", titles(r))
	}
	if updated, err := UpdateComparison(ctx, c.ID, OutcomeRight); err != nil || updated.Outcome != OutcomeRight {
		t.Fatalf("update: %+v %v", updated, err)
	}
	if r, _ = GetRanking(ctx, "game"); r.Items[0].Title != "B" {
		t.Fatalf("after changing the answer: %v", titles(r))
	}
	if err := DeleteComparison(ctx, c.ID); err != nil {
		t.Fatal(err)
	}
	if r, _ = GetRanking(ctx, "game"); r.Comparisons != 0 || len(r.Items) != 0 || len(r.Unplaced) != 2 {
		t.Fatalf("after deleting: %+v", r)
	}
	if hist, _ := ListComparisons(ctx, "game"); len(hist) != 0 {
		t.Fatalf("history %+v", hist)
	}
}

func TestLeavingCompletedTakesASaveOutOfTheRanking(t *testing.T) {
	db := setupTestDB(t)
	ctx := ctxFor(db, 1)
	a := saveAs(t, ctx, "book", "A", "completed")
	b := saveAs(t, ctx, "book", "B", "completed")
	answer(t, ctx, a, b, OutcomeLeft)
	if _, err := UpdateMedia(ctx, b, decodePersonal(t, `{"status":"on_hold"}`), now); err != nil {
		t.Fatal(err)
	}
	r, _ := GetRanking(ctx, "book")
	if len(r.Items) != 0 || len(r.Unplaced) != 1 || r.Comparisons != 0 {
		t.Fatalf("ranking %+v", r)
	}
	if err := DeleteMedia(ctx, a); err != nil {
		t.Fatal(err)
	}
	if hist, _ := ListComparisons(ctx, ""); len(hist) != 0 {
		t.Fatalf("history keeps a deleted save: %+v", hist)
	}
}

func TestNextComparison(t *testing.T) {
	db := setupTestDB(t)
	ctx := ctxFor(db, 1)
	if p, err := NextComparison(ctx, "album", nil, nil); err != nil || p != nil {
		t.Fatalf("no saves: %v %v", p, err)
	}
	a := saveAs(t, ctx, "album", "A", "completed")
	b := saveAs(t, ctx, "album", "B", "completed")
	c := saveAs(t, ctx, "album", "C", "completed")
	saveAs(t, ctx, "album", "Dropped", "dropped")
	for range 3 {
		answer(t, ctx, a, b, OutcomeLeft)
	}
	p, err := NextComparison(ctx, "album", nil, nil)
	if err != nil || p == nil {
		t.Fatalf("%v %v", p, err)
	}
	if p[0].ID != c && p[1].ID != c {
		t.Fatalf("next %s vs %s, want the uncompared C in it", p[0].Title, p[1].Title)
	}
	p, _ = NextComparison(ctx, "album", []SavePair{{a, c}, {c, b}}, nil)
	if p == nil || p[0].ID+p[1].ID != a+b {
		t.Fatalf("with C's pairs skipped: %+v", p)
	}
	if p, _ = NextComparison(ctx, "album", []SavePair{{a, c}, {c, b}, {b, a}}, nil); p != nil {
		t.Fatalf("everything skipped: %+v", p)
	}
}

func TestPlacingFindsTheSpotByBinarySearch(t *testing.T) {
	db := setupTestDB(t)
	ctx := ctxFor(db, 1)
	ids := map[string]uint{}
	for _, title := range []string{"A", "B", "C", "D", "E", "F", "G", "New"} {
		ids[title] = saveAs(t, ctx, "book", title, "completed")
	}
	saveAs(t, ctx, "book", "Planned", "planned")
	chain := "ABCDEFG"
	for k := range len(chain) - 1 {
		answer(t, ctx, ids[chain[k:k+1]], ids[chain[k+1:k+2]], OutcomeLeft)
	}
	truth := "ABCDNewEFG"
	rank := func(title string) int { return strings.Index(truth, title) }

	var asked []string
	for {
		p, err := PlaceItem(ctx, ids["New"], nil)
		if err != nil {
			t.Fatal(err)
		}
		if p.Of != 8 || p.Best < 1 || p.Worst > 8 || p.Best > p.Worst {
			t.Fatalf("placement %+v", p)
		}
		if p.Opponent == nil {
			if p.Rank != 5 || p.Above.Title != "D" || p.Below.Title != "E" || p.Answers != len(asked) {
				t.Fatalf("placed %+v after %v, want 5th between D and E", p, asked)
			}
			break
		}
		asked = append(asked, p.Opponent.Title)
		o := OutcomeLeft
		if rank(p.Opponent.Title) < rank("New") {
			o = OutcomeRight
		}
		answer(t, ctx, ids["New"], p.Opponent.ID, o)
	}
	if len(asked) > 3 {
		t.Fatalf("asked %v, want at most 3 for 7 ranked items", asked)
	}
	r, _ := GetRanking(ctx, "book")
	if got := strings.Join(titles(r), ""); got != truth {
		t.Fatalf("ranking %s, want %s", got, truth)
	}

	skipped, err := PlaceItem(ctx, ids["A"], []uint{ids["B"]})
	if err != nil || skipped.Opponent != nil || skipped.Rank != 1 {
		t.Fatalf("A already answered against B: %+v %v", skipped, err)
	}
	if _, err := PlaceItem(ctx, saveAs(t, ctx, "book", "Reading", "in_progress"), nil); err == nil {
		t.Fatal("placed a save that isn't completed")
	}
}

func TestPlacingIntoAnEmptyRankingAsksAnotherUnranked(t *testing.T) {
	db := setupTestDB(t)
	ctx := ctxFor(db, 1)
	a := saveAs(t, ctx, "movie", "A", "completed")
	b := saveAs(t, ctx, "movie", "B", "completed")
	p, err := PlaceItem(ctx, a, nil)
	if err != nil || p.Opponent == nil || p.Opponent.ID != b || p.Of != 2 {
		t.Fatalf("placement %+v %v", p, err)
	}
	if p, _ = PlaceItem(ctx, a, []uint{b}); p.Opponent != nil || p.Rank != 0 {
		t.Fatalf("only opponent skipped: %+v", p)
	}
}

func TestFirstPlacementAsksOnceAgainstTheLatestFinished(t *testing.T) {
	db := setupTestDB(t)
	ctx := ctxFor(db, 1)
	finished := func(title, date string) uint {
		id := saveAs(t, ctx, "tv", title, "completed")
		if _, err := UpdateMedia(ctx, id, decodePersonal(t, `{"finished_at":"`+date+`"}`), now); err != nil {
			t.Fatal(err)
		}
		return id
	}
	finished("Old", "2024-01-01")
	recent := finished("Recent", "2026-06-01")
	mid := finished("Mid", "2025-01-01")
	fresh := finished("Fresh", "2026-12-01")

	p, err := PlaceItem(ctx, fresh, nil)
	if err != nil || p.Opponent == nil || p.Opponent.ID != recent || p.Of != 2 {
		t.Fatalf("placement %+v %v, want one question against Recent", p, err)
	}
	if p, _ = PlaceItem(ctx, fresh, []uint{recent}); p.Opponent == nil || p.Opponent.ID != mid {
		t.Fatalf("Recent skipped: %+v, want Mid", p)
	}
	answer(t, ctx, fresh, mid, OutcomeLeft)
	if p, _ = PlaceItem(ctx, fresh, []uint{recent}); p.Opponent != nil || p.Rank != 1 || p.Below.ID != mid {
		t.Fatalf("after one answer: %+v, want done at the top", p)
	}
	r, _ := GetRanking(ctx, "tv")
	if len(r.Unplaced) != 2 || r.Unplaced[0].Title != "Recent" || r.Unplaced[1].Title != "Old" {
		t.Fatalf("unplaced %+v, want most recently finished first", r.Unplaced)
	}
}

func setAnchor(t *testing.T, ctx context.Context, id uint, score any) {
	t.Helper()
	if _, err := UpdateMedia(ctx, id, decodePersonal(t, fmt.Sprintf(`{"anchor_score":%v}`, score)), now); err != nil {
		t.Fatal(err)
	}
}

func TestAnchorsScoreTheRanking(t *testing.T) {
	db := setupTestDB(t)
	ctx := ctxFor(db, 1)
	dune := saveAs(t, ctx, "book", "Dune", "completed")
	emma := saveAs(t, ctx, "book", "Emma", "completed")
	ulysses := saveAs(t, ctx, "book", "Ulysses", "completed")
	for range 3 {
		answer(t, ctx, dune, emma, OutcomeLeft)
		answer(t, ctx, emma, ulysses, OutcomeLeft)
	}

	r, err := GetRanking(ctx, "book")
	if err != nil {
		t.Fatal(err)
	}
	if r.Items[0].Points != nil || len(r.SuggestedAnchors) != 3 {
		t.Fatalf("no anchors yet: points %v, suggested %v", r.Items[0].Points, r.SuggestedAnchors)
	}

	setAnchor(t, ctx, emma, 8)
	r, err = GetRanking(ctx, "book")
	if err != nil {
		t.Fatal(err)
	}
	top, mid, bottom := r.Items[0], r.Items[1], r.Items[2]
	if mid.Title != "Emma" || *mid.Points != 8 || mid.PointsSD != 0 {
		t.Fatalf("the anchor scores what it was given: %+v", mid)
	}
	if *top.Points <= 8 || *bottom.Points >= 8 || *bottom.Points < 8-ranking.DefaultSlope*1.5 || top.PointsSD <= 0 {
		t.Fatalf("scores around one anchor: top %v±%v, bottom %v", *top.Points, top.PointsSD, *bottom.Points)
	}
	if len(r.SuggestedAnchors) != 2 || slices.Contains(r.SuggestedAnchors, emma) {
		t.Fatalf("suggested %v", r.SuggestedAnchors)
	}

	if err := validatePersonal(&UserMedia{Status: MediaStatusCompleted, AnchorScore: new(11)}); !errors.Is(err, ErrInvalid) {
		t.Fatalf("anchor 11: %v", err)
	}
	setAnchor(t, ctx, emma, "null")
	if r, _ = GetRanking(ctx, "book"); r.Items[0].Points != nil {
		t.Fatal("points after clearing the only anchor")
	}
}

func TestOtherTypesLendTheirSlope(t *testing.T) {
	db := setupTestDB(t)
	ctx := ctxFor(db, 1)
	hi := saveAs(t, ctx, "movie", "Hi", "completed")
	lo := saveAs(t, ctx, "movie", "Lo", "completed")
	for range 4 {
		answer(t, ctx, hi, lo, OutcomeLeft)
	}
	setAnchor(t, ctx, hi, 10)
	setAnchor(t, ctx, lo, 1)
	dune := saveAs(t, ctx, "book", "Dune", "completed")
	emma := saveAs(t, ctx, "book", "Emma", "completed")
	for range 4 {
		answer(t, ctx, dune, emma, OutcomeLeft)
	}
	setAnchor(t, ctx, emma, 5)

	books, err := GetRanking(ctx, "book")
	if err != nil {
		t.Fatal(err)
	}
	movies, _ := GetRanking(ctx, "movie")
	var movieAnchors []ranking.Anchor
	for _, it := range movies.Items {
		movieAnchors = append(movieAnchors, ranking.Anchor{Strength: it.Score, SD: it.SD, Score: float64(*it.AnchorScore)})
	}
	slope, reliability, ok := ranking.AnchorSlope(movieAnchors)
	if !ok || slope <= ranking.DefaultSlope || reliability <= 0 {
		t.Fatalf("movie slope %v reliability %v", slope, reliability)
	}
	scale, _ := ranking.NewScale([]ranking.Anchor{{Strength: books.Items[1].Score, Score: 5}},
		ranking.PooledSlope([]ranking.TypeSlope{{Slope: slope, Reliability: reliability}}))
	want, _ := scale.Score(books.Items[0].Score)
	plain, _ := ranking.NewScale([]ranking.Anchor{{Strength: books.Items[1].Score, Score: 5}}, ranking.DefaultSlope)
	alone, _ := plain.Score(books.Items[0].Score)
	if got := *books.Items[0].Points; math.Abs(got-want) > 1e-6 || got <= alone {
		t.Fatalf("Dune %v, want %v from the movies' slope (alone %v)", got, want, alone)
	}
}
