package media

import (
	"errors"
	"fmt"
	"testing"

	"be-simpletracker/internal/database"
	"be-simpletracker/internal/database/pgtest"
)

func ranked(t *testing.T) func(*Ranking, error) *Ranking {
	return func(r *Ranking, err error) *Ranking {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
		return r
	}
}

func TestMovesOverrideTheAnswers(t *testing.T) {
	db := setupTestDB(t)
	ctx := ctxFor(db, 1)
	a := saveAs(t, ctx, "book", "A", "completed")
	b := saveAs(t, ctx, "book", "B", "completed")
	c := saveAs(t, ctx, "book", "C", "completed")
	d := saveAs(t, ctx, "book", "D", "completed")
	for range 2 {
		answer(t, ctx, a, b, OutcomeLeft)
		answer(t, ctx, b, c, OutcomeLeft)
	}

	r := ranked(t)(MoveInRanking(ctx, MoveInput{ID: c, BelowID: ptr(a)}))
	if got := fmt.Sprint(titles(r)); got != "[C A B]" {
		t.Fatalf("after moving C to the top: %s", got)
	}
	if !r.Items[0].Moved || r.Items[1].Moved {
		t.Fatalf("moved flags %+v", r.Items)
	}

	r = ranked(t)(MoveInRanking(ctx, MoveInput{ID: d, AboveID: ptr(a), BelowID: ptr(b)}))
	if got := fmt.Sprint(titles(r)); got != "[C A D B]" || len(r.Unplaced) != 0 {
		t.Fatalf("placing unanswered D by hand: %s, unplaced %d", got, len(r.Unplaced))
	}

	r = ranked(t)(MoveInRanking(ctx, MoveInput{ID: c, AboveID: ptr(b)}))
	if got := fmt.Sprint(titles(r)); got != "[A D B C]" {
		t.Fatalf("moving C again replaces its first move: %s", got)
	}

	r = ranked(t)(MoveInRanking(ctx, MoveInput{ID: a, AboveID: ptr(b), BelowID: ptr(c)}))
	if got := fmt.Sprint(titles(r)); got[len(got)-6:] != "B A C]" {
		t.Fatalf("moving A between B and C: %s", got)
	}

	if err := ClearMove(ctx, a); err != nil {
		t.Fatal(err)
	}
	if err := ClearMove(ctx, c); err != nil {
		t.Fatal(err)
	}
	r = ranked(t)(GetRanking(ctx, "book"))
	if got := fmt.Sprint(titles(r)); got != "[A D B C]" || !r.Items[1].Moved || r.Items[0].Moved {
		t.Fatalf("after clearing A and C, D keeps its own move above B: %s", got)
	}
	if err := ClearMove(ctx, d); err != nil {
		t.Fatal(err)
	}
	r = ranked(t)(GetRanking(ctx, "book"))
	if got := fmt.Sprint(titles(r)); got != "[A B C]" || len(r.Unplaced) != 1 {
		t.Fatalf("with every move cleared the answers decide and D is unplaced again: %s %d", got, len(r.Unplaced))
	}
}

func TestMoveValidation(t *testing.T) {
	db := setupTestDB(t)
	alice, bob := ctxFor(db, 1), ctxFor(pgtest.SwitchUser(t, db, 2, false), 2)
	a := saveAs(t, alice, "book", "A", "completed")
	b := saveAs(t, alice, "book", "B", "completed")
	planned := saveAs(t, alice, "book", "P", "planned")
	movie := saveAs(t, alice, "movie", "M", "completed")
	bobs := saveAs(t, bob, "book", "Bob's", "completed")

	for name, in := range map[string]MoveInput{
		"no neighbour":  {ID: a},
		"next to self":  {ID: a, AboveID: ptr(a)},
		"same twice":    {ID: a, AboveID: ptr(b), BelowID: ptr(b)},
		"not completed": {ID: a, AboveID: ptr(planned)},
		"other type":    {ID: a, BelowID: ptr(movie)},
	} {
		if _, err := MoveInRanking(alice, in); !errors.Is(err, ErrInvalid) {
			t.Errorf("%s: %v, want ErrInvalid", name, err)
		}
	}
	if _, err := MoveInRanking(alice, MoveInput{ID: a, AboveID: ptr(bobs)}); !errors.Is(err, database.ErrNotFound) {
		t.Errorf("someone else's save: %v, want not found", err)
	}
	ranked(t)(MoveInRanking(alice, MoveInput{ID: a, BelowID: ptr(b)}))
	if err := ClearMove(bob, a); err != nil {
		t.Fatal(err)
	}
	if r := ranked(t)(GetRanking(alice, "book")); !r.Items[0].Moved {
		t.Fatalf("Bob cleared Alice's move: %+v", r.Items)
	}
}

