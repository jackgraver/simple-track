// Package events tells open apps that something they show has changed (docs/ARCHITECTURE.md, "Live
// sync"). A signal only names a topic; the app refetches through the normal API, which decides
// what it may see. Signals can be lost: the app also refetches when it reconnects.
package events

import (
	"context"
	"log/slog"

	"be-simpletracker/internal/database"
	"be-simpletracker/internal/logx"

	"github.com/gin-gonic/gin"
)

type eventHubKey struct{}

// Middleware gives requests the event hub. Without it Changed does nothing and Register's route is
// 503.
func Middleware(h *EventHub) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Request = c.Request.WithContext(context.WithValue(c.Request.Context(), eventHubKey{}, h))
		c.Next()
	}
}

func eventHubFrom(ctx context.Context) *EventHub {
	if gc, ok := ctx.(*gin.Context); ok && gc.Request != nil {
		ctx = gc.Request.Context()
	}
	h, _ := ctx.Value(eventHubKey{}).(*EventHub)
	return h
}

// Publishes is route middleware: when the request commits, t's audience from before the handler ran is
// told it changed.
func Publishes(t Topic) gin.HandlerFunc {
	return func(c *gin.Context) {
		Changed(c.Request.Context(), t)
		c.Next()
	}
}

// Changed tells t's audience, as it is now, that t changed, once the request commits. Before the
// commit they would refetch the old data. It never fails the request. Call it directly for a write
// that adds people to the audience: Publishes looks it up before the handler runs.
func Changed(ctx context.Context, t Topic) {
	h := eventHubFrom(ctx)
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
