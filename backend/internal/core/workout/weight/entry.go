package weight

import (
	"be-simpletracker/internal/clock"
	"be-simpletracker/internal/database"

	"gorm.io/gorm"
)

// Entry is a BodyWeightLog as the API sends it: only what the pages show, because the history
// sends a year of them at once.
type Entry struct {
	ID        uint      `json:"ID"`
	Date      clock.Day `json:"date"`
	WeightLbs float64   `json:"weight_lbs"`

	BodyFatPct   *float64 `json:"body_fat_pct,omitempty"`
	MusclePct    *float64 `json:"muscle_pct,omitempty"`
	BodyWaterPct *float64 `json:"body_water_pct,omitempty"`
	BMI          *float64 `json:"bmi,omitempty"`
	VisceralFat  *float64 `json:"visceral_fat,omitempty"`
	BMRKcal      *float64 `json:"bmr_kcal,omitempty"`

	// Imported is whether the log holds anything a manual entry doesn't, including metrics not sent
	// here. Deleting such a log can't be undone by saving the weight again.
	Imported bool  `json:"imported,omitempty"`
	LoggedBy *uint `json:"logged_by,omitempty"`
}

func entryOf(l BodyWeightLog) Entry {
	return Entry{
		ID: l.ID, Date: l.Date, WeightLbs: l.WeightLbs,
		BodyFatPct: l.BodyFatPct, MusclePct: l.MusclePct, BodyWaterPct: l.BodyWaterPct,
		BMI: l.BMI, VisceralFat: l.VisceralFat, BMRKcal: l.BMRKcal,
		Imported: l.imported(), LoggedBy: l.LoggedBy,
	}
}

func entriesOf(logs []BodyWeightLog) []Entry {
	out := make([]Entry, len(logs))
	for i, l := range logs {
		out[i] = entryOf(l)
	}
	return out
}

// imported clears what a manual entry has and checks that nothing is left, so a new metric
// column counts without being listed here.
func (l BodyWeightLog) imported() bool {
	l.Model, l.Owner, l.LoggedBy = gorm.Model{}, database.Owner{}, nil
	l.Date, l.WeightLbs = clock.Day{}, 0
	return l != BodyWeightLog{}
}
