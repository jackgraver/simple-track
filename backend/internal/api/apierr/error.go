package apierr

import (
	"errors"
	"fmt"
	"net/http"

	"be-simpletracker/internal/database"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgconn"
)

// NotFoundMessage is the body of every "not found or not yours" answer. One message for both, so
// a response never tells a user whether someone else's row exists.
const NotFoundMessage = "not found"

// Error is a service error that carries its own answer: a 4xx status and a message we wrote, safe
// to show the client. Services return one (as a sentinel, or wrapped with %w) and handlers pass it
// to Respond.
type Error struct {
	Status int
	Msg    string
	base   *Error
}

func (e *Error) Error() string { return e.Msg }

// Is lets errors.Is match the sentinel a Withf error came from.
func (e *Error) Is(target error) bool {
	t, ok := target.(*Error)
	return ok && e.base != nil && e.base == t
}

// Withf returns e with a detail appended to its message ("invalid request: no meals to reorder").
// errors.Is still matches e.
func (e *Error) Withf(format string, args ...any) error {
	return &Error{Status: e.Status, Msg: e.Msg + ": " + fmt.Sprintf(format, args...), base: e}
}

// New makes an Error, usually a package-level sentinel.
func New(status int, msg string) *Error { return &Error{Status: status, Msg: msg} }

// Invalid is a mistake the client made (a missing field, a number out of range), answered as 400.
func Invalid(msg string) error { return New(http.StatusBadRequest, msg) }

// Invalidf is Invalid with a formatted message.
func Invalidf(format string, args ...any) error { return Invalid(fmt.Sprintf(format, args...)) }

// Respond answers an error from a service:
//   - an *Error: its own status and message
//   - a row that is missing or someone else's: 404 {"error":"not found"}
//   - a unique-index race (two requests creating the same row at once): 409
//   - anything else: a logged 500 with a fixed message
//
// Database error text never reaches the client.
func Respond(c *gin.Context, err error) {
	var e *Error
	switch {
	case errors.As(err, &e) && e.Status < http.StatusInternalServerError:
		write(c, e.Status, e.Msg)
	case database.IsNotFound(err):
		NotFound(c, NotFoundMessage)
	case isUniqueViolation(err):
		Conflict(c, "Already exists, reload and try again")
	default:
		Internal(c, err)
	}
}

func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}
