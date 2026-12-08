package progress

import (
	"errors"

	"be-simpletracker/internal/core/tracking/common"
	"be-simpletracker/internal/utils/apierr"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgconn"
)

type conflictError struct{ msg string }

func (e *conflictError) Error() string { return e.msg }

func conflict(msg string) error { return &conflictError{msg} }

func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}

func respond(c *gin.Context, err error) {
	var cf *conflictError
	if errors.As(err, &cf) {
		apierr.Conflict(c, cf.msg)
		return
	}
	common.Respond(c, err)
}