func TestMovesWaitWhileASaveIsOutOfTheRanking(t *testing.T) {
	db := setupTestDB(t)
	ctx := ctxFor(db, 1)
	a := saveAs(t, ctx, "book", "A", "completed")
	b := saveAs(t, ctx, "book", "B", "completed")
	ranked(t)(MoveInRanking(ctx, MoveInput{ID: b, BelowID: ptr(a)}))
	if _, err := UpdateMedia(ctx, b, decodePersonal(t, `{"status":"on_hold"}`), now); err != nil {
		t.Fatal(err)
	}
	if r := ranked(t)(GetRanking(ctx, "book")); len(r.Items) != 0 || len(r.Unplaced) != 1 {
		t.Fatalf("on hold: %+v", r)
	}
	if _, err := UpdateMedia(ctx, b, decodePersonal(t, `{"status":"completed"}`), now); err != nil {
		t.Fatal(err)
	}
	if r := ranked(t)(GetRanking(ctx, "book")); fmt.Sprint(titles(r)) != "[B A]" {
		t.Fatalf("finished again: %v", titles(r))
	}
}

func TestAMoveAloneDoesNotAnchorTheScale(t *testing.T) {
	db := setupTestDB(t)
	ctx := ctxFor(db, 1)
	a := saveAs(t, ctx, "book", "A", "completed")
	b := saveAs(t, ctx, "book", "B", "completed")
	c := saveAs(t, ctx, "book", "C", "completed")
	answer(t, ctx, a, b, OutcomeLeft)
	setAnchor(t, ctx, a, 8)
	before := ranked(t)(GetRanking(ctx, "book"))

	ranked(t)(MoveInRanking(ctx, MoveInput{ID: c, AboveID: ptr(b)}))
	setAnchor(t, ctx, c, 1)
	r := ranked(t)(GetRanking(ctx, "book"))
	if fmt.Sprint(titles(r)) != "[A B C]" {
		t.Fatalf("ranking %v", titles(r))
	}
	if *r.Items[1].Points != *before.Items[1].Points {
		t.Fatalf("B scored %v with C anchored by a move alone, %v without", *r.Items[1].Points, *before.Items[1].Points)
	}
}

func TestMovingANeighbourLeavesEarlierMovesInPlace(t *testing.T) {
	db := setupTestDB(t)
	ctx := ctxFor(db, 1)
	a := saveAs(t, ctx, "movie", "A", "completed")
	b := saveAs(t, ctx, "movie", "B", "completed")
	c := saveAs(t, ctx, "movie", "C", "completed")
	d := saveAs(t, ctx, "movie", "D", "completed")
	e := saveAs(t, ctx, "movie", "E", "completed")
	for _, p := range [][2]uint{{a, b}, {b, c}, {c, d}, {d, e}} {
		answer(t, ctx, p[0], p[1], OutcomeLeft)
	}
	steps := []struct {
		in   MoveInput
		want string
	}{
		{MoveInput{ID: e, BelowID: ptr(a)}, "[E A B C D]"},
		{MoveInput{ID: a, AboveID: ptr(b), BelowID: ptr(c)}, "[E B A C D]"},
		{MoveInput{ID: d, AboveID: ptr(b), BelowID: ptr(a)}, "[E B D A C]"},
		{MoveInput{ID: c, BelowID: ptr(e)}, "[C E B D A]"},
		{MoveInput{ID: b, AboveID: ptr(a)}, "[C E D A B]"},
	}
	for _, s := range steps {
		r := ranked(t)(MoveInRanking(ctx, s.in))
		if got := fmt.Sprint(titles(r)); got != s.want {
			t.Fatalf("after moving %d: %s, want %s", s.in.ID, got, s.want)
		}
	}
}
