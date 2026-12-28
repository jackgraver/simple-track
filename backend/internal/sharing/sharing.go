// Package sharing is the registry of what a user can share with another (docs/ARCHITECTURE.md
// "Sharing"): each module is a tree of parts, and a grant (access_grants) is read or write on one
// part and everything under it.
//
// Grocery isn't here: it is shared by joining a grocery list (grocery_lists /
// grocery_list_members), not by grants.
//
// Adding or removing a part needs a migration for sharing_nodes; TestRegistryMatchesSchema fails
// until they agree. A new child part changes no grants: it inherits its parent's.
package sharing

import (
	"database/sql/driver"
	"fmt"
	"strings"
	"time"

	"be-simpletracker/internal/features"
)

// Node is a part's path, stored as an ltree: labels joined by dots, the module first.
type Node string

const (
	Diet      Node = "diet"
	DietPlans Node = "diet.plans"
	Gym       Node = "gym"
	GymPlans  Node = "gym.plans"
	Tracking  Node = "tracking"
	Finances  Node = "finances"
	Media     Node = "media"
)

func (n Node) Module() Node {
	root, _, _ := strings.Cut(string(n), ".")
	return Node(root)
}

func (n Node) IsModule() bool { return !strings.Contains(string(n), ".") }

func (n Node) Parent() (Node, bool) {
	i := strings.LastIndexByte(string(n), '.')
	if i < 0 {
		return "", false
	}
	return n[:i], true
}

// Covers reports whether a grant on n applies to m: m is n or under it.
func (n Node) Covers(m Node) bool {
	return n == m || strings.HasPrefix(string(m), string(n)+".")
}

// Access is what a grant allows, ordered: each includes the ones before it. None is never
// stored: no grant is no access.
type Access int8

const (
	None Access = iota
	Read
	Write
)

var accessNames = [...]string{None: "none", Read: "read", Write: "write"}

func (a Access) String() string {
	if a < None || a > Write {
		return fmt.Sprintf("Access(%d)", int8(a))
	}
	return accessNames[a]
}

func ParseAccess(s string) (Access, bool) {
	for a, name := range accessNames {
		if name == s {
			return Access(a), true
		}
	}
	return None, false
}

func (a Access) MarshalText() ([]byte, error) { return []byte(a.String()), nil }

func (a *Access) UnmarshalText(b []byte) error {
	v, ok := ParseAccess(string(b))
	if !ok {
		return fmt.Errorf("unknown access %q", b)
	}
	*a = v
	return nil
}

// Value refuses None: the share_access enum has no such value, because no grant means no access.
func (a Access) Value() (driver.Value, error) {
	if a != Read && a != Write {
		return nil, fmt.Errorf("access %s isn't stored", a)
	}
	return a.String(), nil
}

func (a *Access) Scan(src any) error {
	switch v := src.(type) {
	case string:
		return a.UnmarshalText([]byte(v))
	case []byte:
		return a.UnmarshalText(v)
	}
	return fmt.Errorf("can't scan %T into Access", src)
}

// Part is a registry entry. Feature is set on modules: both people need it on for the module's
// grants to work, and features.Core means always on.
type Part struct {
	Node    Node
	Label   string
	Feature features.Key
}

// All lists every part, each module before its parts, in the order the sharing settings show them.
var All = []Part{
	{Node: Diet, Label: "Diet", Feature: features.Diet},
	{Node: DietPlans, Label: "Plans and saved foods"},
	{Node: Gym, Label: "Gym", Feature: features.Core},
	{Node: GymPlans, Label: "Programs and routines"},
	{Node: Tracking, Label: "Weight & steps", Feature: features.Core},
	{Node: Finances, Label: "Finances", Feature: features.Finances},
	{Node: Media, Label: "Media", Feature: features.Media},
}

func Lookup(n Node) (Part, bool) {
	for _, p := range All {
		if p.Node == n {
			return p, true
		}
	}
	return Part{}, false
}

func FeatureOf(n Node) features.Key {
	m, _ := Lookup(n.Module())
	return m.Feature
}

// Resolve is the access that grants, one owner's grants to one grantee, give on n: none without a
// grant on n's module, else the lowest grant on n's path. app_owners() is the same rule in SQL.
func Resolve(grants map[Node]Access, n Node) Access {
	got, ok := grants[n.Module()]
	if !ok {
		return None
	}
	for node, a := range grants {
		if node.Covers(n) && a < got {
			got = a
		}
	}
	return got
}

// Grant is a row of access_grants.
type Grant struct {
	OwnerID   uint      `json:"-" gorm:"primaryKey;autoIncrement:false"`
	GranteeID uint      `json:"grantee_id" gorm:"primaryKey;autoIncrement:false"`
	Node      Node      `json:"node" gorm:"primaryKey"`
	Access    Access    `json:"access" gorm:"type:text;not null"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (Grant) TableName() string { return "access_grants" }
