package services_test

import (
	"be-simpletracker/internal/core/workout/services"
	"be-simpletracker/internal/core/workout/testutil"
	"strings"
	"testing"
)

func TestDayState_skipCompleteReopen(t *testing.T) {
	db := testutil.SetupTestDB(t)
	ctx := testutil.Ctx(db)

	day, err := services.SetStepsSkipped(ctx, 0, []string{"lift-3", "cardio"}, true)
	if err != nil {
		t.Fatal(err)
	}
	if len(day.SkippedSteps) != 2 || day.CompletedAt != nil {
		t.Fatalf("after skip: %+v", day.SkippedSteps)
	}
	if day, err = services.SetStepsSkipped(ctx, 0, []string{"warmup", "warmup"}, true); err != nil || len(day.SkippedSteps) != 3 {
		t.Fatalf("repeated key in one request: %v %+v", err, day.SkippedSteps)
	}
	if day, err = services.SetStepsSkipped(ctx, 0, []string{"warmup"}, false); err != nil || len(day.SkippedSteps) != 2 {
		t.Fatalf("unskip warmup: %v %+v", err, day.SkippedSteps)
	}
	// Idempotent, and a mark can be taken off again.
	if day, err = services.SetStepsSkipped(ctx, 0, []string{"lift-3"}, true); err != nil || len(day.SkippedSteps) != 2 {
		t.Fatalf("repeat skip: %v %+v", err, day.SkippedSteps)
	}
	if day, err = services.SetStepsSkipped(ctx, 0, []string{"cardio"}, false); err != nil || len(day.SkippedSteps) != 1 {
		t.Fatalf("unskip: %v %+v", err, day.SkippedSteps)
	}

	done, err := services.CompleteDay(ctx, 0, []string{"warmup"})
	if err != nil {
		t.Fatal(err)
	}
	if done.CompletedAt == nil || len(done.SkippedSteps) != 2 {
		t.Fatalf("after complete: %v %+v", done.CompletedAt, done.SkippedSteps)
	}
	again, err := services.CompleteDay(ctx, 0, nil)
	if err != nil || !again.CompletedAt.Equal(*done.CompletedAt) {
		t.Fatalf("second complete should keep the first stamp: %v", err)
	}

	open, err := services.ReopenDay(ctx, 0)
	if err != nil {
		t.Fatal(err)
	}
	if open.CompletedAt != nil || len(open.SkippedSteps) != 2 {
		t.Fatalf("after reopen: %v %+v", open.CompletedAt, open.SkippedSteps)
	}
}

func TestDayState_rejectsUnknownStep(t *testing.T) {
	db := testutil.SetupTestDB(t)
	ctx := testutil.Ctx(db)
	if _, err := services.SetStepsSkipped(ctx, 0, []string{"lift-x"}, true); err == nil || !strings.Contains(err.Error(), "unknown step") {
		t.Fatalf("got %v", err)
	}
	if _, err := services.CompleteDay(ctx, 0, []string{"nope"}); err == nil {
		t.Fatal("want error")
	}
}
