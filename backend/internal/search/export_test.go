package search

// SetLooseRules switches the abbreviation and edit-distance rules on or off (benchmarks compare
// the primary rules alone) and returns a func that restores the previous setting.
func SetLooseRules(on bool) (restore func()) {
	prev := looseRules
	looseRules = on
	return func() { looseRules = prev }
}
