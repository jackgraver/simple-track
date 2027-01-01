package events

import (
	"context"

	"be-simpletracker/internal/database"
)

// Topic is something clients can refetch. The frontend maps each name to its queries
// (frontend/src/api/liveSync.ts).
type Topic struct {
	name string
	// audience is who sees the caller's data on this topic, the caller included (their other
	// devices).
	audience func(ctx context.Context) ([]uint, error)
}

// Grocery is the caller's grocery list, and who is in it.
var Grocery = Topic{name: "grocery", audience: groceryMembers}

func groceryMembers(ctx context.Context) ([]uint, error) {
	db := database.From(ctx)
	if db.Dialector.Name() != "postgres" {
		id, _ := database.CurrentIdentity(ctx)
		return []uint{id.UserID}, nil
	}
	var ids []uint
	err := db.Raw(`SELECT unnest(app_grocery_members())`).Scan(&ids).Error
	return ids, err
}
