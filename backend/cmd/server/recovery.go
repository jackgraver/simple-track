package main

import (
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"runtime/debug"
	"strings"

	"be-simpletracker/internal/logx"

	"github.com/gin-gonic/gin"
)

// recovery turns a handler panic into a structured error line (event http.panic, with the
// request ID, user, method, route pattern, panic value and stack) and a generic 500. It replaces
// gin.Recovery, which dumps the raw request (path, query, headers incl. cookies) to stderr.
// Only the route pattern is logged, never the path, query, headers or body.
func recovery() gin.HandlerFunc {
	return gin.CustomRecoveryWithWriter(io.Discard, func(c *gin.Context, recovered any) {
		route := c.FullPath()
		if route == "" {
			route = "(no route)"
		}
		log := logx.From(c)

		if isClientGone(recovered) {
			// Nobody is left to answer and the stack says nothing useful.
			log.Warn("client went away during request", "event", "http.panic",
				"method", c.Request.Method, "route", route, "panic", panicText(recovered), "client_gone", true)
			// Nothing reaches the client, but the access-log line shouldn't read as a 200.
			c.Status(statusClientClosed)
			c.Abort()
			return
		}

		log.Error("panic in handler", "event", "http.panic",
			"method", c.Request.Method, "route", route,
			"panic", panicText(recovered), "stack", string(debug.Stack()))
		if c.Writer.Written() {
			c.Abort()
			return
		}
		c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "Internal server error"})
	})
}

// isClientGone mirrors gin's check: http.ErrAbortHandler and broken-pipe / reset connections.
func isClientGone(recovered any) bool {
	err, ok := recovered.(error)
	if !ok {
		return false
	}
	if errors.Is(err, http.ErrAbortHandler) {
		return true
	}
	var ne *net.OpError
	if errors.As(err, &ne) {
		var se *os.SyscallError
		if errors.As(ne, &se) {
			msg := strings.ToLower(se.Error())
			return strings.Contains(msg, "broken pipe") || strings.Contains(msg, "connection reset by peer")
		}
	}
	return false
}

// statusClientClosed is nginx's 499 "client closed request", for the access log only.
const statusClientClosed = 499

// panicText is the panic value, cut short: a panic message can carry user data.
func panicText(v any) string { return logx.Truncate(fmt.Sprint(v), 200) }
