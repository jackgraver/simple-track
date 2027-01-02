package weight

import (
	"encoding/json"
	"testing"
	"time"

	"be-simpletracker/internal/clock"
	"be-simpletracker/internal/database"

	"gorm.io/gorm"
)

func TestEntryOf(t *testing.T) {
	num, text, at, by := 20.5, "after a run", time.Now(), uint(2)
	manual := func(set func(*BodyWeightLog)) BodyWeightLog {
		l := BodyWeightLog{
			Model: gorm.Model{ID: 7, CreatedAt: at, UpdatedAt: at}, Owner: database.Owner{UserID: 3},
			Date: clock.DayOf(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)), WeightLbs: 180,
		}
		set(&l)
		return l
	}
	for name, tc := range map[string]struct {
		log  BodyWeightLog
		want string
	}{
		"manual": {manual(func(*BodyWeightLog) {}), `{"ID":7,"date":"2026-01-15","weight_lbs":180}`},
		"logged by someone else": {manual(func(l *BodyWeightLog) { l.LoggedBy = &by }),
			`{"ID":7,"date":"2026-01-15","weight_lbs":180,"logged_by":2}`},
		"shown metric": {manual(func(l *BodyWeightLog) { l.BMI = &num }),
			`{"ID":7,"date":"2026-01-15","weight_lbs":180,"bmi":20.5,"imported":true}`},
		"metric not sent": {manual(func(l *BodyWeightLog) { l.WHR = &num }),
			`{"ID":7,"date":"2026-01-15","weight_lbs":180,"imported":true}`},
		"remarks": {manual(func(l *BodyWeightLog) { l.Remarks = &text }),
			`{"ID":7,"date":"2026-01-15","weight_lbs":180,"imported":true}`},
		"measured at": {manual(func(l *BodyWeightLog) { l.MeasuredAt = &at }),
			`{"ID":7,"date":"2026-01-15","weight_lbs":180,"imported":true}`},
	} {
		got, err := json.Marshal(entryOf(tc.log))
		if err != nil {
			t.Fatal(err)
		}
		if string(got) != tc.want {
			t.Errorf("%s: got %s, want %s", name, got, tc.want)
		}
	}
}
