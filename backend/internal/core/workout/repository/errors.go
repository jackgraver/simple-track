package workoutrepo

import (
	"net/http"

	"be-simpletracker/internal/api/apierr"
)

// ErrForbidden means the caller can see a shared exercise but may not change it (not its creator
// or the admin), or tried an admin-only action. A 403: catalog rows are visible to everyone, so it
// leaks nothing.
var ErrForbidden = apierr.New(http.StatusForbidden, "You can't change this exercise")

// ErrNotInPlan is returned when removing an exercise the caller's plan doesn't contain. (A plan
// that is missing or someone else's is ErrNotFound, "not found", like everywhere else.)
var ErrNotInPlan = apierr.New(http.StatusNotFound, "Exercise not in plan")

// ErrExerciseInUse means a shared exercise can't be deleted because someone's plan or log still
// uses it.
var ErrExerciseInUse = apierr.New(http.StatusConflict, "Exercise is still used by a routine or workout")

// ErrProgramActive keeps the schedule from losing the program it runs on.
var ErrProgramActive = apierr.New(http.StatusConflict, "Make another program active before deleting this one")
