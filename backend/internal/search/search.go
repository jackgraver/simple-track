// Package search is the one server-side search pipeline behind every picker (simple-track-16):
// typo-tolerant, accent-insensitive, ranked, on Postgres pg_trgm + unaccent (migration 0020).
//
// A module describes what to search with a Spec and hands Run a base query that already carries
// its scopes (database.Owned, joins, filters, GROUP BY); Run never widens it. Run returns the
// ranked row keys with a score, and the module loads its rows for those keys (keeping its own
// preloads and decoration) in that order.
//
//	base := database.From(ctx).Model(&models.Exercise{})
//	res, err := search.Run(ctx, base, spec, search.Query{Text: "dumbell curl"})
//
// Matching, per whitespace-separated token of the normalized query (trimmed, lowercased,
// unaccented; % _ and \ are literal). Primary rules:
//
//   - tokens with 1-2 letters/digits match at the start of a word of a field ("ch" finds
//     "Chicken", "BBQ Chicken");
//   - longer tokens match as a substring, or by trigram word similarity >= 0.5 (3 of 4 trigrams
//     for a 3-letter token) when a word of the field starts with the token's first letter, so
//     "chiken" finds "Chicken" but "bench" doesn't find "French Fries";
//   - every token must match some field, in any order ("press bench" finds "Bench Press");
//   - a token's naive singular ("eggs" -> "egg") is tried as well.
//
// Loose rules, for what trigrams can't see in short words (migration 0021 adds fuzzystrmatch):
//
//   - abbreviation: a 3-10 letter token with no vowel after its first letter matches a word that
//     starts with that letter, contains the token's letters in order and is at most 3x as long
//     ("crl" finds "Curl", "dmbl" "Dumbbell", "bch prss" "Bench Press"). The vowel rule is the
//     guard: people abbreviate by dropping vowels, so "sat" is a word, not an abbreviation of
//     "Squat";
//   - edit distance: a token of 4-5 letters matches a word with the same first letter within
//     Levenshtein distance 1, 6+ letters within 2 ("sqat" finds "Squat", "alen" "Alien").
//
// Ranking, per field: exact, ignoring a plural s/es (3) > prefix (2) > every token starts a word (1) > anything else (0),
// plus up to 1 for similarity (mean token word similarity, and whole-string similarity, which
// favours shorter names; for 1-2 letter tokens, shortness stands in for similarity). The field's
// weight multiplies that; a row matching every token by a primary rule scores 1 + its best field
// (> 1). A row that needed a loose rule scores at most 0.5: per token, its quality (1 for a
// primary match, 1 - d/(n+1) for edit distance d, the token's share of the word's letters for an
// abbreviation: "crl" -> "Curl" 0.75, "Cereal" 0.5), averaged, with shortness as a tiebreak. Both
// add the Spec's optional Boost (<= 0.5, so loose matches always rank below primary ones), and
// ties go to the name then the key. An empty query skips matching and returns rows in the Spec's
// Browse order (recent/frequent first) with score 0.
//
// Performance: a text query is one sequential scan (the 0020 trigram indexes can't serve it:
// every token ORs an unindexable similarity rule). Each row's fields are normalized once, cheap
// tests gate the expensive ones, and the count is a window over the same scan. BenchmarkRun
// (search_bench_test.go) measures it at 500, 5k and 50k rows; see there for how to run it.
package search

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"

	"gorm.io/gorm"
)

const (
	// DefaultLimit is the number of results for a text query when the caller asks for none.
	DefaultLimit = 20
	// MaxLimit caps a text query's limit.
	MaxLimit = 50
	// MaxBrowseLimit caps an explicit limit on an empty query (browse views page through it).
	MaxBrowseLimit = 200

	maxQueryRunes = 100
	maxTokens     = 8
)

// Field is a searchable text column.
type Field struct {
	// Column is a column reference, e.g. "exercises.name". Run matches on its lowercased,
	// unaccented text (the same text as migration 0020's st_unaccent(lower(Column)) indexes).
	Column string
	// Weight multiplies the field's score; 0 means 1.
	Weight float64
}

