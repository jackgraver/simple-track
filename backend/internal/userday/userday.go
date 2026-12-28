// Package userday answers "what day is it?" for the signed-in user. It is the only place request
// code gets today from: the user's saved time zone (progress settings, else the server's), with
// the day starting at clock.DayStartHour. The SPA applies the same rule (frontend/src/utils/today.ts)
// with the zone from /auth/me, so day offsets mean the same day on both sides.
//
// When someone acts on another user's data (sharing), the day is still their own: they pick days
// from their own screen, and row-level security hides the owner's settings from them.
package userday

import (
	"context"
	"time"

	"be-simpletracker/internal/clock"
	"be-simpletracker/internal/database"
)

// Zone is the signed-in user's time zone, the server's until they save one.
func Zone(ctx context.Context) (*time.Location, error) {
	id, ok := database.CurrentIdentity(ctx)
	if !ok {
		return nil, database.ErrNoIdentity
	}
	var names []string
	err := database.From(ctx).Table("progress_settings").Where("user_id = ?", id.UserID).
		Limit(1).Pluck("timezone", &names).Error
	if err != nil {
		return nil, err
	}
	if len(names) == 0 {
		return time.Local, nil
	}
	return LoadZone(names[0]), nil
}

// LoadZone is the location of a saved zone name, UTC when it doesn't load.
func LoadZone(name string) *time.Location {
	loc, err := time.LoadLocation(name)
	if err != nil {
		return time.UTC
	}
	return loc
}

// Today is the signed-in user's current day.
func Today(ctx context.Context) (clock.Day, error) {
	loc, err := Zone(ctx)
	if err != nil {
		return clock.Day{}, err
	}
	return clock.DayAt(clock.Now(), loc), nil
}

// Midnight is the stored form (clock.Day.Midnight) of the day offset days before the user's today.
func Midnight(ctx context.Context, offset int) (time.Time, error) {
	today, err := Today(ctx)
	if err != nil {
		return time.Time{}, err
	}
	return today.AddDays(-offset).Midnight(), nil
}

// MonthStart is the stored form of the 1st of the month offset months after the user's current one.
func MonthStart(ctx context.Context, offset int) (time.Time, error) {
	today, err := Today(ctx)
	if err != nil {
		return time.Time{}, err
	}
	t := today.Time()
	return time.Date(t.Year(), t.Month()+time.Month(offset), 1, 0, 0, 0, 0, time.Local), nil
}

// ServerMidnight is Midnight for a user with no saved zone. For seeds and tests, which have no
// signed-in user; request code uses Midnight.
func ServerMidnight(offset int) time.Time {
	return clock.DayAt(clock.Now(), time.Local).AddDays(-offset).Midnight()
}
