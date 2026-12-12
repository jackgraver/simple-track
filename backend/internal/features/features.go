// Package features is the per-user feature toggle registry.
//
// A feature is a part of the app that can be switched on or off per user: a whole module
// (diet, finances) or something new being rolled out. Each one has a default here; the
// users.feature_overrides column stores only where a user differs from it. So changing a
// default here and deploying reaches every user without an override for that feature, and
// a user explicitly switched off stays off.
//
// Enforcement is on the server: each API module declares its feature where it is mounted
// (module.Module), and auth.Gate resolves the user's features from the users row it already
// loads on every request (no extra query) and refuses the module's routes when it is off.
// Handlers check finer-grained features with auth.HasFeature. The SPA gets the
// resolved list from /auth/me and only uses it to hide what the server would refuse.
//
// Gym (/workout, weight, steps) and the account pages are core: always on, not a feature.
//
// Adding a feature: add a Key and an entry to All, then regenerate the frontend's FeatureKey
// (go test ./internal/features -run TestFrontendFeatureKeys -update). A module it owns names
// it in its module.Module. Retiring one (everyone has it now): remove it here and its checks;
// overrides left in the database for it are ignored.
package features

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"strings"
)

// Key names a feature. It is stored in users.feature_overrides and sent to the SPA.
type Key string

const (
	Diet     Key = "diet"
	Finances Key = "finances"
	Media    Key = "media"
	Grocery  Key = "grocery"
)

// Feature is a registry entry.
type Feature struct {
	Key     Key    `json:"key"`
	Label   string `json:"label"`
	Default bool   `json:"default"`
}

// All lists every feature, in the order the admin UI shows them.
var All = []Feature{
	{Key: Diet, Label: "Diet", Default: true},
	{Key: Grocery, Label: "Grocery", Default: true},
	{Key: Finances, Label: "Finances", Default: true},
	{Key: Media, Label: "Media", Default: true},
}

// Lookup returns the registry entry for key.
func Lookup(key Key) (Feature, bool) {
	for _, f := range All {
		if f.Key == key {
			return f, true
		}
	}
	return Feature{}, false
}

// Overrides is users.feature_overrides: feature -> on/off where the user differs from the
// default. A key that isn't in All is ignored.
type Overrides map[Key]bool

// Value stores Overrides as a JSON object (never null: the column is NOT NULL).
func (o Overrides) Value() (driver.Value, error) {
	if o == nil {
		return "{}", nil
	}
	b, err := json.Marshal(map[Key]bool(o))
	if err != nil {
		return nil, err
	}
	return string(b), nil
}

// Scan reads the jsonb column (Postgres) or its text form (SQLite in module tests).
func (o *Overrides) Scan(src any) error {
	var raw []byte
	switch v := src.(type) {
	case nil:
		*o = Overrides{}
		return nil
	case []byte:
		raw = v
	case string:
		raw = []byte(v)
	default:
		return fmt.Errorf("features.Overrides: cannot scan %T", src)
	}
	out := Overrides{}
	if len(raw) > 0 {
		if err := json.Unmarshal(raw, &out); err != nil {
			return fmt.Errorf("features.Overrides: %w", err)
		}
	}
	*o = out
	return nil
}

// Set is a user's resolved features: the ones that are on.
type Set map[Key]bool

// Resolve applies a user's overrides to the defaults. Admins get every feature.
func Resolve(isAdmin bool, overrides Overrides) Set {
	set := make(Set, len(All))
	for _, f := range All {
		on := f.Default
		if v, ok := overrides[f.Key]; ok {
			on = v
		}
		if on || isAdmin {
			set[f.Key] = true
		}
	}
	return set
}

// Has reports whether key is on. The core key ("") is always on.
func (s Set) Has(key Key) bool {
	return key == Core || s[key]
}

// List returns the features that are on, in registry order, never nil (it is sent as JSON).
func (s Set) List() []Key {
	out := make([]Key, 0, len(s))
	for _, f := range All {
		if s[f.Key] {
			out = append(out, f.Key)
		}
	}
	return out
}

// Fingerprint is List joined with commas, or "-" when nothing is on (an empty header is not sent).
// The SPA reads it from AuthMiddleware's X-Features header and compares it with its own list.
func (s Set) Fingerprint() string {
	keys := s.List()
	if len(keys) == 0 {
		return "-"
	}
	parts := make([]string, len(keys))
	for i, k := range keys {
		parts[i] = string(k)
	}
	return strings.Join(parts, ",")
}

// Core marks routes that are always available: not behind a feature.
const Core Key = ""
