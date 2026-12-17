package apierr

import (
	"errors"
	"fmt"
	"net/http"

	"be-simpletracker/internal/database"

	"github.com/gin-gonic/gin"
)

// NotFoundMessage is the body of every "not found or not yours" answer. One message for both, so
// a response never tells a user whether someone else's row exists.
const NotFoundMessage = "not found"

// Error is a service error with its 4xx status and a message we wrote, safe to show the client.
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

// Withf appends a detail to e's message: "invalid request: no meals to reorder".
func (e *Error) Withf(format string, args ...any) error {
	return &Error{Status: e.Status, Msg: e.Msg + ": " + fmt.Sprintf(format, args...), base: e}
}

func New(status int, msg string) *Error { return &Error{Status: status, Msg: msg} }

// Invalid is a mistake the client made, answered as 400.
func Invalid(msg string) error { return New(http.StatusBadRequest, msg) }

func Invalidf(format string, args ...any) error { return Invalid(fmt.Sprintf(format, args...)) }

// Respond answers a service error. Database error text never reaches the client: anything that
// isn't an *Error, a missing row or a duplicate is a logged 500 with a fixed message.
func Respond(c *gin.Context, err error) {
	var e *Error
	switch {
	case errors.As(err, &e) && e.Status < http.StatusInternalServerError:
		write(c, e.Status, e.Msg)
	case database.IsNotFound(err):
		NotFound(c, NotFoundMessage)
	case database.IsUniqueViolation(err): // two requests creating the same row at once
		Conflict(c, "Already exists, reload and try again")
	default:
		Internal(c, err)
	}
}
