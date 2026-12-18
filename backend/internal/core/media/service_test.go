package media

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"be-simpletracker/internal/database"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

func setupTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(&MediaItem{}, &UserMedia{}, &MediaComparison{}, &MediaRankMove{}); err != nil {
		t.Fatal(err)
	}
	return db
}

// ctxFor is a context acting as user id with no request transaction (module tests on SQLite).
func ctxFor(db *gorm.DB, id uint) context.Context {
	return database.WithIdentity(database.WithDB(context.Background(), db), database.Identity{UserID: id})
}

func decode(t *testing.T, raw string) MediaInput {
	t.Helper()
	var in MediaInput
	if err := json.Unmarshal([]byte(raw), &in); err != nil {
		t.Fatal(err)
	}
	return in
}

func decodePersonal(t *testing.T, raw string) PersonalInput {
	t.Helper()
	var in PersonalInput
	if err := json.Unmarshal([]byte(raw), &in); err != nil {
		t.Fatal(err)
	}
	return in
}

func decodeCatalog(t *testing.T, raw string) CatalogInput {
	t.Helper()
	var in CatalogInput
	if err := json.Unmarshal([]byte(raw), &in); err != nil {
		t.Fatal(err)
	}
	return in
}

// create is CreateMedia without the created flag, for tests that don't care.
func create(ctx context.Context, in MediaInput) (*Entry, error) {
	e, _, err := CreateMedia(ctx, in, now)
	return e, err
}

var now = time.Date(2026, time.November, 15, 14, 30, 0, 0, time.Local)

func TestCreateDefaultsToPlannedAndRequiresTypeAndTitle(t *testing.T) {
	db := setupTestDB(t)
	item, err := create(ctxFor(db, 1), decode(t, `{"type":"movie","title":"  Heat  ","release_year":1995}`))
	if err != nil {
		t.Fatal(err)
	}
	if item.Status != MediaStatusPlanned || item.Title != "Heat" || *item.ReleaseYear != 1995 {
		t.Fatalf("unexpected item: %+v", item)
	}
	for _, raw := range []string{`{"title":"x"}`, `{"type":"movie"}`, `{"type":"vhs","title":"x"}`, `{"type":"movie","title":"   "}`} {
		if _, err := create(ctxFor(db, 1), decode(t, raw)); !errors.Is(err, ErrInvalid) {
			t.Errorf("%s: expected ErrInvalid, got %v", raw, err)
		}
	}
}

func TestRatingValidation(t *testing.T) {
	db := setupTestDB(t)
	for raw, ok := range map[string]bool{
		`0.5`: true, `3`: true, `4.5`: true, `5`: true,
		`0`: false, `5.5`: false, `3.3`: false, `-1`: false,
	} {
		_, err := create(ctxFor(db, 1), decode(t, `{"type":"book","title":"x","rating":`+raw+`}`))
		if ok && err != nil {
			t.Errorf("rating %s: unexpected error %v", raw, err)
		}
		if !ok && !errors.Is(err, ErrInvalid) {
			t.Errorf("rating %s: expected ErrInvalid, got %v", raw, err)
		}
	}
}

func TestPatchOmittedVsNull(t *testing.T) {
	db := setupTestDB(t)
	item, err := create(ctxFor(db, 1), decode(t, `{"type":"movie","title":"Heat","rating":4.5,"cover_url":"http://x/y.jpg"}`))
	if err != nil {
		t.Fatal(err)
	}
	item, err = UpdateMedia(ctxFor(db, 1), item.ID, decodePersonal(t, `{"review":"great"}`), now)
	if err != nil {
		t.Fatal(err)
	}
	if item.Rating == nil || *item.Rating != 4.5 || item.CoverURL == "" || item.Review != "great" {
		t.Fatalf("omitted fields should be untouched: %+v", item)
	}
	item, err = UpdateMedia(ctxFor(db, 1), item.ID, decodePersonal(t, `{"rating":null}`), now)
	if err != nil {
		t.Fatal(err)
	}
	cat, err := UpdateCatalog(ctxFor(db, 1), item.MediaItemID, decodeCatalog(t, `{"cover_url":null}`))
	if err != nil {
		t.Fatal(err)
	}
	if item.Rating != nil || cat.CoverURL != "" {
		t.Fatalf("null should clear fields: %+v", item)
	}
	if _, err := UpdateCatalog(ctxFor(db, 1), item.MediaItemID, decodeCatalog(t, `{"title":null}`)); !errors.Is(err, ErrInvalid) {
		t.Fatalf("expected ErrInvalid for null title, got %v", err)
	}
}

