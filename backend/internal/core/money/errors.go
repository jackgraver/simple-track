package money

import (
	"net/http"

	"be-simpletracker/internal/api/apierr"
)

// ErrForbidden means the caller can see the row but may not change it (a shared contribution
// type they didn't create, or an admin-only delete).
var ErrForbidden = apierr.New(http.StatusForbidden, "not allowed")
