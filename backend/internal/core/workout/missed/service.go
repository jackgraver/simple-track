package missed

import (
	"context"
	"time"

	"be-simpletracker/internal/core/workout/steps"
	"be-simpletracker/internal/core/workout/weight"
	"be-simpletracker/internal/database"
	"be-simpletracker/internal/userday"
)

func GetMissedYesterday(ctx context.Context) (date time.Time, missingWeight bool, missingSteps bool, err error) {
	if date, err = userday.Midnight(ctx, 1); err != nil {
		return time.Time{}, false, false, err
	}
	db := database.From(ctx)
	var weightCount int64
	if err = db.Model(&weight.BodyWeightLog{}).Scopes(database.Owned(ctx)).Where("date = ?", date).Count(&weightCount).Error; err != nil {
		return time.Time{}, false, false, err
	}
	var stepsCount int64
	if err = db.Model(&steps.StepLog{}).Scopes(database.Owned(ctx)).Where("date = ?", date).Count(&stepsCount).Error; err != nil {
		return time.Time{}, false, false, err
	}
	missingWeight = weightCount == 0
	missingSteps = stepsCount == 0
	return date, missingWeight, missingSteps, nil
}
