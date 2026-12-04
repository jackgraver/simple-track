package search

import (
	"slices"
	"testing"
)

func TestTokens(t *testing.T) {
	for in, want := range map[string][]string{
		"  Bench   PRESS ":  {"bench", "press"},
		"curl curl":         {"curl"},
		"":                  nil,
		"   ":               nil,
		"100% a_c":          {"100%", "a_c"},
		"a b c d e f g h i": {"a", "b", "c", "d", "e", "f", "g", "h"},
	} {
		if got := Tokens(in); !slices.Equal(got, want) {
			t.Errorf("Tokens(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestSingularize(t *testing.T) {
	for in, want := range map[string]string{
		"berries": "berry", "tomatoes": "tomato", "peaches": "peach", "boxes": "box",
		"eggs": "egg", "glass": "glass", "hummus": "hummus", "egg": "egg", "pass": "pass",
	} {
		if got := Singularize(in); got != want {
			t.Errorf("Singularize(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestEscapeLike(t *testing.T) {
	if got := EscapeLike(`100%_a\b`); got != `100\%\_a\\b` {
		t.Fatalf("got %q", got)
	}
}

func TestParseIDs(t *testing.T) {
	if got := ParseIDs(" 3, 17,x,,42,0,-1"); !slices.Equal(got, []uint{3, 17, 42}) {
		t.Fatalf("got %v", got)
	}
	if got := ParseIDs(""); len(got) != 0 {
		t.Fatalf("got %v", got)
	}
}

func TestWindow(t *testing.T) {
	for _, tc := range []struct {
		q             Query
		limit, offset int
	}{
		{Query{Text: "x"}, DefaultLimit, 0},
		{Query{Text: "x", Limit: 500, Offset: 5}, MaxLimit, 5},
		{Query{Text: "  "}, 0, 0},
		{Query{Limit: 50, Offset: -3}, 50, 0},
		{Query{Limit: 5000}, MaxBrowseLimit, 0},
	} {
		if l, o := tc.q.Window(); l != tc.limit || o != tc.offset {
			t.Errorf("%+v: got %d,%d want %d,%d", tc.q, l, o, tc.limit, tc.offset)
		}
	}
}

func TestInOrder(t *testing.T) {
	got := InOrder([]uint{5, 1, 9, 3}, []uint{3, 7, 5, 1}, func(v uint) uint { return v })
	if !slices.Equal(got, []uint{3, 5, 1}) {
		t.Fatalf("got %v", got)
	}
}

func TestLooseRuleGuards(t *testing.T) {
	for w, want := range map[string]bool{
		"crl": true, "dmbl": true, "bch": true, "prss": true, "chkn": true,
		"sat": false, "sqat": false, "cr": false, "c4l": false, "crème": false, "bcdfghjklmn": false,
	} {
		if got := isAbbrev(w); got != want {
			t.Errorf("isAbbrev(%q) = %v, want %v", w, got, want)
		}
	}
	for w, want := range map[string]int{"oat": 0, "sqat": 1, "alien": 1, "chiken": 2, "chickpeas": 2, "5x5x": 1, "ab-c": 0} {
		if got := editK(w); got != want {
			t.Errorf("editK(%q) = %d, want %d", w, got, want)
		}
	}
	if got, want := abbrevRx("crl"), `(?:^|[^[:alnum:]])(?=[[:alnum:]]{3,9}([^[:alnum:]]|$))(c[[:alnum:]]*r[[:alnum:]]*l[[:alnum:]]*)`; got != want {
		t.Errorf("abbrevRx(crl) = %s, want %s", got, want)
	}
	if got, want := trigramGuard("chiken"), `(^|[^[:alnum:]])ch|chi|hik|ike|ken`; got != want {
		t.Errorf("trigramGuard(chiken) = %s, want %s", got, want)
	}
}
