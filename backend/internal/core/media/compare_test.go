package media

import (
	"context"
	"errors"
	"testing"

	"be-simpletracker/internal/database"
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
	alice, bob := ctxFor(db, 1), ctxFor(db, 2)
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
	if r, _ = GetRanking(ctx, "game"); r.Comparisons != 0 || r.Items[0].Score != 0 {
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
	if len(r.Items) != 1 || r.Comparisons != 0 {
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
