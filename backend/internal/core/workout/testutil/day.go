package testutil

import (
	"be-simpletracker/internal/clock"
	"be-simpletracker/internal/userday"
)

// Day is offset days before today for a user with no saved zone.
func Day(offset int) clock.Day { return clock.DayOf(userday.ServerMidnight(offset)) }
