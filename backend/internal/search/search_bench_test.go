package search_test

import (
	"context"
	"fmt"
	"math/rand/v2"
	"os"
	"strings"
	"testing"

	"be-simpletracker/internal/database"
	"be-simpletracker/internal/database/pgtest"
	"be-simpletracker/internal/search"

	"gorm.io/gorm"
)

// BenchmarkRun measures Run on Postgres against synthetic exercise/food/media-like names at three
// table sizes (today's ~500 rows, 10x, 100x), with GIN trigram indexes on the scratch table (the
// real tables have none, see migration 0025). Every query asks for 20 rows and WithTotal, like the
// exercise picker, in a transaction of its own, like a request.
//
//	cd backend
//	TEST_DATABASE_URL=$(../bin/dev env | awk '/^postgres/{print $2}') \
//	  go test ./internal/search -run '^$' -bench Run -benchtime 50x
//
// Narrow it with e.g. -bench 'Run/rows=50000/q=crl$'. Without TEST_DATABASE_URL it is skipped.
// SEARCH_BENCH_EXPLAIN=1 also logs EXPLAIN (ANALYZE, BUFFERS) of each query (add -v), and
// SEARCH_BENCH_LOOSE=0 switches off the abbreviation and edit-distance rules, to compare.
func BenchmarkRun(b *testing.B) {
	if os.Getenv("SEARCH_BENCH_LOOSE") == "0" {
		defer search.SetLooseRules(false)()
	}
	queries := []struct{ name, text string }{
		{"empty", ""},
		{"1char", "c"},
		{"2char", "ch"},
		{"prefix", "bench"},
		{"exact", "chicken breast"},
		{"typo", "chiken"},
		{"abbrev", "crl"},
		{"shorttypo", "sqat"},
		{"multiword", "press bench"},
		{"garbage", "xqzvwk"},
	}
	for _, size := range []int{500, 5000, 50000} {
		b.Run(fmt.Sprintf("rows=%d", size), func(b *testing.B) {
			db := benchDB(b, size)
			ctx := database.WithIdentity(context.Background(), database.Identity{UserID: alice})
			for _, q := range queries {
				b.Run("q="+q.name, func(b *testing.B) {
					query := search.Query{Text: q.text, Limit: 20, WithTotal: true}
					// Like a request: one transaction per search (database.From).
					run := func() error {
						return db.Transaction(func(tx *gorm.DB) error {
							_, err := search.Run(ctx, tx.Model(&thing{}).Scopes(database.Owned(ctx)), thingSpec, query)
							return err
						})
					}
					if err := run(); err != nil { // warm up
						b.Fatal(err)
					}
					if os.Getenv("SEARCH_BENCH_EXPLAIN") != "" && q.text != "" {
						explain(b, db, ctx, query)
					}
					b.ResetTimer()
					for b.Loop() {
						if err := run(); err != nil {
							b.Fatal(err)
						}
					}
				})
			}
		})
	}
}

// benchDB is a migrated database with size synthetic search_things rows, indexed like the real
// searchable columns and analyzed.
func benchDB(b *testing.B, size int) *gorm.DB {
	b.Helper()
	db := pgtest.Open(b, pgtest.Migrated(b, "searchbench"))
	stmts := []string{
		`CREATE TABLE search_things (id serial PRIMARY KEY, name text NOT NULL, creator text,
			user_id bigint NOT NULL, uses int NOT NULL DEFAULT 0)`,
		`CREATE INDEX ON search_things USING gin (public.st_unaccent(lower(name)) public.gin_trgm_ops)`,
		`CREATE INDEX ON search_things USING gin (public.st_unaccent(lower(creator)) public.gin_trgm_ops)`,
	}
	for _, s := range stmts {
		if err := db.Exec(s).Error; err != nil {
			b.Fatal(err)
		}
	}
	rows := synthNames(size)
	if err := db.CreateInBatches(rows, 2000).Error; err != nil {
		b.Fatal(err)
	}
	if err := db.Exec("ANALYZE search_things").Error; err != nil {
		b.Fatal(err)
	}
	return db
}