func TestStatusTransitionsFillDates(t *testing.T) {
	db := setupTestDB(t)
	today := time.Date(2026, time.November, 15, 0, 0, 0, 0, time.Local)
	item, err := create(ctxFor(db, 1), decode(t, `{"type":"book","title":"Dune","length":600}`))
	if err != nil {
		t.Fatal(err)
	}
	item, err = UpdateMedia(ctxFor(db, 1), item.ID, decodePersonal(t, `{"status":"in_progress"}`), now)
	if err != nil {
		t.Fatal(err)
	}
	if item.StartedAt == nil || !item.StartedAt.Equal(today) {
		t.Fatalf("expected started_at today, got %v", item.StartedAt)
	}
	item, err = UpdateMedia(ctxFor(db, 1), item.ID, decodePersonal(t, `{"status":"completed"}`), now)
	if err != nil {
		t.Fatal(err)
	}
	if item.FinishedAt == nil || !item.FinishedAt.Equal(today) || item.TimesConsumed != 1 || item.Progress == nil || *item.Progress != 600 {
		t.Fatalf("completion defaults not applied: %+v", item)
	}

	// Explicit dates win over defaults.
	other, err := create(ctxFor(db, 1), decode(t, `{"type":"movie","title":"Alien","status":"completed","finished_at":"2020-05-01"}`))
	if err != nil {
		t.Fatal(err)
	}
	if other.FinishedAt.Year() != 2020 {
		t.Fatalf("explicit finished_at overwritten: %v", other.FinishedAt)
	}

	if _, err := UpdateMedia(ctxFor(db, 1), other.ID, decodePersonal(t, `{"started_at":"2021-01-01"}`), now); !errors.Is(err, ErrInvalid) {
		t.Fatalf("expected finished-before-started error, got %v", err)
	}
	if _, err := UpdateMedia(ctxFor(db, 1), other.ID, decodePersonal(t, `{"started_at":"01/02/2020"}`), now); !errors.Is(err, ErrInvalid) {
		t.Fatalf("expected bad date error, got %v", err)
	}
}

func TestListFiltersAndSorts(t *testing.T) {
	db := setupTestDB(t)
	for _, raw := range []string{
		`{"type":"movie","title":"Heat","creator":"Michael Mann","status":"completed","rating":4.5,"favorite":true}`,
		`{"type":"movie","title":"Alien","creator":"Ridley Scott","status":"completed","rating":5}`,
		`{"type":"book","title":"Dune","creator":"Frank Herbert"}`,
		`{"type":"tv","title":"The Wire","status":"in_progress"}`,
	} {
		if _, err := create(ctxFor(db, 1), decode(t, raw)); err != nil {
			t.Fatal(err)
		}
	}
	titles := func(items []Entry) []string {
		out := []string{}
		for _, i := range items {
			out = append(out, i.Title)
		}
		return out
	}
	cases := []struct {
		name   string
		filter ListFilter
		want   []string
	}{
		{"movies by rating", ListFilter{Type: "movie", Sort: "rating"}, []string{"Alien", "Heat"}},
		{"planned", ListFilter{Statuses: []string{"planned"}}, []string{"Dune"}},
		{"several statuses", ListFilter{Statuses: []string{"planned", "in_progress"}, Sort: "title"}, []string{"Dune", "The Wire"}},
		{"favorites", ListFilter{Favorite: ptr(true)}, []string{"Heat"}},
		{"title sort", ListFilter{Sort: "title"}, []string{"Alien", "Dune", "Heat", "The Wire"}},
	}
	for _, tc := range cases {
		items, err := ListMedia(ctxFor(db, 1), tc.filter)
		if err != nil {
			t.Fatalf("%s: %v", tc.name, err)
		}
		got := titles(items)
		if len(got) != len(tc.want) {
			t.Fatalf("%s: got %v want %v", tc.name, got, tc.want)
		}
		for i := range got {
			if got[i] != tc.want[i] {
				t.Fatalf("%s: got %v want %v", tc.name, got, tc.want)
			}
		}
	}
	if _, err := ListMedia(ctxFor(db, 1), ListFilter{Sort: "bogus"}); !errors.Is(err, ErrInvalid) {
		t.Fatalf("expected ErrInvalid for bad sort, got %v", err)
	}

	stats, err := GetMediaStats(ctxFor(db, 1), now)
	if err != nil {
		t.Fatal(err)
	}
	if stats.Total != 4 || stats.ByType["movie"] != 2 || stats.ByStatus["completed"] != 2 || stats.CompletedThisYear != 2 {
		t.Fatalf("unexpected stats: %+v", stats)
	}
	month := now.Month() - 1
	if stats.CompletedByMonth[month] != 2 || stats.CompletedByType["movie"] != 2 || stats.PlannedByType["book"] != 1 || len(stats.PlannedByType) != 1 {
		t.Fatalf("unexpected breakdowns: %+v", stats)
	}
	if stats.AverageRating == nil || *stats.AverageRating != 4.75 {
		t.Fatalf("unexpected average rating: %v", stats.AverageRating)
	}
}