// Spec describes one searchable thing.
type Spec struct {
	// ID is the SQL expression of the row key returned in Hit.ID, e.g. "exercises.id" (an
	// aggregate such as "MIN(grocery_items.id)" on a grouped base).
	ID string
	// Name is the SQL expression for the tiebreak and Hit.Name, e.g. "exercises.name".
	Name string
	// Fields are matched and ranked; at least one.
	Fields []Field
	// Boost is an optional SQL expression added to a matching row's score (usage, recency).
	// Keep it within [0, 0.5] so it reorders rows within a tier, not across tiers, and loose
	// matches stay below primary ones.
	Boost     string
	BoostArgs []any
	// Browse is the ORDER BY for an empty query, e.g. "ex_usage.last_used DESC NULLS LAST,
	// exercises.name". Empty means Name then ID.
	Browse string
	// ExcludeColumn is the column Query.Exclude filters on (default ID). Must be a plain column
	// when ID is an aggregate.
	ExcludeColumn string
}

// Query is what the caller asked for.
type Query struct {
	Text string
	// Limit: a text query defaults to DefaultLimit and is capped at MaxLimit. An empty query with
	// no limit returns every row; an explicit one is capped at MaxBrowseLimit.
	Limit  int
	Offset int
	// Exclude drops rows whose ExcludeColumn is in the list (e.g. already picked).
	Exclude []uint
	// WithTotal also counts every matching row (Result.Total), before limit and offset.
	WithTotal bool
}

// Hit is one ranked row.
type Hit struct {
	ID    uint
	Name  string
	Score float64
}

// Result is Run's answer.
type Result struct {
	Hits  []Hit
	Total int64 // only with Query.WithTotal
}

// IDs returns the hits' keys in rank order.
func (r Result) IDs() []uint {
	out := make([]uint, len(r.Hits))
	for i, h := range r.Hits {
		out[i] = h.ID
	}
	return out
}

// Scores maps each hit's key to its score.
func (r Result) Scores() map[uint]float64 {
	out := make(map[uint]float64, len(r.Hits))
	for _, h := range r.Hits {
		out[h.ID] = h.Score
	}
	return out
}

// HasText reports whether q has a search text (anything but whitespace).
func (q Query) HasText() bool { return len(Tokens(q.Text)) > 0 }

// Window is the effective limit (0 = none) and offset.
func (q Query) Window() (limit, offset int) {
	limit, offset = q.Limit, max(q.Offset, 0)
	if q.HasText() {
		if limit <= 0 {
			limit = DefaultLimit
		}
		return min(limit, MaxLimit), offset
	}
	if limit <= 0 {
		return 0, offset
	}
	return min(limit, MaxBrowseLimit), offset
}

// Normalize trims, lowercases and collapses whitespace. Accents are removed in SQL (st_unaccent),
// the same way the indexed expression removes them.
func Normalize(text string) string {
	return strings.Join(Tokens(text), " ")
}

// Tokens splits the normalized query into distinct words (at most maxTokens).
func Tokens(text string) []string {
	if utf8.RuneCountInString(text) > maxQueryRunes {
		text = string([]rune(text)[:maxQueryRunes])
	}
	seen := map[string]bool{}
	var out []string
	for _, w := range strings.Fields(strings.ToLower(text)) {
		if seen[w] || len(out) == maxTokens {
			continue
		}
		seen[w] = true
		out = append(out, w)
	}
	return out
}

// Singularize is a naive English singular for one lowercase word ("berries" -> "berry",
// "eggs" -> "egg", "boxes" -> "box"); words it doesn't recognise come back unchanged.
func Singularize(w string) string {
	n := len(w)
	switch {
	case n > 4 && strings.HasSuffix(w, "ies"):
		return w[:n-3] + "y"
	case n > 4 && strings.HasSuffix(w, "oes"):
		return w[:n-2]
	case n > 4 && (strings.HasSuffix(w, "ches") || strings.HasSuffix(w, "shes") ||
		strings.HasSuffix(w, "xes") || strings.HasSuffix(w, "sses")):
		return w[:n-2]
	case n > 3 && strings.HasSuffix(w, "s") && !strings.HasSuffix(w, "ss") &&
		!strings.HasSuffix(w, "us") && !strings.HasSuffix(w, "is"):
		return w[:n-1]
	}
	return w
}

