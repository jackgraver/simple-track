package search_test

import (
	"context"
	"slices"
	"testing"

	"be-simpletracker/internal/database"
	"be-simpletracker/internal/database/pgtest"
	"be-simpletracker/internal/search"

	"gorm.io/gorm"
)

// Ranking tests run on Postgres (TEST_DATABASE_URL; `./bin/dev test`): pg_trgm and unaccent come
// from migration 0025, so the database is a migrated one. They search a scratch table, not a
// module's, so they pin the pipeline itself.

type thing struct {
	ID      uint
	Name    string
	Creator *string
	UserID  uint
	Uses    int
}

func (thing) TableName() string { return "search_things" }

const alice, bob = 1, 2

var thingSpec = search.Spec{
	ID:   "search_things.id",
	Name: "search_things.name",
	Fields: []search.Field{
		{Column: "search_things.name", Weight: 1},
		{Column: "search_things.creator", Weight: 0.6},
	},
	Boost:  "LEAST(0.3, 0.08 * ln(1 + search_things.uses))",
	Browse: "search_things.uses DESC, search_things.name ASC",
}

func setup(t *testing.T, rows []thing) *gorm.DB {
	t.Helper()
	db := pgtest.Open(t, pgtest.Migrated(t, "search"))
	if err := db.Exec(`CREATE TABLE search_things (
		id serial PRIMARY KEY, name text NOT NULL, creator text, user_id bigint NOT NULL, uses int NOT NULL DEFAULT 0)`).Error; err != nil {
		t.Fatal(err)
	}
	for i := range rows {
		if rows[i].UserID == 0 {
			rows[i].UserID = alice
		}
	}
	if len(rows) > 0 {
		if err := db.Create(&rows).Error; err != nil {
			t.Fatal(err)
		}
	}
	return db
}

func names(t *testing.T, db *gorm.DB, uid uint, q search.Query) []string {
	t.Helper()
	ctx := database.WithIdentity(context.Background(), database.Identity{UserID: uid})
	base := db.Model(&thing{}).Scopes(database.Owned(ctx))
	res, err := search.Run(ctx, base, thingSpec, q)
	if err != nil {
		t.Fatalf("Run(%+v): %v", q, err)
	}
	out := []string{}
	for _, h := range res.Hits {
		out = append(out, h.Name)
	}
	return out
}

func str(s string) *string { return &s }

