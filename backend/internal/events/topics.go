package events

import (
	"context"

	"be-simpletracker/internal/database"
)

// Topic is something clients can refetch. The frontend maps each name to its queries
// (frontend/src/api/liveSync.ts).
type Topic struct {
	name string
	// members is the SQL function that returns (as bigint[]) who sees the caller's data on this
	// topic, the caller included for their other devices.
	members string
}

// Grocery is the caller's grocery list, and who is in it.
var Grocery = Topic{name: "grocery", members: "app_grocery_members()"}

func (t Topic) audience(ctx context.Context) ([]uint, error) {
	var ids []uint
	err := database.From(ctx).Raw(`SELECT unnest(` + t.members + `)`).Scan(&ids).Error
	return ids, err
}
