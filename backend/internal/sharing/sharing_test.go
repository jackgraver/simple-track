package sharing

import (
	"testing"

	"be-simpletracker/internal/features"
)

func TestRegistry(t *testing.T) {
	seen := map[Node]bool{}
	for _, p := range All {
		if seen[p.Node] {
			t.Errorf("%s registered twice", p.Node)
		}
		if parent, ok := p.Node.Parent(); ok && !seen[parent] {
			t.Errorf("%s comes before its parent %s, or the parent isn't registered", p.Node, parent)
		}
		seen[p.Node] = true
		switch {
		case !p.Node.IsModule() && p.Feature != features.Core:
			t.Errorf("%s: only modules have a feature", p.Node)
		case p.Node.IsModule() && p.Feature != features.Core:
			if _, ok := features.Lookup(p.Feature); !ok {
				t.Errorf("%s: feature %q isn't in features.All", p.Node, p.Feature)
			}
		}
	}
	if _, ok := Lookup("grocery"); ok {
		t.Error("grocery is shared through grocery lists, not grants")
	}
}

func TestNode(t *testing.T) {
	if DietPlans.Module() != Diet || Diet.Module() != Diet {
		t.Error("Module")
	}
	if p, ok := DietPlans.Parent(); !ok || p != Diet {
		t.Errorf("DietPlans.Parent() = %q, %v", p, ok)
	}
	if _, ok := Diet.Parent(); ok {
		t.Error("a module has no parent")
	}
	for _, c := range []struct {
		n, m Node
		want bool
	}{{Diet, Diet, true}, {Diet, DietPlans, true}, {DietPlans, Diet, false}, {Diet, "dietary", false}, {Gym, DietPlans, false}} {
		if got := c.n.Covers(c.m); got != c.want {
			t.Errorf("%s.Covers(%s) = %v", c.n, c.m, got)
		}
	}
}

func TestAccessText(t *testing.T) {
	for _, a := range []Access{None, Read, Write} {
		b, _ := a.MarshalText()
		var back Access
		if err := back.UnmarshalText(b); err != nil || back != a {
			t.Errorf("%s round-trips to %s, %v", a, back, err)
		}
	}
	if _, err := None.Value(); err == nil {
		t.Error("none is never stored")
	}
}

func TestResolve(t *testing.T) {
	g := func(kv ...any) map[Node]Access {
		m := map[Node]Access{}
		for i := 0; i < len(kv); i += 2 {
			m[kv[i].(Node)] = kv[i+1].(Access)
		}
		return m
	}
	for _, c := range []struct {
		name   string
		grants map[Node]Access
		node   Node
		want   Access
	}{
		{"nothing", g(), Diet, None},
		{"module", g(Diet, Read), Diet, Read},
		{"inherited", g(Diet, Write), DietPlans, Write},
		{"narrowed", g(Diet, Write, DietPlans, Read), DietPlans, Read},
		{"narrowing leaves the module", g(Diet, Write, DietPlans, Read), Diet, Write},
		{"a part can't widen", g(Diet, Read, DietPlans, Write), DietPlans, Read},
		{"a part alone shares nothing", g(DietPlans, Write), DietPlans, None},
		{"other modules don't count", g(Gym, Write), Diet, None},
	} {
		if got := Resolve(c.grants, c.node); got != c.want {
			t.Errorf("%s: Resolve(%v, %s) = %s, want %s", c.name, c.grants, c.node, got, c.want)
		}
	}
}
