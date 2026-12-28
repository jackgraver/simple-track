package missed

import (
	"context"

	"be-simpletracker/internal/clock"
	"be-simpletracker/internal/core/workout/steps"
	"be-simpletracker/internal/core/workout/weight"
	"be-simpletracker/internal/database"
	"be-simpletracker/internal/userday"
)

func GetMissedYesterday(ctx context.Context) (date clock.Day, missingWeight bool, missingSteps bool, err error) {
	today, err := userday.Today(ctx)
	if err != nil {
		return clock.Day{}, false, false, err
	}
	date = today.AddDays(-1)
	db := database.From(ctx)
	var weightCount int64
	if err = db.Model(&weight.BodyWeightLog{}).Scopes(database.Owned(ctx)).Where("date = ?", date).Count(&weightCount).Error; err != nil {
		return clock.Day{}, false, false, err
	}
	var stepsCount int64
	if err = db.Model(&steps.StepLog{}).Scopes(database.Owned(ctx)).Where("date = ?", date).Count(&stepsCount).Error; err != nil {
		return clock.Day{}, false, false, err
	}
	missingWeight = weightCount == 0
	missingSteps = stepsCount == 0
	return date, missingWeight, missingSteps, nil
}
