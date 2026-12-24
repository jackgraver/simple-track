package models

import (
	"math/rand/v2"

	"gorm.io/gorm"
)

type ProfileColour struct {
	Name string
	Hex  string
}

// ProfileColours are what new accounts draw from, and the presets on the account settings page.
var ProfileColours = []ProfileColour{
	{"Rose", "#fb7185"},
	{"Orange", "#fb923c"},
	{"Yellow", "#facc15"},
	{"Green", "#4ade80"},
	{"Teal", "#2dd4bf"},
	{"Blue", "#60a5fa"},
	{"Violet", "#a78bfa"},
	{"Pink", "#f472b6"},
}

func (u *User) BeforeCreate(*gorm.DB) error {
	if u.ProfileColor == "" {
		u.ProfileColor = ProfileColours[rand.IntN(len(ProfileColours))].Hex
	}
	return nil
}