var (
	benchExMods  = []string{"Incline", "Decline", "Seated", "Standing", "Single-Arm", "Close-Grip", "Wide-Grip", "Reverse", "Paused", "Kneeling", "Lying", "Bulgarian", "Romanian", "Sumo", "Front", "Back", "Overhead", "Lateral", "Hack", "Goblet"}
	benchEquip   = []string{"Barbell", "Dumbbell", "Cable", "Machine", "Kettlebell", "Smith", "Band", "EZ-Bar", "Landmine", "Trap-Bar"}
	benchMoves   = []string{"Bench Press", "Curl", "Squat", "Deadlift", "Row", "Lunge", "Fly", "Raise", "Extension", "Pulldown", "Pull-Up", "Shrug", "Press", "Dip", "Hip Thrust", "Calf Raise", "Leg Curl", "Crunch", "Pushdown", "Kickback"}
	benchFoodAdj = []string{"Grilled", "Roasted", "Baked", "Fried", "Steamed", "Smoked", "Organic", "Low-Fat", "Whole", "Spicy", "Sweet", "Frozen", "Fresh", "Crème", "Greek", "Wholegrain", "Unsalted", "Honey", "Garlic", "Lemon"}
	benchFoods   = []string{"Chicken Breast", "Chicken Thigh", "Salmon", "Tuna", "Beef Mince", "Turkey", "Eggs", "Oats", "Rice", "Pasta", "Broccoli", "Spinach", "Avocado", "Banana", "Apple", "Blueberries", "Yogurt", "Cheddar", "Almonds", "Peanut Butter", "Bread", "Tofu", "Lentils", "Chickpeas", "Sweet Potato", "Quinoa", "Milk", "Whey Protein", "Brûlée", "Hummus"}
	benchFoodFrm = []string{"", "", "", "Wrap", "Salad", "Bowl", "Soup", "Sandwich", "Smoothie", "Bar", "Pie", "Curry", "Stir Fry", "Skewers"}
	benchTitleW  = []string{"The", "Dark", "Night", "Star", "Alien", "Return", "Lost", "City", "Dream", "Shadow", "King", "Queen", "Last", "House", "Fire", "Ice", "Ocean", "Silent", "Empire", "Garden", "Moon", "River", "Ghost", "Iron", "Golden", "Secret", "Storm", "Wild", "Broken", "Glass", "Heat", "Blade", "Runner", "Echo", "Winter", "Summer", "Crown", "Signal", "Harbor", "Machine"}
	benchPeople  = []string{"Michael Mann", "Ridley Scott", "Ursula Le Guin", "Frank Herbert", "Hayao Miyazaki", "Denis Villeneuve", "Octavia Butler", "Kazuo Ishiguro", "Greta Gerwig", "Bong Joon-ho", "Agnès Varda", "Haruki Murakami", "Toni Morrison", "Christopher Nolan", "Sofia Coppola"}
)

// synthNames makes n deterministic names: a third exercise-like ("Incline Dumbbell Bench
// Press"), a third food-like ("Grilled Chicken Breast Wrap"), a third media-like ("The Silent
// Empire", with a creator). Names repeat at larger sizes, like real catalogs with variants.
func synthNames(n int) []thing {
	r := rand.New(rand.NewPCG(16, 2026))
	pick := func(xs []string) string { return xs[r.IntN(len(xs))] }
	out := make([]thing, n)
	for i := range out {
		var parts []string
		var creator *string
		switch i % 3 {
		case 0:
			if r.IntN(2) == 0 {
				parts = append(parts, pick(benchExMods))
			}
			if r.IntN(3) > 0 {
				parts = append(parts, pick(benchEquip))
			}
			parts = append(parts, pick(benchMoves))
		case 1:
			if r.IntN(2) == 0 {
				parts = append(parts, pick(benchFoodAdj))
			}
			parts = append(parts, pick(benchFoods))
			if f := pick(benchFoodFrm); f != "" {
				parts = append(parts, f)
			}
		default:
			for range 1 + r.IntN(3) {
				parts = append(parts, pick(benchTitleW))
			}
			c := pick(benchPeople)
			creator = &c
		}
		out[i] = thing{Name: strings.Join(parts, " "), Creator: creator, UserID: alice, Uses: r.IntN(5) * r.IntN(10)}
	}
	return out
}

// explain logs EXPLAIN (ANALYZE, BUFFERS) of the query Run sends for q.
func explain(b *testing.B, db *gorm.DB, ctx context.Context, q search.Query) {
	b.Helper()
	var stmts []string
	cb := "searchbench:capture"
	capture := func(tx *gorm.DB) {
		stmts = append(stmts, tx.Dialector.Explain(tx.Statement.SQL.String(), tx.Statement.Vars...))
	}
	// Scan runs the Row callbacks; subqueries gorm renders on the way go through Query.
	if err := db.Callback().Row().After("gorm:row").Register(cb, capture); err != nil {
		b.Fatal(err)
	}
	err := db.Transaction(func(tx *gorm.DB) error {
		_, err := search.Run(ctx, tx.Model(&thing{}).Scopes(database.Owned(ctx)), thingSpec, q)
		return err
	})
	_ = db.Callback().Row().Remove(cb)
	if err != nil || len(stmts) == 0 {
		b.Fatalf("explain: %v (%d statements)", err, len(stmts))
	}
	var plan []string
	last := stmts[len(stmts)-1]
	err = db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Exec("SET LOCAL jit = off").Error; err != nil {
			return err
		}
		return tx.Raw("EXPLAIN (ANALYZE, BUFFERS) " + last).Scan(&plan).Error
	})
	if err != nil {
		b.Fatal(err)
	}
	b.Logf("q=%q\n%s\n%s", q.Text, last, strings.Join(plan, "\n"))
}
