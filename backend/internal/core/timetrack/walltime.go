package timetrack

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"time"

	"be-simpletracker/internal/clock"
)

const (
	wireLayout = "2006-01-02T15:04"
	dbLayout   = "2006-01-02 15:04:05"
)

// WallTime is what a clock on the wall shows, to the minute and with no zone: "2026-12-28T09:00".
// It is held as UTC, so differences are plain clock arithmetic.
type WallTime struct{ t time.Time }

func ParseWallTime(s string) (WallTime, error) {
	t, err := time.Parse(wireLayout, s)
	if err != nil {
		return WallTime{}, fmt.Errorf("invalid time %q, want YYYY-MM-DDTHH:MM", s)
	}
	return WallTime{t}, nil
}

// At is minutes after midnight on day; more than 24 hours lands on a later day.
func At(day clock.Day, minutes int) WallTime {
	return WallTime{day.Time().Add(time.Duration(minutes) * time.Minute)}
}

// DayStart is when day begins for the user (clock.DayStartHour).
func DayStart(day clock.Day) WallTime { return At(day, clock.DayStartHour*60) }

// AddDays keeps the time of day.
func (w WallTime) AddDays(n int) WallTime { return WallTime{w.t.AddDate(0, 0, n)} }

func (w WallTime) String() string               { return w.t.Format(wireLayout) }
func (w WallTime) IsZero() bool                 { return w.t.IsZero() }
func (w WallTime) Sub(o WallTime) time.Duration { return w.t.Sub(o.t) }
func (w WallTime) MarshalJSON() ([]byte, error) { return json.Marshal(w.String()) }
func (w WallTime) Value() (driver.Value, error) { return w.t.Format(dbLayout), nil }

func (w *WallTime) UnmarshalJSON(b []byte) error {
	var s string
	if err := json.Unmarshal(b, &s); err != nil {
		return err
	}
	p, err := ParseWallTime(s)
	if err != nil {
		return err
	}
	*w = p
	return nil
}

func (w *WallTime) Scan(v any) error {
	t, ok := v.(time.Time)
	if !ok {
		return fmt.Errorf("timetrack.WallTime: cannot scan %T", v)
	}
	w.t = time.Date(t.Year(), t.Month(), t.Day(), t.Hour(), t.Minute(), 0, 0, time.UTC)
	return nil
}
