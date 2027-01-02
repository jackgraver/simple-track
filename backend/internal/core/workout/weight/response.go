package weight

import "be-simpletracker/internal/clock"

// logResponse is a log as the app reads it. The list holds every weigh-in, so of the imported
// metrics it has only the ones the weight page shows.
type logResponse struct {
	ID           uint      `json:"ID"`
	Date         clock.Day `json:"date"`
	WeightLbs    float64   `json:"weight_lbs"`
	BMI          *float64  `json:"bmi,omitempty"`
	BodyFatPct   *float64  `json:"body_fat_pct,omitempty"`
	MusclePct    *float64  `json:"muscle_pct,omitempty"`
	BodyWaterPct *float64  `json:"body_water_pct,omitempty"`
	VisceralFat  *float64  `json:"visceral_fat,omitempty"`
	BMRKcal      *float64  `json:"bmr_kcal,omitempty"`
	// Imported: the log has more than a weight (shown here or not), which saving the weight again can't restore.
	Imported bool  `json:"imported,omitempty"`
	LoggedBy *uint `json:"logged_by,omitempty"`
}

func toResponse(l *BodyWeightLog) logResponse {
	return logResponse{
		ID: l.ID, Date: l.Date, WeightLbs: l.WeightLbs,
		BMI: l.BMI, BodyFatPct: l.BodyFatPct, MusclePct: l.MusclePct,
		BodyWaterPct: l.BodyWaterPct, VisceralFat: l.VisceralFat, BMRKcal: l.BMRKcal,
		Imported: imported(l), LoggedBy: l.LoggedBy,
	}
}

func imported(l *BodyWeightLog) bool {
	if l.MeasuredAt != nil {
		return true
	}
	for _, field := range numColumns {
		if *field(l) != nil {
			return true
		}
	}
	for _, field := range textColumns {
		if *field(l) != nil {
			return true
		}
	}
	return false
}
