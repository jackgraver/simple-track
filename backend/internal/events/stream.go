package events

import (
	"errors"
	"fmt"
	"net/http"
	"time"

	"be-simpletracker/internal/core/auth"

	"github.com/gin-gonic/gin"
)

// Route is where the stream is mounted.
const Route = "/events"

const (
	heartbeatEvery = 25 * time.Second
	// maxAge ends a stream so the client reconnects through auth.Gate, which notices a session
	// revoked since.
	maxAge       = 10 * time.Minute
	writeTimeout = 10 * time.Second
	// retryDelay is how long the browser waits before reconnecting.
	retryDelay = 2 * time.Second
)

func Register(g *gin.RouterGroup) {
	g.GET("", getEvents)
}

// getEvents streams the signed-in user's signals as server-sent events. It must not touch
// database.From: the transaction would hold a pooled connection for as long as the stream is open.
func getEvents(c *gin.Context) {
	h := eventHubFrom(c)
	if h == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "Live updates are unavailable"})
		return
	}
	s, unsubscribe, err := h.subscribe(auth.MustUser(c).ID)
	switch {
	case errors.Is(err, errTooMany):
		c.JSON(http.StatusTooManyRequests, gin.H{"error": "Too many open tabs for live updates"})
		return
	case err != nil:
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "Live updates are unavailable"})
		return
	}
	defer unsubscribe()

	rc := http.NewResponseController(c.Writer)
	// The server's read timeout would cancel the request context mid-stream.
	if err := rc.SetReadDeadline(time.Time{}); err != nil && !errors.Is(err, http.ErrNotSupported) {
		return
	}
	send := func(text string) bool {
		// Replaces the server's write timeout, which covers the whole response.
		if err := rc.SetWriteDeadline(time.Now().Add(writeTimeout)); err != nil && !errors.Is(err, http.ErrNotSupported) {
			return false
		}
		if _, err := c.Writer.WriteString(text); err != nil {
			return false
		}
		return rc.Flush() == nil
	}

	c.Header("Content-Type", "text/event-stream")
	// no-transform: Caddy must not compress the stream, which would buffer it.
	c.Header("Cache-Control", "no-store, no-transform")
	if !send(fmt.Sprintf("retry: %d\n\n", retryDelay.Milliseconds())) {
		return
	}

	heartbeat := time.NewTicker(heartbeatEvery)
	defer heartbeat.Stop()
	expired := time.NewTimer(maxAge)
	defer expired.Stop()
	for {
		select {
		case <-c.Request.Context().Done():
			return
		case <-h.done:
			return
		case <-expired.C:
			return
		case <-heartbeat.C:
			if !send(": heartbeat\n\n") {
				return
			}
		case <-s.wake:
			for _, topic := range s.take() {
				if !send("event: changed\ndata: " + topic + "\n\n") {
					return
				}
			}
		}
	}
}
