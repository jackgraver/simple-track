// Package sharing is the registry of what a user can share with another: per module, an ordered
// list of access levels (docs/ARCHITECTURE.md "Sharing"). A grant is a row in access_grants
// (owner_id, grantee_id, module, level) where level is the rank of a level here: 1 is the first,
// and each level includes the ones before it.
//
// Grocery isn't here: it is shared by joining a grocery list (grocery_lists /
// grocery_list_members), not by grants.
//
// Changing a module or its levels needs a migration for the access_grants_module_level check;
// TestRegistryMatchesSchema fails until they agree.
package sharing

import (
	"time"

	"be-simpletracker/internal/features"
)

// ModuleKey names a shareable module. It is stored in access_grants.module.
type ModuleKey string

const (
	Diet     ModuleKey = "diet"
	Gym      ModuleKey = "gym"
	Tracking ModuleKey = "tracking"
	Finances ModuleKey = "finances"
	Media    ModuleKey = "media"
)

// Level is a rank within one module's Levels, from 1. 0 is no access.
type Level int16

const None Level = 0

// Module is a registry entry. Feature gates sharing: both people need it on for a grant to work,
// and features.Core means the module is always on.
type Module struct {
	Key     ModuleKey
	Label   string
	Feature features.Key
	// Levels from least to most access; Levels[i] has rank i+1.
	Levels []string
}

// All lists every shareable module, in the order the sharing settings show them.
var All = []Module{
	{Key: Diet, Label: "Diet", Feature: features.Diet, Levels: []string{"view", "log", "manage"}},
	{Key: Gym, Label: "Gym", Feature: features.Core, Levels: []string{"view", "log", "manage"}},
	{Key: Tracking, Label: "Weight & steps", Feature: features.Core, Levels: []string{"view", "log"}},
	{Key: Finances, Label: "Finances", Feature: features.Finances, Levels: []string{"view", "edit"}},
	{Key: Media, Label: "Media", Feature: features.Media, Levels: []string{"view", "edit"}},
}

// Lookup returns the module registered under key.
func Lookup(key ModuleKey) (Module, bool) {
	for _, m := range All {
		if m.Key == key {
			return m, true
		}
	}
	return Module{}, false
}

// Max is the module's highest level.
func (m Module) Max() Level { return Level(len(m.Levels)) }

// Level returns the rank of the level called name.
func (m Module) Level(name string) (Level, bool) {
	for i, n := range m.Levels {
		if n == name {
			return Level(i + 1), true
		}
	}
	return None, false
}

// Grant is a row of access_grants.
type Grant struct {
	OwnerID   uint      `json:"-" gorm:"primaryKey;autoIncrement:false"`
	GranteeID uint      `json:"grantee_id" gorm:"primaryKey;autoIncrement:false"`
	Module    ModuleKey `json:"module" gorm:"primaryKey"`
	Level     Level     `json:"level" gorm:"not null"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (Grant) TableName() string { return "access_grants" }
