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
// unaccented; % _ and \ are literal):
//
//   - tokens with 1-2 letters/digits match at the start of a word of a field ("ch" finds
//     "Chicken", "BBQ Chicken");
//   - longer tokens match as a substring, or by trigram word similarity >= 0.5 when a word of the
//     field starts with the token's first letter, so "chiken" finds "Chicken" but "bench"
//     doesn't find "French Fries";
//   - every token must match some field, in any order ("press bench" finds "Bench Press");
//   - a token's naive singular ("eggs" -> "egg") is tried as well.
//
// Ranking, per field: exact, ignoring a plural s/es (3) > prefix (2) > every token starts a word (1) > anything else (0),
// plus up to 1 for similarity (mean token word similarity, and whole-string similarity, which
// favours shorter names). The field's weight multiplies that; a row scores its best field plus
// the Spec's optional Boost, ties go to the name then the key. An empty query skips matching and
// returns rows in the Spec's Browse order (recent/frequent first) with score 0.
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
	// Column is a column reference, e.g. "exercises.name". Run matches on
	// public.st_unaccent(lower(Column)), the expression the migration 0020 indexes use.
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
	// Keep it within [0, 0.5] so it reorders rows within a tier, not across tiers.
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
	return `(^|[^[:alnum:]])` + regexp.QuoteMeta(s)
}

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

// expr is the indexed form of a column.
func expr(col string) string { return "public.st_unaccent(lower(" + col + "))" }

// param is a bind var normalized like the column.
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

// matchWord: does field f match word w?
func matchWord(b *sqlb, f, w string) {
	if alnumLen(w) <= 2 {
		b.w(f+" ~ "+param, wordStart(w))
		return
	}
	b.w("("+f+" LIKE "+param+" OR (word_similarity("+param+", "+f+") >= "+fuzzyThreshold+" AND "+f+" ~ "+param+"))",
		"%"+EscapeLike(w)+"%", w, wordStart(string([]rune(w)[:1])))
}

// fuzzyThreshold is the minimum pg_trgm word_similarity for a typo match. pg_trgm's default
// (0.6) misses "chiken" -> "Chicken Breast" (0.5); at 0.5 unrelated words get in ("bench" ->
// "French Fries"), so a fuzzy match must also share the token's first letter at a word start.
const fuzzyThreshold = "0.5"

func where(b *sqlb, fields []string, ts []term) {
	b.w("((")
	for i, t := range ts {
		if i > 0 {
			b.w(" AND ")
		}
		b.w("(")
		first := true
		for _, f := range fields {
			for _, v := range t.variants() {
				if !first {
					b.w(" OR ")
				}
				first = false
				matchWord(b, f, v)
			}
		}
		b.w(")")
	}
	b.w(")")
	b.w(")")
}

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
	for i, t := range ts {
		if i > 0 {
			b.w(" + ")
		}
		b.w("GREATEST(")
		for j, v := range t.variants() {
			if j > 0 {
				b.w(", ")
			}
			b.w("word_similarity("+param+", "+f+")", v)
		}
		b.w(")")
	}
	b.w(fmt.Sprintf(") / %d + 0.3 * similarity("+param+", "+f+"))", len(ts)), wholes[0])
	b.w(fmt.Sprintf(" * %g, 0)", weight))
}

func (s Spec) validate() error {
	if s.ID == "" || s.Name == "" || len(s.Fields) == 0 {
		return errors.New("search: Spec needs ID, Name and at least one Field")
	}
	return nil
}

// Run searches base (already scoped by the caller) for q and returns the ranked keys. base is
// not modified.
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

	ts := terms(tokens)
	whole := strings.Join(tokens, " ")
	wholes := []string{whole}
	if sing := singularPhrase(ts); sing != whole {
		wholes = append(wholes, sing)
	}
	fields := make([]string, len(spec.Fields))
	for i, f := range spec.Fields {
		fields[i] = expr(f.Column)
	}

	var cond sqlb
	where(&cond, fields, ts)
	matched := base.Where(cond.String(), cond.args...).Session(&gorm.Session{})

	var sel sqlb
	sel.w(spec.ID + " AS id, " + spec.Name + " AS name, (GREATEST(")
	for i, f := range spec.Fields {
		if i > 0 {
			sel.w(", ")
		}
		weight := f.Weight
		if weight == 0 {
			weight = 1
		}
		fieldScore(&sel, fields[i], weight, ts, wholes)
	}
	sel.w(")")
	if spec.Boost != "" {
		sel.w(" + COALESCE(("+spec.Boost+"), 0)", spec.BoostArgs...)
	}
	sel.w(") AS score")

	ranked := matched.Select(sel.String(), sel.args...)
	outer := base.Session(&gorm.Session{NewDB: true}).Table("(?) AS ranked", ranked).
		Select("id, name, score").Order("score DESC, name ASC, id ASC")
	if limit > 0 {
		outer = outer.Limit(limit)
	}
	if offset > 0 {
		outer = outer.Offset(offset)
	}
	if err := outer.Scan(&res.Hits).Error; err != nil {
		return Result{}, err
	}
	if q.WithTotal {
		if err := count(matched, spec, &res.Total); err != nil {
			return Result{}, err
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
