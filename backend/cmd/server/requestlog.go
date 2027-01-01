package main

import (
	"log/slog"
	"net/http"
	"time"

	"be-simpletracker/internal/events"
	"be-simpletracker/internal/logx"

	"github.com/gin-gonic/gin"
)

// requestLogger writes one structured access-log line per request (a "wide event"): who, what
// and how it went, plus anything the request added along the way (logx.Event steps, database
// stats). It logs the matched route pattern (/media/:id), never the raw path or query string,
// so search terms and anything else users put in URLs stay out of the server log.
// Unmatched paths log as "(no route)".
//
// It also gives the request its ID (always generated here, never taken from the client), sets
// it as X-Request-Id on the response and puts the logx.Event on the request context. The user
// is filled in later by AuthMiddleware, which is why the line is written after c.Next().
func requestLogger() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		ev := logx.NewEvent()
		c.Request = c.Request.WithContext(logx.WithEvent(c.Request.Context(), ev))
		c.Header("X-Request-Id", ev.RequestID())

		c.Next()

		route := c.FullPath()
		if route == "" {
			route = "(no route)"
		}
		status := c.Writer.Status()
		if route == healthRoute && status < http.StatusInternalServerError {
			return // probes would drown the log; failures still show
		}
		event := "http.request"
		if route == events.Route && status == http.StatusOK {
			event = "http.stream" // its latency is how long the stream was open
		}
		attrs := []slog.Attr{slog.String("event", event)}
		attrs = append(attrs, ev.Identity()...)
		attrs = append(attrs,
			slog.String("method", c.Request.Method),
			slog.String("route", route),
			slog.Int("status", status),
			slog.Float64("latency_ms", float64(time.Since(start).Microseconds())/1000),
			slog.Int("bytes", max(c.Writer.Size(), 0)),
			slog.String("client_ip", c.ClientIP()),
		)
		attrs = append(attrs, ev.Attrs()...)
		slog.LogAttrs(c.Request.Context(), statusLevel(status), "request", attrs...)
	}
}

const healthRoute = "/health"

func statusLevel(status int) slog.Level {
	switch {
	case status >= http.StatusInternalServerError:
		return slog.LevelError
	case status >= http.StatusBadRequest:
		return slog.LevelWarn
	default:
		return slog.LevelInfo
	}
}