func TestRun_ranking(t *testing.T) {
	db := setup(t, []thing{
		{Name: "Bench Press"},
		{Name: "Incline Bench Press"},
		{Name: "Close-Grip Bench Press"},
		{Name: "Leg Press"},
		{Name: "Dumbbell Curl"},
		{Name: "Barbell Curl"},
		{Name: "Hammer Curls"},
		{Name: "Curl"},
		{Name: "Chicken Breast"},
		{Name: "Chickpeas"},
		{Name: "Kitchen Roll"},
		{Name: "French Fries"},
		{Name: "Crème brûlée"},
		{Name: "Eggs"},
		{Name: "Egg Whites"},
		{Name: "Greek Yogurt"},
		{Name: "Berry Smoothie"},
		{Name: "100% Whey"},
		{Name: "500g Oats"},
		{Name: "a_c"},
		{Name: "abc"},
		{Name: "Heat", Creator: str("Michael Mann")},
		{Name: "Mannequin"},
		{Name: "Squat"},
		{Name: "Front Squat", Uses: 40},
		{Name: "Back Squat"},
		{Name: "Leg Curl"},
		{Name: "Alien", Creator: str("Ridley Scott")},
		{Name: "Cross Rail"},
		{Name: "Curb Appeal"},
		{Name: "Cereal"},
		{Name: "Carnivalesque Lull"},
		{Name: "Oak Bark"},
		{Name: "Oats"},
	})
	cases := []struct {
		name string
		q    string
		// want is the expected head of the result in order; absent must not appear at all.
		want   []string
		absent []string
		// has must appear somewhere; each pair in before must both appear, the first one higher.
		has    []string
		before [][2]string
	}{
		{"typo", "chiken", []string{"Chicken Breast"}, []string{"Kitchen Roll"}, nil, nil},
		{"typo in one of two words", "dumbell curl", []string{"Dumbbell Curl"}, []string{"Barbell Curl", "Hammer Curls"}, nil, nil},
		{"word order", "press bench", []string{"Bench Press"}, []string{"Leg Press"}, nil, nil},
		{"exact beats prefix beats word prefix", "curl", []string{"Curl", "Leg Curl", "Barbell Curl", "Dumbbell Curl", "Hammer Curls"}, nil, nil, nil},
		{"prefix first", "bench", []string{"Bench Press"}, []string{"French Fries"}, nil, nil},
		{"accents", "creme brulee", []string{"Crème brûlée"}, nil, nil, nil},
		{"accented query", "crème", []string{"Crème brûlée"}, nil, nil, nil},
		{"case", "CHICKEN", []string{"Chicken Breast"}, nil, nil, nil},
		{"plural query finds singular", "berries", []string{"Berry Smoothie"}, nil, nil, nil},
		{"plural query, exact singular", "egg", []string{"Eggs", "Egg Whites"}, nil, nil, nil},
		{"short query is a word prefix, shorter first", "ch", []string{"Chickpeas", "Chicken Breast"}, []string{"Kitchen Roll", "Crème brûlée"}, nil, nil},
		{"one letter", "y", []string{"Greek Yogurt"}, []string{"Berry Smoothie"}, nil, nil},
		{"percent is literal", "100%", []string{"100% Whey"}, []string{"500g Oats"}, nil, nil},
		{"lone percent matches nothing", "%", []string{}, []string{"Bench Press", "500g Oats"}, nil, nil},
		{"underscore is literal", "a_c", []string{"a_c"}, []string{"abc"}, nil, nil},
		{"backslash is literal", `a\c`, []string{}, []string{"abc", "a_c"}, nil, nil},
		{"second field, weighted lower", "mann", []string{"Mannequin", "Heat"}, nil, nil, nil},
		{"usage boost breaks ties", "squat", []string{"Squat", "Front Squat", "Back Squat"}, nil, nil, nil},
		{"no match", "zzzz", []string{}, []string{"Bench Press"}, nil, nil},

		// Abbreviations: the token's letters in order within one word starting with its first
		// letter; ranked by how much of the word they cover, then by shortness.
		{"abbreviation", "crl", []string{"Curl", "Leg Curl"}, []string{"Cross Rail", "Carnivalesque Lull"},
			[]string{"Dumbbell Curl", "Barbell Curl", "Hammer Curls", "Cereal"},
			[][2]string{{"Dumbbell Curl", "Hammer Curls"}, {"Dumbbell Curl", "Cereal"}}},
		{"abbreviation, long word", "dmbl", []string{"Dumbbell Curl"}, []string{"Barbell Curl"}, nil, nil},
		{"two abbreviations, any order", "bch prss", []string{"Bench Press"}, []string{"Leg Press", "Back Squat"},
			[]string{"Incline Bench Press", "Close-Grip Bench Press"}, nil},
		{"abbreviation with a vowel is not one", "sat", []string{}, []string{"Squat", "Back Squat", "Front Squat"}, nil, nil},
		// Short-word typos: edit distance 1 for 4-5 letters, 2 for 6+, same first letter.
		{"short typo", "sqat", nil, []string{"Bench Press"}, []string{"Squat", "Front Squat", "Back Squat"}, nil},
		{"short typo, missing letter", "alen", []string{"Alien"}, nil, nil, nil},
		{"short typo in second field", "rdley", []string{"Alien"}, nil, nil, nil},
		{"long typo, two edits", "chickpes", []string{"Chickpeas"}, nil, nil, nil},
		// Loose matches never outrank primary ones.
		{"primary matches first", "curl", []string{"Curl"}, nil,
			[]string{"Curb Appeal"},
			[][2]string{{"Hammer Curls", "Curb Appeal"}, {"Leg Curl", "Curb Appeal"}, {"Dumbbell Curl", "Curb Appeal"}}},
		{"three-letter typo", "egs", []string{"Eggs"}, nil, nil, nil},
		{"three-letter typo needs 3 of 4 trigrams", "oat", []string{"Oats", "500g Oats"}, []string{"Oak Bark"}, nil, nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := names(t, db, alice, search.Query{Text: tc.q})
			if len(got) < len(tc.want) || !slices.Equal(got[:len(tc.want)], tc.want) {
				t.Fatalf("q=%q: got %v, want it to start with %v", tc.q, got, tc.want)
			}
			if len(tc.want) == 0 && len(tc.absent) == 0 && len(got) != 0 {
				t.Fatalf("q=%q: got %v, want none", tc.q, got)
			}
			for _, a := range tc.absent {
				if slices.Contains(got, a) {
					t.Fatalf("q=%q: got %v, must not contain %q", tc.q, got, a)
				}
			}
			for _, h := range tc.has {
				if !slices.Contains(got, h) {
					t.Fatalf("q=%q: got %v, must contain %q", tc.q, got, h)
				}
			}
			for _, p := range tc.before {
				i, j := slices.Index(got, p[0]), slices.Index(got, p[1])
				if i < 0 || j < 0 || i > j {
					t.Fatalf("q=%q: got %v, want %q above %q", tc.q, got, p[0], p[1])
				}
			}
		})
	}
}