func TestDeleteMissing(t *testing.T) {
	db := setupTestDB(t)
	if err := DeleteMedia(ctxFor(db, 1), 99); !errors.Is(err, gorm.ErrRecordNotFound) {
		t.Fatalf("expected not found, got %v", err)
	}
}

func ptr[T any](v T) *T { return &v }

func plannedOrder(t *testing.T, ctx context.Context) []string {
	t.Helper()
	items, err := ListMedia(ctx, ListFilter{Statuses: []string{"planned"}, Sort: "priority"})
	if err != nil {
		t.Fatal(err)
	}
	titles := make([]string, len(items))
	for i, it := range items {
		titles[i] = it.Title
	}
	return titles
}

func TestPlannedPriority(t *testing.T) {
	db := setupTestDB(t)
	ctx := ctxFor(db, 1)
	ids := map[string]uint{}
	for _, title := range []string{"A", "B", "C", "D"} {
		e, err := create(ctx, decode(t, `{"type":"movie","title":"`+title+`"}`))
		if err != nil {
			t.Fatal(err)
		}
		ids[title] = e.ID
	}
	// Another user's list is separate.
	if _, err := create(ctxFor(db, 2), decode(t, `{"type":"movie","title":"Other"}`)); err != nil {
		t.Fatal(err)
	}
	same := func(got []string, want ...string) {
		t.Helper()
		if len(got) != len(want) {
			t.Fatalf("order = %v, want %v", got, want)
		}
		for i := range got {
			if got[i] != want[i] {
				t.Fatalf("order = %v, want %v", got, want)
			}
		}
	}
	same(plannedOrder(t, ctx), "A", "B", "C", "D") // new saves go to the bottom

	if err := ReorderPlanned(ctx, []uint{ids["C"], ids["A"], ids["D"], ids["B"]}); err != nil {
		t.Fatal(err)
	}
	same(plannedOrder(t, ctx), "C", "A", "D", "B")

	// A subset (a filtered view) swaps among its own places: C and D hold places 1 and 3.
	if err := ReorderPlanned(ctx, []uint{ids["D"], ids["C"]}); err != nil {
		t.Fatal(err)
	}
	same(plannedOrder(t, ctx), "D", "A", "C", "B")

	// Leaving planned drops the rank; coming back goes to the bottom.
	if e, err := UpdateMedia(ctx, ids["D"], decodePersonal(t, `{"status":"in_progress"}`), now); err != nil || e.Priority != nil {
		t.Fatalf("in_progress: %+v %v", e, err)
	}
	same(plannedOrder(t, ctx), "A", "C", "B")
	if _, err := UpdateMedia(ctx, ids["D"], decodePersonal(t, `{"status":"planned"}`), now); err != nil {
		t.Fatal(err)
	}
	same(plannedOrder(t, ctx), "A", "C", "B", "D")
	// Other edits keep the place.
	if _, err := UpdateMedia(ctx, ids["A"], decodePersonal(t, `{"favorite":true}`), now); err != nil {
		t.Fatal(err)
	}
	same(plannedOrder(t, ctx), "A", "C", "B", "D")

	other, _ := ListMedia(ctxFor(db, 2), ListFilter{Statuses: []string{"planned"}})
	for _, bad := range [][]uint{nil, {ids["A"], ids["A"]}, {other[0].ID}, {999}} {
		if err := ReorderPlanned(ctx, bad); !errors.Is(err, ErrInvalid) {
			t.Errorf("%v: expected ErrInvalid, got %v", bad, err)
		}
	}
	if _, err := UpdateMedia(ctx, ids["B"], decodePersonal(t, `{"status":"completed"}`), now); err != nil {
		t.Fatal(err)
	}
	if err := ReorderPlanned(ctx, []uint{ids["B"]}); !errors.Is(err, ErrInvalid) {
		t.Errorf("non-planned id: expected ErrInvalid, got %v", err)
	}
}