// EscapeLike makes s literal inside a LIKE pattern (backslash is Postgres' default escape).
func EscapeLike(s string) string {
	return strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(s)
}

func alnumLen(s string) int {
	n := 0
	for _, r := range s {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			n++
		}
	}
	return n
}

// wordStart is a Postgres regex matching s at the start of the string or after a non-alphanumeric
// character. QuoteMeta only escapes punctuation, which is literal after a backslash in Postgres
// advanced regexes too.
func wordStart(s string) string {
	return wordBoundary + regexp.QuoteMeta(s)
}

const (
	wordBoundary = `(^|[^[:alnum:]])`
	wordChars    = `[[:alnum:]]`
	wordEnd      = `([^[:alnum:]]|$)`
	// splitWords splits a normalized field into its words for per-word edit distance.
	splitWords = `'[^[:alnum:]]+'`
)

// sqlb collects an SQL fragment and its bind vars.
type sqlb struct {
	sb   strings.Builder
	args []any
}

func (b *sqlb) w(s string, args ...any) {
	b.sb.WriteString(s)
	b.args = append(b.args, args...)
}

func (b *sqlb) String() string { return b.sb.String() }

// normalized is a column lowercased and unaccented: the same text as migration 0020's indexed
// public.st_unaccent(lower(col)), but calling unaccent directly. st_unaccent is a SQL function
// Postgres can't inline (it wraps a STABLE function), and its per-call overhead was most of
// Run's time. Run computes this once per row and field, as n.f0, n.f1, ...
func normalized(col string) string {
	return "public.unaccent('public.unaccent'::regdictionary, lower(" + col + "))"
}

// param is a bind var normalized like the column. st_unaccent is IMMUTABLE, so Postgres folds
// it into a constant once per query.
const param = "public.st_unaccent(?)"

// term is one query word and its singular, when that differs.
type term struct {
	word, singular string
}

func (t term) variants() []string {
	if t.singular != "" {
		return []string{t.word, t.singular}
	}
	return []string{t.word}
}

func terms(tokens []string) []term {
	out := make([]term, len(tokens))
	for i, tok := range tokens {
		out[i] = term{word: tok}
		if s := Singularize(tok); s != tok && alnumLen(s) > 0 {
			out[i].singular = s
		}
	}
	return out
}

// fuzzyThreshold is the minimum pg_trgm word_similarity for a typo match. pg_trgm's default
// (0.6) misses "chiken" -> "Chicken Breast" (0.5); at 0.5 unrelated words get in ("bench" ->
// "French Fries"), so a fuzzy match must also share the token's first letter at a word start.
// A 3-letter token has only 4 trigrams, and half of them is just "a word starts with its first
// two letters" ("crl" -> "Cross Rail", "oat" -> "Oak"), so it needs 3 of 4 ("egs" -> "Eggs").
func fuzzyThreshold(w string) string {
	if alnumLen(w) == 3 {
		return "0.75"
	}
	return "0.5"
}

// trigramGuard is a cheap regex that every field with word_similarity(w, field) >= 0.5 matches
// (for tokens of 4+ letters; for 3 it misses only a word starting with the first letter plus a
// word ending in the last two): the field has a word starting with w's first two letters, or
// contains one of w's inner trigrams. Of w's n+1 padded trigrams only "  a", " ab" and "yz "
// aren't inner, so sharing half of them needs " ab" or an inner one. It runs before
// word_similarity, which costs ~10x a regex and would otherwise run on every row.
func trigramGuard(w string) string {
	r := []rune(w)
	alts := []string{wordStart(string(r[:2]))}
	for i := 0; i+3 <= len(r); i++ {
		alts = append(alts, regexp.QuoteMeta(string(r[i:i+3])))
	}
	return strings.Join(alts, "|")
}

// fuzzy: does field f match word w (3+ letters) by trigram similarity? Only called behind the
// first-letter gate in matchField.
func fuzzy(b *sqlb, f, w string) {
	b.w("("+f+" ~ "+param+" AND word_similarity("+param+", "+f+") >= "+fuzzyThreshold(w)+")", trigramGuard(w), w)
}

// Loose rules (abbreviation, short-word edit distance) rank below every primary match. They can be
// switched off to benchmark the primary rules alone (export_test.go).
var looseRules = true

