// Package events tells open apps that something they show has changed (docs/ARCHITECTURE.md, "Live
// sync"). A signal only names a topic; the app refetches through the normal API, which decides
// what it may see. Signals can be lost: the app also refetches when it reconnects or gets focus.
package events

import (
	"context"
	"log/slog"

	"be-simpletracker/internal/database"
	"be-simpletracker/internal/logx"

	"github.com/gin-gonic/gin"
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

type hubKey struct{}

// Middleware gives requests the hub. Without it Changed does nothing and Register's route is 503.
func Middleware(h *Hub) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Request = c.Request.WithContext(context.WithValue(c.Request.Context(), hubKey{}, h))
		c.Next()
	}
}

func hubFrom(ctx context.Context) *Hub {
	if gc, ok := ctx.(*gin.Context); ok && gc.Request != nil {
		ctx = gc.Request.Context()
	}
	h, _ := ctx.Value(hubKey{}).(*Hub)
	return h
}

// Publishes is route middleware: when the request commits, t's audience is told it changed.
func Publishes(t Topic) gin.HandlerFunc {
	return func(c *gin.Context) {
		Changed(c.Request.Context(), t)
		c.Next()
	}
}

// Changed tells t's audience, as it is now, that t changed, once the request commits. Before the
// commit they would refetch the old data. It never fails the request. Call it directly when
// Publishes doesn't fit: a write that changes the audience calls it while the people to tell are
// still in it.
func Changed(ctx context.Context, t Topic) {
	h := hubFrom(ctx)
	if h == nil {
		return
	}
	var users []uint
	err := database.Optional(ctx, func() (err error) {
		users, err = t.audience(ctx)
		return err
	})
	if err != nil {
		if !logx.ClientGone(ctx) {
			logx.From(ctx).Error("events: audience lookup failed", slog.String("event", "events.audience_failed"), slog.String("topic", t.name), slog.Any("err", err))
		}
		return
	}
	database.AfterCommit(ctx, func() { h.publish(users, t.name) })
}
