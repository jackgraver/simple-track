// Package facts loads the raw material of a progress week from the data the app already keeps.
package facts

import (
	"context"

	"be-simpletracker/internal/core/progress/engine"
	"be-simpletracker/internal/core/progress/models"
)

// Source returns daily facts for every day in [from, to] (oldest first, none missing) and the lift
// sessions of exerciseIDs from the start of history to the end of to.
type Source interface {
	Load(ctx context.Context, from, to models.Day, exerciseIDs []uint) (engine.Facts, error)
}