const (
	abbrevMin, abbrevMax = 3, 10
	// abbrevSpan: an abbreviation's word has at most abbrevSpan letters per token letter.
	abbrevSpan = 3
	editMin    = 4
)

// isAbbrev: w can be an abbreviation: 3-10 ASCII letters, none of them a vowel after the first
// ("crl", "dmbl", "bch", "chkn"). People abbreviate by dropping vowels; a token with vowels is a
// word (or a typo of one, which the edit-distance rule handles), so "sat" doesn't find "Squat".
func isAbbrev(w string) bool {
	if len(w) < abbrevMin || len(w) > abbrevMax {
		return false
	}
	for i, c := range w {
		if c < 'a' || c > 'z' || i > 0 && strings.ContainsRune("aeiou", c) {
			return false
		}
	}
	return true
}

// abbrevRx matches a word that starts with w's first letter, contains w's letters in order and
// has at most abbrevSpan letters per token letter ("crl" -> "curl", "curls", not "cross rail" or a
// 10-letter word). The one capture group is that word, for the score's compactness.
func abbrevRx(w string) string {
	var sb strings.Builder
	sb.WriteString(`(?:^|[^[:alnum:]])(?=` + wordChars + fmt.Sprintf("{%d,%d}", len(w), abbrevSpan*len(w)) + wordEnd + `)(`)
	for i, c := range w {
		if i > 0 {
			sb.WriteString(wordChars + "*")
		}
		sb.WriteRune(c)
	}
	sb.WriteString(wordChars + "*)")
	return sb.String()
}

// editK is the edit distance allowed for a token of n letters: 1 for 4-5, 2 for 6+, none below.
func editK(w string) int {
	n := utf8.RuneCountInString(w)
	switch {
	case n < editMin || alnumLen(w) != n:
		return 0
	case n <= 5:
		return 1
	}
	return 2
}

// editCandidate is a cheap regex for "a word of the field starts with w's first letter and is
// within k letters of w's length", which a word within edit distance k (same first letter) has.
// Only fields that pass it are split into words for levenshtein.
func editCandidate(w string, k int) string {
	r := []rune(w)
	n := len(r)
	return wordStart(string(r[:1])) + wordChars + fmt.Sprintf("{%d,%d}", max(n-1-k, 0), n-1+k) + wordEnd
}

// editWords: the field's words that share w's first letter and are within k letters of its length.
// unnest(regexp_split_to_array) rather than regexp_split_to_table: the planner guesses 1000 rows
// for the latter, which inflated the query's cost estimate past jit_above_cost at 5k rows.
func editWords(f string) string {
	return "FROM unnest(regexp_split_to_array(" + f + ", " + splitWords + ")) AS ew(w) WHERE left(ew.w, 1) = left(" + param + ", 1) AND abs(length(ew.w) - ?) <= ?"
}

// loose: does field f match word w by an abbreviation or a short-word edit distance?
// Writes nothing and returns false when no loose rule applies to w.
func loose(b *sqlb, f, w string) bool {
	if !looseRules {
		return false
	}
	abbrev, k := isAbbrev(w), editK(w)
	if !abbrev && k == 0 {
		return false
	}
	b.w("(")
	if abbrev {
		b.w(f+" ~ ?", abbrevRx(w))
	}
	if k > 0 {
		if abbrev {
			b.w(" OR ")
		}
		b.w("("+f+" ~ "+param+" AND EXISTS (SELECT 1 "+editWords(f)+" AND public.levenshtein_less_equal("+param+", ew.w, ?) <= ?))",
			editCandidate(w, k), w, utf8.RuneCountInString(w), k, w, k, k)
	}
	b.w(")")
	return true
}

// looseQuality (0..1) is how well w loosely matches f: 1 - d/(n+1) for edit distance d, the
// token's share of the matched word's letters for an abbreviation ("crl" -> "curl" 0.75,
// "cereal" 0.5), whichever is higher; 0 when neither applies.
func looseQuality(b *sqlb, f, w string) {
	abbrev, k := isAbbrev(w), editK(w)
	b.w("GREATEST(0")
	if abbrev {
		b.w(", ?::float8 / NULLIF(length((regexp_match("+f+", ?))[1]), 0)", len(w), abbrevRx(w))
	}
	if k > 0 {
		n := utf8.RuneCountInString(w)
		b.w(fmt.Sprintf(", 1 - (SELECT min(public.levenshtein_less_equal("+param+", ew.w, ?)) "+editWords(f)+")::float8 / %d", n+1),
			w, k, w, n, k)
	}
	b.w(")")
}

