package service

import (
	"context"
	"time"

	"be-simpletracker/internal/api/apierr"
	"be-simpletracker/internal/clock"
	"be-simpletracker/internal/core/progress/models"
	"be-simpletracker/internal/database"
)

// DefaultSettings apply until the user saves their own: weeks start on Monday, days follow the
// server's zone, as in userday.Zone.
var DefaultSettings = models.Settings{WeekStartsOn: int(time.Monday), Timezone: time.Local.String()}

func GetSettings(ctx context.Context) (models.Settings, error) {
	var rows []models.Settings
	if err := database.From(ctx).Scopes(database.Owned(ctx)).Limit(1).Find(&rows).Error; err != nil {
		return models.Settings{}, err
	}
	if len(rows) == 0 {
		return DefaultSettings, nil
	}
	rows[0].Saved = true
	return rows[0], nil
}

func SaveSettings(ctx context.Context, weekStartsOn int, timezone string) (models.Settings, error) {
	if weekStartsOn < 0 || weekStartsOn > 6 {
		return models.Settings{}, apierr.Invalid("week_starts_on must be 0 (Sunday) to 6 (Saturday)")
	}
	if _, err := loadLocation(timezone); err != nil {
		return models.Settings{}, err
	}
	id, ok := database.CurrentIdentity(ctx)
	if !ok {
		return models.Settings{}, database.ErrNoIdentity
	}
	now := clock.Now()
	err := database.From(ctx).Exec(`INSERT INTO progress_settings (user_id, created_at, updated_at, week_starts_on, timezone)
		VALUES (?, ?, ?, ?, ?)
		ON CONFLICT (user_id) DO UPDATE SET updated_at = EXCLUDED.updated_at,
			week_starts_on = EXCLUDED.week_starts_on, timezone = EXCLUDED.timezone`,
		id.Owner(), now, now, weekStartsOn, timezone).Error
	if err != nil {
		return models.Settings{}, err
	}
	return GetSettings(ctx)
}

const maxRangeGrams = 1000

// SaveMacroRanges replaces all four bounds. It needs saved week settings: creating the row here
// would mark the default timezone as one the user chose.
func SaveMacroRanges(ctx context.Context, r models.MacroRanges) (models.Settings, error) {
	if err := validateRange("protein", r.ProteinMinG, r.ProteinMaxG); err != nil {
		return models.Settings{}, err
	}
	if err := validateRange("fat", r.FatMinG, r.FatMaxG); err != nil {
		return models.Settings{}, err
	}
	res := database.From(ctx).Model(&models.Settings{}).Scopes(database.Owned(ctx)).Updates(map[string]any{
		"protein_min_g": r.ProteinMinG, "protein_max_g": r.ProteinMaxG,
		"fat_min_g": r.FatMinG, "fat_max_g": r.FatMaxG,
	})
	if res.Error != nil {
		return models.Settings{}, res.Error
	}
	if res.RowsAffected == 0 {
		return models.Settings{}, conflict("save your week settings first")
	}
	return GetSettings(ctx)
}

func validateRange(macro string, lo, hi *int) error {
	for _, g := range []*int{lo, hi} {
		if g != nil && (*g < 0 || *g > maxRangeGrams) {
			return apierr.Invalidf("%s must be between 0 and %d g", macro, maxRangeGrams)
		}
	}
	if lo != nil && hi != nil && *lo > *hi {
		return apierr.Invalidf("%s minimum can't be above its maximum", macro)
	}
	return nil
}

func loadLocation(name string) (*time.Location, error) {
	if name == "" || name == "Local" {
		return nil, apierr.Invalid("timezone must be an IANA name like America/Toronto")
	}
	loc, err := time.LoadLocation(name)
	if err != nil {
		return nil, apierr.Invalid("unknown timezone")
	}
	return loc, nil
}
