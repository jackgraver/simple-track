package models

const MaxEveryN = 52

type FrequencyUnit string

const (
	UnitSession FrequencyUnit = "session"
	UnitWeek    FrequencyUnit = "week"
	UnitMonth   FrequencyUnit = "month"
)

var EverySession = Frequency{EveryN: 1, EveryUnit: UnitSession}

// Frequency says how often a plan item comes up in its routine. In sessions: session k (1-based)
// when (k-1) % EveryN == EveryOffset. In weeks (Sunday to Saturday) or months: the first session in
// each period p (counted from the epoch) where p % EveryN == EveryOffset. The zero value means every
// session.
type Frequency struct {
	EveryN      int           `json:"every_n" gorm:"column:every_n;not null;default:1"`
	EveryOffset int           `json:"every_offset" gorm:"column:every_offset;not null;default:0"`
	EveryUnit   FrequencyUnit `json:"every_unit" gorm:"column:every_unit;not null;default:session"`
}

func (f Frequency) every() int { return max(f.EveryN, 1) }

func (f Frequency) Unit() FrequencyUnit {
	if f.EveryUnit == "" {
		return UnitSession
	}
	return f.EveryUnit
}

func (f Frequency) Always() bool { return f.Unit() == UnitSession && f.every() == 1 }

// SessionsUntilDue is how many sessions after session the item next comes up; 0 when it's due on
// session itself. Only meaningful in sessions.
func (f Frequency) SessionsUntilDue(session int) int {
	n := f.every()
	return ((f.EveryOffset-(session-1))%n + n) % n
}

// PeriodsUntilDue is how many periods after period p the next due one is; 0 when p is due.
func (f Frequency) PeriodsUntilDue(p int) int {
	n := f.every()
	return ((f.EveryOffset-p)%n + n) % n
}