// matchToken: does some field match token t, by a primary rule or (withLoose) a loose one?
func matchToken(b *sqlb, fields []string, t term, withLoose bool) {
	b.w("(")
	for i, f := range fields {
		if i > 0 {
			b.w(" OR ")
		}
		matchField(b, f, t, withLoose)
	}
	b.w(")")
}

// matchField: does field f match token t? Primary: a 1-2 letter variant starts a word, a longer
// one is a substring or a trigram typo. Loose: abbreviation or edit distance of the token itself.
//
// The cheap tests come first (a LIKE, or a word-start regex), then one regex for "a word starts
// with the token's first letter", which every other rule needs. Most rows stop there and never
// reach word_similarity, the abbreviation regex or levenshtein. The gate is COALESCEd so a NULL
// field stops it too (NULL AND x still evaluates x).
func matchField(b *sqlb, f string, t term, withLoose bool) {
	b.w("(")
	for j, v := range t.variants() {
		if j > 0 {
			b.w(" OR ")
		}
		if alnumLen(v) <= 2 {
			b.w(f+" ~ "+param, wordStart(v))
		} else {
			b.w(f+" LIKE "+param, "%"+EscapeLike(v)+"%")
		}
	}
	var gated sqlb
	for _, v := range t.variants() {
		if alnumLen(v) >= 3 {
			if gated.sb.Len() > 0 {
				gated.w(" OR ")
			}
			fuzzy(&gated, f, v)
		}
	}
	if withLoose {
		var lb sqlb
		if loose(&lb, f, t.word) {
			if gated.sb.Len() > 0 {
				gated.w(" OR ")
			}
			gated.w(lb.String(), lb.args...)
		}
	}
	if gated.sb.Len() > 0 {
		b.w(" OR (COALESCE("+f+" ~ "+param+", false) AND ("+gated.String()+"))", append([]any{wordStart(string([]rune(t.word)[:1]))}, gated.args...)...)
	}
	b.w(")")
}

func where(b *sqlb, fields []string, ts []term) {
	b.w("(")
	for i, t := range ts {
		if i > 0 {
			b.w(" AND ")
		}
		matchToken(b, fields, t, true)
	}
	b.w(")")
}

// allStrong: every token matches some field by a primary rule.
func allStrong(b *sqlb, fields []string, ts []term) {
	b.w("(")
	for i, t := range ts {
		if i > 0 {
			b.w(" AND ")
		}
		matchToken(b, fields, t, false)
	}
	b.w(")")
}

// shortness (0..1] favours shorter fields; it stands in for trigram similarity where that means
// little (1-2 letter tokens) and breaks ties among loose matches.
func shortness(f string) string { return "10.0 / (10 + length(" + f + "))" }

// fieldScore: tier (0..3) + similarity (0..1), times weight; 0 when the column is NULL.
func fieldScore(b *sqlb, f string, weight float64, ts []term, wholes []string) {
	b.w("COALESCE((CASE")
	b.w(" WHEN ")
	for i, q := range wholes {
		if i > 0 {
			b.w(" OR ")
		}
		b.w(f+" = "+param, q)
	}
	// A field that is the query's plural ("egg" -> "Eggs") counts as exact too.
	b.w(" OR "+f+" = "+param+" OR "+f+" = "+param, wholes[0]+"s", wholes[0]+"es")
	b.w(" THEN 3 WHEN ")
	for i, q := range wholes {
		if i > 0 {
			b.w(" OR ")
		}
		b.w(f+" LIKE "+param, EscapeLike(q)+"%")
	}
	b.w(" THEN 2 WHEN ")
	for i, t := range ts {
		if i > 0 {
			b.w(" AND ")
		}
		b.w("(")
		for j, v := range t.variants() {
			if j > 0 {
				b.w(" OR ")
			}
			b.w(f+" ~ "+param, wordStart(v))
		}
		b.w(")")
	}
	b.w(" THEN 1 ELSE 0 END + 0.7 * (")
	anyLong := false
	for i, t := range ts {
		if i > 0 {
			b.w(" + ")
		}
		if alnumLen(t.word) <= 2 {
			// A 1-2 letter token's trigrams say little beyond "a word starts with it".
			b.w(shortness(f))
			continue
		}
		anyLong = true
		b.w("GREATEST(")
		for j, v := range t.variants() {
			if j > 0 {
				b.w(", ")
			}
			b.w("word_similarity("+param+", "+f+")", v)
		}
		b.w(")")
	}
	b.w(fmt.Sprintf(") / %d + 0.3 * ", len(ts)))
	if anyLong {
		b.w("similarity("+param+", "+f+"))", wholes[0])
	} else {
		b.w(shortness(f) + ")")
	}
	b.w(fmt.Sprintf(" * %g, 0)", weight))
}

