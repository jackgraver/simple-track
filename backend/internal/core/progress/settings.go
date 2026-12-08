package progress

import (
	"context"
	"time"

	"be-simpletracker/internal/clock"
	"be-simpletracker/internal/core/tracking/common"
	"be-simpletracker/internal/database"
)

// DefaultSettings apply until the user saves their own: weeks start on Monday, days end at UTC
// midnight.
var DefaultSettings = Settings{WeekStartsOn: int(time.Monday), Timezone: "UTC"}

func GetSettings(ctx context.Context) (Settings, error) {
	var rows []Settings
	if err := database.From(ctx).Scopes(database.Owned(ctx)).Limit(1).Find(&rows).Error; err != nil {
		return Settings{}, err
	}
	if len(rows) == 0 {
		return DefaultSettings, nil
	}
	return rows[0], nil
}

func SaveSettings(ctx context.Context, weekStartsOn int, timezone string) (Settings, error) {
	if weekStartsOn < 0 || weekStartsOn > 6 {
		return Settings{}, common.Invalid("week_starts_on must be 0 (Sunday) to 6 (Saturday)")
	}
	if _, err := loadLocation(timezone); err != nil {
		return Settings{}, err
	}
	id, ok := database.CurrentIdentity(ctx)
	if !ok {
		return Settings{}, database.ErrNoIdentity
	}
	now := clock.Now()
	err := database.From(ctx).Exec(`INSERT INTO progress_settings (user_id, created_at, updated_at, week_starts_on, timezone)
		VALUES (?, ?, ?, ?, ?)
		ON CONFLICT (user_id) DO UPDATE SET updated_at = EXCLUDED.updated_at,
			week_starts_on = EXCLUDED.week_starts_on, timezone = EXCLUDED.timezone`,
		id.UserID, now, now, weekStartsOn, timezone).Error
	if err != nil {
		return Settings{}, err
	}
	return GetSettings(ctx)
}

func loadLocation(name string) (*time.Location, error) {
	if name == "" || name == "Local" {
		return nil, common.Invalid("timezone must be an IANA name like America/Toronto")
	}
	loc, err := time.LoadLocation(name)
	if err != nil {
		return nil, common.Invalid("unknown timezone")
	}
	return loc, nil
}

// Today is the current day in the user's timezone.
func (s Settings) Today() Day {
	loc, err := time.LoadLocation(s.Timezone)
	if err != nil {
		loc = time.UTC
	}
	return DayOf(clock.Now().In(loc))
}

// WeekStart is the first day of the gym week that contains d.
func (s Settings) WeekStart(d Day) Day {
	back := (int(d.Weekday()) - s.WeekStartsOn + 7) % 7
	return d.AddDays(-back)
}
