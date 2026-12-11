package features

import (
	"reflect"
	"testing"
)

func withRegistry(t *testing.T, all []Feature) {
	t.Helper()
	saved := All
	All = all
	t.Cleanup(func() { All = saved })
}

func TestResolve(t *testing.T) {
	withRegistry(t, []Feature{{Key: "a", Default: true}, {Key: "b", Default: false}, {Key: "c", Default: true}})

	cases := []struct {
		name      string
		admin     bool
		overrides Overrides
		want      []Key
	}{
		{"defaults", false, nil, []Key{"a", "c"}},
		{"override off", false, Overrides{"a": false}, []Key{"c"}},
		{"override on", false, Overrides{"b": true}, []Key{"a", "b", "c"}},
		{"unknown key ignored", false, Overrides{"gone": true}, []Key{"a", "c"}},
		{"admin gets everything", true, Overrides{"a": false}, []Key{"a", "b", "c"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := Resolve(tc.admin, tc.overrides).List(); !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("got %v, want %v", got, tc.want)
			}
		})
	}
}

// Flipping a default reaches users without an override and leaves explicit choices alone.
func TestResolve_defaultChange(t *testing.T) {
	withRegistry(t, []Feature{{Key: "new", Default: false}})
	keptOff := Overrides{"new": false}
	if Resolve(false, nil).Has("new") || Resolve(false, keptOff).Has("new") {
		t.Fatal("off by default: nobody should have it")
	}
	All[0].Default = true
	if !Resolve(false, nil).Has("new") {
		t.Fatal("default flipped on: a user without an override should have it")
	}
	if Resolve(false, keptOff).Has("new") {
		t.Fatal("a user explicitly switched off must stay off")
	}
}

func TestSet_coreAlwaysOn(t *testing.T) {
	if !(Set{}).Has(Core) {
		t.Fatal("Core must always be on")
	}
}

func TestForRoute(t *testing.T) {
	cases := map[string]struct {
		key Key
		ok  bool
	}{
		"/diet":                    {Diet, true},
		"/diet/logs/:id":           {Diet, true},
		"/tracking/water/presets":  {Diet, true},
		"/tracking/grocery":        {Grocery, true},
		"/tracking/weight/import":  {Core, true},
		"/media/:id":               {Media, true},
		"/money/net-worth":         {Finances, true},
		"/workout/logs":            {Core, true},
		"/dietary":                 {"", false}, // prefixes match whole segments only
		"/tracking":                {"", false},
		"/tracking/something-new":  {"", false},
		"/brand-new-module/things": {"", false},
	}
	for path, want := range cases {
		key, ok := ForRoute(path)
		if key != want.key || ok != want.ok {
			t.Errorf("ForRoute(%q) = %q, %v; want %q, %v", path, key, ok, want.key, want.ok)
		}
	}
}

func TestRouteRulesNameKnownFeatures(t *testing.T) {
	for prefix, key := range routeRules {
		if _, known := Lookup(key); key != Core && !known {
			t.Errorf("routeRules[%q] = %q, not in All", prefix, key)
		}
	}
}

func TestOverridesRoundTrip(t *testing.T) {
	in := Overrides{Diet: false, Media: true}
	v, err := in.Value()
	if err != nil {
		t.Fatal(err)
	}
	var out Overrides
	if err := out.Scan([]byte(v.(string))); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(in, out) {
		t.Fatalf("round trip: got %v, want %v", out, in)
	}
	if v, _ := Overrides(nil).Value(); v != "{}" {
		t.Fatalf("nil overrides stored as %v, want {}", v)
	}
	var fromNull Overrides
	if err := fromNull.Scan(nil); err != nil || fromNull == nil {
		t.Fatalf("Scan(nil) = %v, %v; want empty map", fromNull, err)
	}
}

func TestFingerprint(t *testing.T) {
	withRegistry(t, []Feature{{Key: "a"}, {Key: "b"}, {Key: "c"}})
	if got := (Set{"c": true, "a": true}).Fingerprint(); got != "a,c" {
		t.Fatalf("Fingerprint = %q, want registry order a,c", got)
	}
	if got := (Set{}).Fingerprint(); got != "-" {
		t.Fatalf("empty Fingerprint = %q, want -", got)
	}
}
