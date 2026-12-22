package models

import (
	"math/rand/v2"

	"gorm.io/gorm"
)

// ProfileColors are the avatar colours a new account gets one of. The settings page offers the
// same ones as presets (frontend/src/pages/settings/account/profileColors.ts).
var ProfileColors = []string{
	"#fb7185", // rose
	"#fb923c", // orange
	"#facc15", // yellow
	"#4ade80", // green
	"#2dd4bf", // teal
	"#60a5fa", // blue
	"#a78bfa", // violet
	"#f472b6", // pink
}

// BeforeCreate gives a user created without a colour a random one from ProfileColors.
func (u *User) BeforeCreate(*gorm.DB) error {
	if u.ProfileColor == "" {
		u.ProfileColor = ProfileColors[rand.IntN(len(ProfileColors))]
	}
	return nil
}
