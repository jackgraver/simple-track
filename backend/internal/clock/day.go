package clock

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"time"
)

const dayLayout = time.DateOnly

// DayStartHour is when a new day starts: 4 a.m., so a workout or snack past midnight still counts
// for the day it belongs to. The SPA has the same constant (frontend/src/utils/today.ts).
const DayStartHour = 4

// Day is a calendar date with no time or zone, stored in a Postgres `date` column and sent as
// "YYYY-MM-DD". It holds UTC midnight, so the difference between two Days is whole days.
type Day struct{ t time.Time }

// DayOf is the calendar day t falls on in its own location.
func DayOf(t time.Time) Day {
	return Day{time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)}
}

// DayAt is the day the instant t belongs to for someone in loc, given DayStartHour.
func DayAt(t time.Time, loc *time.Location) Day {
	t = t.In(loc)
	day := DayOf(t)
	if t.Hour() < DayStartHour {
		return day.AddDays(-1)
	}
	return day
}

// StartIn is the instant d begins for someone in loc: the earliest t for which DayAt(t, loc) is d.
func (d Day) StartIn(loc *time.Location) time.Time {
	return time.Date(d.t.Year(), d.t.Month(), d.t.Day(), DayStartHour, 0, 0, 0, loc)
}

func ParseDay(s string) (Day, error) {
	t, err := time.Parse(dayLayout, s)
	if err != nil {
		return Day{}, fmt.Errorf("invalid date %q, want YYYY-MM-DD", s)
	}
	return Day{t}, nil
}

// Midnight is the start of d in the server's zone, as money's timestamptz columns store a date.
func (d Day) Midnight() time.Time {
	return time.Date(d.t.Year(), d.t.Month(), d.t.Day(), 0, 0, 0, 0, time.Local)
}

func (d Day) String() string               { return d.t.Format(dayLayout) }
func (d Day) Time() time.Time              { return d.t }
func (d Day) IsZero() bool                 { return d.t.IsZero() }
func (d Day) Weekday() time.Weekday        { return d.t.Weekday() }
func (d Day) AddDays(n int) Day            { return Day{d.t.AddDate(0, 0, n)} }
func (d Day) DaysSince(o Day) int          { return int(d.t.Sub(o.t).Hours() / 24) }
func (d Day) Before(o Day) bool            { return d.t.Before(o.t) }
func (d Day) After(o Day) bool             { return d.t.After(o.t) }
func (d Day) MarshalJSON() ([]byte, error) { return json.Marshal(d.String()) }

func (d *Day) UnmarshalJSON(b []byte) error {
	var s string
	if err := json.Unmarshal(b, &s); err != nil {
		return err
	}
	p, err := ParseDay(s)
	if err != nil {
		return err
	}
	*d = p
	return nil
}

func (d Day) Value() (driver.Value, error) { return d.String(), nil }

// Scan reads a date column. SQLite (the module tests) can hand back a full timestamp string, so
// only its date part is read.
func (d *Day) Scan(v any) error {
	switch x := v.(type) {
	case time.Time:
		*d = DayOf(x)
		return nil
	case string:
		return d.scanString(x)
	case []byte:
		return d.scanString(string(x))
	}
	return fmt.Errorf("clock.Day: cannot scan %T", v)
}

func (d *Day) scanString(s string) error {
	if len(s) > len(dayLayout) {
		s = s[:len(dayLayout)]
	}
	p, err := ParseDay(s)
	*d = p
	return err
}
