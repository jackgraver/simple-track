// Package bind reads request input in handlers and answers a 400 itself when it's malformed, so a
// handler only checks the bool and returns.
package bind

import (
	"strconv"

	"be-simpletracker/internal/api/apierr"

	"github.com/gin-gonic/gin"
)

// JSON decodes the request body into v. A body that doesn't bind (including failed `binding` tags)
// is answered with a fixed message: the bind error names Go types and fields.
func JSON(c *gin.Context, v any) bool {
	if err := c.ShouldBindJSON(v); err != nil {
		apierr.BadRequest(c, "Invalid request body")
		return false
	}
	return true
}

// ID reads a positive integer path parameter such as :id or :planId.
func ID(c *gin.Context, param string) (uint, bool) {
	id, err := strconv.ParseUint(c.Param(param), 10, 32)
	if err != nil || id == 0 {
		apierr.BadRequest(c, "Invalid "+param)
		return 0, false
	}
	return uint(id), true
}
