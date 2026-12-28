package water

import (
	"be-simpletracker/internal/clock"
	"be-simpletracker/internal/database"

	"gorm.io/gorm"
)

// DrinkSizePreset is owned: each user has their own sizes (migration 0011). The reference
// conversion for owned tables.
type DrinkSizePreset struct {
	gorm.Model
	database.Owner
	Name     string  `json:"name" gorm:"not null"`
	AmountOz float64 `json:"amount_oz" gorm:"not null"`
}

func (DrinkSizePreset) TableName() string { return "drink_size_presets" }

// WaterLog is owned (migration 0013). preset_id points at one of the same user's presets (composite FK).
type WaterLog struct {
	gorm.Model
	database.Owner
	Date     clock.Day `json:"date" gorm:"index;not null"`
	AmountOz float64   `json:"amount_oz" gorm:"not null"`
	PresetID *uint     `json:"preset_id"`
	// ClientID makes creates idempotent on retry (optimistic UI). Unique when set (unique per user, partial index in migration 0013).
	ClientID *string `json:"client_id,omitempty" gorm:"type:uuid"`
	// LoggedBy is who logged it for the owner; nil when the owner did. Set by a trigger.
	LoggedBy *uint            `json:"logged_by,omitempty" gorm:"<-:false"`
	Preset   *DrinkSizePreset `json:"preset,omitempty" gorm:"foreignKey:PresetID"`
}

func (WaterLog) TableName() string { return "water_logs" }
