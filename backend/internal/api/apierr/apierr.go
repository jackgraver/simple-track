package apierr

import (
	"net/http"

	"be-simpletracker/internal/logx"

	"github.com/gin-gonic/gin"
)

type body struct {
	Error string `json:"error"`
}

func write(c *gin.Context, status int, msg string) {
	c.AbortWithStatusJSON(status, body{Error: msg})
}

func BadRequest(c *gin.Context, msg string) { write(c, http.StatusBadRequest, msg) }

func NotFound(c *gin.Context, msg string) { write(c, http.StatusNotFound, msg) }

func Conflict(c *gin.Context, msg string) { write(c, http.StatusConflict, msg) }

func Unauthorized(c *gin.Context, msg string) { write(c, http.StatusUnauthorized, msg) }

func Forbidden(c *gin.Context, msg string) { write(c, http.StatusForbidden, msg) }

func Internal(c *gin.Context, err error) {
	// The route pattern, not the raw path: ids and search terms stay out of the log.
	route := c.FullPath()
	if route == "" {
		route = "(no route)"
	}
	if logx.ClientGone(c.Request.Context()) {
		logx.From(c).Info("client gone", "event", "http.client_gone", "method", c.Request.Method, "route", route, "err", err)
		c.AbortWithStatus(logx.StatusClientClosed)
		return
	}
	logx.From(c).Error("internal server error",
		"event", "http.internal_error",
		"method", c.Request.Method,
		"route", route,
		"err", err,
	)
	write(c, http.StatusInternalServerError, "Internal server error")
}
