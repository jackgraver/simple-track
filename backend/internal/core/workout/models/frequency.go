package models

const MaxEveryN = 52

var EverySession = Frequency{EveryN: 1}

// Frequency puts a plan item on every EveryN-th session of its routine: session k (1-based)
// when (k-1) % EveryN == EveryOffset. The zero value means every session.
type Frequency struct {
	EveryN      int `json:"every_n" gorm:"column:every_n;not null;default:1"`
	EveryOffset int `json:"every_offset" gorm:"column:every_offset;not null;default:0"`
}

func (f Frequency) every() int { return max(f.EveryN, 1) }

func (f Frequency) Always() bool { return f.every() == 1 }

// SessionsUntilDue is how many sessions after session the item next comes up; 0 when it's due on
// session itself.
func (f Frequency) SessionsUntilDue(session int) int {
	n := f.every()
	return ((f.EveryOffset-(session-1))%n + n) % n
}