// looseScore (0..0.5) ranks a row that matched only through a loose rule: per token, the best
// field's weight x quality (1 for a primary match), averaged, with a little shortness of the
// first field as a tiebreak.
func looseScore(b *sqlb, fields []string, weights []float64, ts []term) {
	b.w("0.5 * (0.9 * (")
	for i, t := range ts {
		if i > 0 {
			b.w(" + ")
		}
		b.w("GREATEST(")
		for j, f := range fields {
			if j > 0 {
				b.w(", ")
			}
			b.w("COALESCE(CASE WHEN ")
			matchToken(b, []string{f}, t, false)
			b.w(" THEN 1.0 ELSE ")
			looseQuality(b, f, t.word)
			b.w(fmt.Sprintf(" END, 0) * %g", weights[j]))
		}
		b.w(")")
	}
	b.w(fmt.Sprintf(") / %d + 0.1 * COALESCE(%s, 0))", len(ts), shortness(fields[0])))
}

func (s Spec) validate() error {
	if s.ID == "" || s.Name == "" || len(s.Fields) == 0 {
		return errors.New("search: Spec needs ID, Name and at least one Field")
	}
	return nil
}

// Run searches base (already scoped by the caller) for q and returns the ranked keys. base is
// not modified.
//
// A text query is one statement: the base (scopes, joins, grouping, exclude) projects each row's
// key, name, boost and normalized fields once, behind OFFSET 0 so Postgres doesn't inline the
// projection back into every predicate; the outer query matches, scores, counts (a window, so
// WithTotal costs no second scan) and pages.
func Run(ctx context.Context, base *gorm.DB, spec Spec, q Query) (Result, error) {
	if err := spec.validate(); err != nil {
		return Result{}, err
	}
	base = base.WithContext(ctx)
	if len(q.Exclude) > 0 {
		col := spec.ExcludeColumn
		if col == "" {
			col = spec.ID
		}
		// Session: base is reused below (list and count), so later chains must not mutate it.
		base = base.Where(col+" NOT IN ?", q.Exclude).Session(&gorm.Session{})
	}
	limit, offset := q.Window()
	tokens := Tokens(q.Text)

	var res Result
	if len(tokens) == 0 {
		order := spec.Browse
		if order == "" {
			order = spec.Name + " ASC, " + spec.ID + " ASC"
		}
		tx := base.Select(spec.ID + " AS id, " + spec.Name + " AS name, 0 AS score").Order(order)
		if limit > 0 {
			tx = tx.Limit(limit)
		}
		if offset > 0 {
			tx = tx.Offset(offset)
		}
		if err := tx.Scan(&res.Hits).Error; err != nil {
			return Result{}, err
		}
		if q.WithTotal {
			if err := count(base, spec, &res.Total); err != nil {
				return Result{}, err
			}
		}
		return res, nil
	}

	if _, inTx := base.Statement.ConnPool.(gorm.TxCommitter); inTx {
		// The text query is a few hundred function calls per row, and Postgres' cost estimate
		// grows with the table until it crosses jit_above_cost: JIT then takes ~300ms to compile
		// a query that runs in ~10ms. Off for the rest of the transaction (a request's, normally:
		// see database.From); outside one, SET LOCAL would do nothing, so it's skipped.
		if err := base.Session(&gorm.Session{NewDB: true}).Exec("SET LOCAL jit = off").Error; err != nil {
			return Result{}, err
		}
	}

	ts := terms(tokens)
	whole := strings.Join(tokens, " ")
	wholes := []string{whole}
	if sing := singularPhrase(ts); sing != whole {
		wholes = append(wholes, sing)
	}

	var inner sqlb
	inner.w(spec.ID + " AS id, " + spec.Name + " AS name, ")
	if spec.Boost != "" {
		inner.w("COALESCE(("+spec.Boost+"), 0)", spec.BoostArgs...)
	} else {
		inner.w("0")
	}
	inner.w(" AS boost")
	fields := make([]string, len(spec.Fields))
	weights := make([]float64, len(spec.Fields))
	for i, f := range spec.Fields {
		fields[i] = fmt.Sprintf("n.f%d", i)
		inner.w(fmt.Sprintf(", %s AS f%d", normalized(f.Column), i))
		weights[i] = f.Weight
		if weights[i] == 0 {
			weights[i] = 1
		}
	}
	rows := base.Select(inner.String(), inner.args...)

	var cond sqlb
	where(&cond, fields, ts)

	// A row matching every token by a primary rule scores 1 + its best field (so > 1); one that
	// needed a loose rule scores at most 0.5. With Boost <= 0.5, loose matches rank below every
	// primary one.
	var sel sqlb
	sel.w("n.id AS id, n.name AS name, (CASE WHEN ")
	allStrong(&sel, fields, ts)
	sel.w(" THEN 1 + GREATEST(")
	for i := range fields {
		if i > 0 {
			sel.w(", ")
		}
		fieldScore(&sel, fields[i], weights[i], ts, wholes)
	}
	sel.w(") ELSE ")
	looseScore(&sel, fields, weights, ts)
	sel.w(" END + n.boost) AS score")
	if q.WithTotal {
		sel.w(", count(*) OVER () AS total")
	}

	matched := base.Session(&gorm.Session{NewDB: true}).Table("(? OFFSET 0) AS n", rows).
		Where(cond.String(), cond.args...).Session(&gorm.Session{})
	page := matched.Select(sel.String(), sel.args...).Order("score DESC, name ASC, id ASC")
	if limit > 0 {
		page = page.Limit(limit)
	}
	if offset > 0 {
		page = page.Offset(offset)
	}
	var hits []struct {
		Hit
		Total int64
	}
	if err := page.Scan(&hits).Error; err != nil {
		return Result{}, err
	}
	res.Hits = make([]Hit, len(hits))
	for i, h := range hits {
		res.Hits[i] = h.Hit
	}
	if q.WithTotal {
		if len(hits) > 0 {
			res.Total = hits[0].Total
		} else if offset > 0 {
			// Paged past the end: the window had no row to report the count on.
			if err := matched.Select("n.id").Count(&res.Total).Error; err != nil {
				return Result{}, err
			}
		}
	}
	return res, nil
}

func singularPhrase(ts []term) string {
	out := make([]string, len(ts))
	for i, t := range ts {
		out[i] = t.word
		if t.singular != "" {
			out[i] = t.singular
		}
	}
	return strings.Join(out, " ")
}

func count(tx *gorm.DB, spec Spec, total *int64) error {
	sub := tx.Select(spec.ID + " AS id")
	return tx.Session(&gorm.Session{NewDB: true}).Table("(?) AS counted", sub).Count(total).Error
}

// InOrder returns rows sorted like ids (the hits' rank order), dropping rows whose key isn't in
// ids. Modules load their rows with WHERE id IN ids, which comes back in any order.
func InOrder[T any](rows []T, ids []uint, key func(T) uint) []T {
	pos := make(map[uint]int, len(ids))
	for i, id := range ids {
		pos[id] = i
	}
	out := make([]T, len(ids))
	found := make([]bool, len(ids))
	for _, r := range rows {
		if i, ok := pos[key(r)]; ok && !found[i] {
			out[i], found[i] = r, true
		}
	}
	kept := out[:0]
	for i := range out {
		if found[i] {
			kept = append(kept, out[i])
		}
	}
	return kept
}
