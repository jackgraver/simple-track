package sharing

import (
	"testing"

	"be-simpletracker/internal/features"
)

func TestRegistry(t *testing.T) {
	seen := map[ModuleKey]bool{}
	for _, m := range All {
		if seen[m.Key] {
			t.Errorf("%s registered twice", m.Key)
		}
		seen[m.Key] = true
		if len(m.Levels) == 0 {
			t.Errorf("%s has no levels", m.Key)
		}
		if m.Levels[0] != "view" {
			t.Errorf("%s: the first level is %q; every module starts at view", m.Key, m.Levels[0])
		}
		if m.Feature != features.Core {
			if _, ok := features.Lookup(m.Feature); !ok {
				t.Errorf("%s: feature %q isn't in features.All", m.Key, m.Feature)
			}
		}
	}
}

func TestModuleLevel(t *testing.T) {
	diet, ok := Lookup(Diet)
	if !ok {
		t.Fatal("diet isn't registered")
	}
	for name, want := range map[string]Level{"view": 1, "log": 2, "manage": 3} {
		if got, ok := diet.Level(name); !ok || got != want {
			t.Errorf("diet.Level(%q) = %d, %v; want %d", name, got, ok, want)
		}
	}
	if _, ok := diet.Level("edit"); ok {
		t.Error("diet has no edit level")
	}
	if diet.Max() != 3 {
		t.Errorf("diet.Max() = %d, want 3", diet.Max())
	}
	if _, ok := Lookup("grocery"); ok {
		t.Error("grocery is shared through grocery lists, not grants")
	}
}