func TestRun_scoresDescend(t *testing.T) {
	db := setup(t, []thing{{Name: "Oats"}, {Name: "Oat Milk"}, {Name: "Goat Cheese"}, {Name: "Protein Oats"}})
	ctx := database.WithIdentity(context.Background(), database.Identity{UserID: alice})
	res, err := search.Run(ctx, db.Model(&thing{}), thingSpec, search.Query{Text: "oat"})
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Hits) < 3 || res.Hits[0].Name != "Oat Milk" && res.Hits[0].Name != "Oats" {
		t.Fatalf("got %+v", res.Hits)
	}
	for i := 1; i < len(res.Hits); i++ {
		if res.Hits[i].Score > res.Hits[i-1].Score || res.Hits[i].Score <= 0 {
			t.Fatalf("scores not descending and positive: %+v", res.Hits)
		}
	}
}

// The base query's scopes are never widened: another user's rows don't match, whatever the
// query (including an OR-heavy multi-word one and the browse list).
func TestRun_ownership(t *testing.T) {
	db := setup(t, []thing{
		{Name: "Chicken Breast", UserID: alice},
		{Name: "Chicken Thigh", UserID: bob},
		{Name: "Bob's Secret Chicken", UserID: bob},
	})
	for _, q := range []string{"chicken", "chiken", "ch", "chicken thigh", "secret", "", "chkn", "chickn thgh", "thgh", "scret"} {
		got := names(t, db, alice, search.Query{Text: q})
		for _, n := range got {
			if n != "Chicken Breast" {
				t.Fatalf("q=%q: Alice sees Bob's %q (%v)", q, n, got)
			}
		}
	}
	if got := names(t, db, bob, search.Query{Text: "chicken"}); len(got) != 2 || slices.Contains(got, "Chicken Breast") {
		t.Fatalf("Bob sees %v", got)
	}
}

func TestRun_limitOffsetExcludeTotal(t *testing.T) {
	var rows []thing
	for _, n := range []string{"Apple", "Apricot", "Avocado", "Banana", "Apple Pie", "Applesauce"} {
		rows = append(rows, thing{Name: n})
	}
	db := setup(t, rows)
	ctx := database.WithIdentity(context.Background(), database.Identity{UserID: alice})
	run := func(q search.Query) search.Result {
		t.Helper()
		q.WithTotal = true
		res, err := search.Run(ctx, db.Model(&thing{}), thingSpec, q)
		if err != nil {
			t.Fatal(err)
		}
		return res
	}
	hitNames := func(r search.Result) []string {
		out := []string{}
		for _, h := range r.Hits {
			out = append(out, h.Name)
		}
		return out
	}

	all := run(search.Query{Text: "ap"})
	if all.Total != 4 || len(all.Hits) != 4 {
		t.Fatalf("ap: %v total %d", hitNames(all), all.Total)
	}
	page := run(search.Query{Text: "ap", Limit: 2, Offset: 1})
	if page.Total != 4 || !slices.Equal(hitNames(page), hitNames(all)[1:3]) {
		t.Fatalf("page: %v total %d, all %v", hitNames(page), page.Total, hitNames(all))
	}
	past := run(search.Query{Text: "ap", Offset: 10})
	if past.Total != 4 || len(past.Hits) != 0 {
		t.Fatalf("past the end: %v total %d", hitNames(past), past.Total)
	}
	ex := run(search.Query{Text: "ap", Exclude: []uint{all.Hits[0].ID, all.Hits[1].ID}})
	if ex.Total != 2 || !slices.Equal(hitNames(ex), hitNames(all)[2:]) {
		t.Fatalf("exclude: %v", hitNames(ex))
	}

	// Browse: every row in Browse order when no limit is given; limit/offset page through it.
	browse := run(search.Query{})
	if browse.Total != 6 || len(browse.Hits) != 6 || browse.Hits[0].Name != "Apple" || browse.Hits[0].Score != 0 {
		t.Fatalf("browse: %v total %d", hitNames(browse), browse.Total)
	}
	browsePage := run(search.Query{Limit: 2, Offset: 2})
	if !slices.Equal(hitNames(browsePage), hitNames(browse)[2:4]) || browsePage.Total != 6 {
		t.Fatalf("browse page: %v", hitNames(browsePage))
	}

	// A text query's limit defaults to 20 and is capped at 50.
	for i := range rows {
		rows[i].ID = 0
	}
	for range 60 {
		rows = append(rows, thing{Name: "Apple"})
	}
	many := setup(t, rows)
	for _, tc := range []struct{ limit, want int }{{0, search.DefaultLimit}, {500, search.MaxLimit}} {
		res, err := search.Run(ctx, many.Model(&thing{}), thingSpec, search.Query{Text: "apple", Limit: tc.limit})
		if err != nil {
			t.Fatal(err)
		}
		if len(res.Hits) != tc.want {
			t.Fatalf("limit %d: %d hits, want %d", tc.limit, len(res.Hits), tc.want)
		}
	}
}
