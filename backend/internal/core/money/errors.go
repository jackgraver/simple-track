package money

import (
	"context"
	"net/http"

	"be-simpletracker/internal/api/apierr"
	"be-simpletracker/internal/database"
)

// invalid is bad input, answered as 400 with its message.
func invalid(format string, args ...any) error {
	return apierr.Invalidf(format, args...)
}

// ErrForbidden means the caller can see the row but may not change it (a shared contribution
// type they didn't create, or an admin-only delete). It maps to HTTP 403.
var ErrForbidden = apierr.New(http.StatusForbidden, "not allowed")

// caller is the signed-in user; without one, shared-catalog checks can't be made.
func caller(ctx context.Context) (database.Identity, error) {
	id, ok := database.CurrentIdentity(ctx)
	if !ok {
		return database.Identity{}, database.ErrNoIdentity
	}
	return id, nil
}

func validYear(year int) bool {
	return year >= 1900 && year <= 9999
}
