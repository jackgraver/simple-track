package progress

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"time"
)

const dayLayout = "2006-01-02"

// Day is a calendar date with no time or zone, stored in a Postgres `date` column and sent as
// "YYYY-MM-DD". Progress dates are days in the user's own timezone (Settings.Timezone).
type Day struct{ t time.Time }

func DayOf(t time.Time) Day {
	return Day{time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)}
}

func ParseDay(s string) (Day, error) {
	t, err := time.Parse(dayLayout, s)
	if err != nil {
		return Day{}, fmt.Errorf("invalid date %q, want YYYY-MM-DD", s)
	}
	return Day{t}, nil
}

func (d Day) String() string               { return d.t.Format(dayLayout) }
func (d Day) Time() time.Time              { return d.t }
func (d Day) IsZero() bool                 { return d.t.IsZero() }
func (d Day) Weekday() time.Weekday        { return d.t.Weekday() }
func (d Day) AddDays(n int) Day            { return Day{d.t.AddDate(0, 0, n)} }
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

func (d *Day) Scan(v any) error {
	switch x := v.(type) {
	case time.Time:
		*d = DayOf(x)
		return nil
	case string:
		p, err := ParseDay(x)
		*d = p
		return err
	case []byte:
		p, err := ParseDay(string(x))
		*d = p
		return err
	}
	return fmt.Errorf("progress.Day: cannot scan %T", v)
}
