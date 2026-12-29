package workout_test

import (
	"fmt"
	"net/http"
	"testing"

	"be-simpletracker/internal/core/workout"
	"be-simpletracker/internal/core/workout/models"
	"be-simpletracker/internal/core/workout/testutil"
	"be-simpletracker/internal/database"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func scheduleRouter(t *testing.T) (*gin.Engine, *gorm.DB, models.WorkoutProgram) {
	t.Helper()
	db := testutil.SetupTestDB(t)
	var program models.WorkoutProgram
	if err := db.Where("is_active = ?", true).First(&program).Error; err != nil {
		t.Fatal(err)
	}
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(database.Middleware(db))
	workout.Register(r.Group("/workout", func(c *gin.Context) {
		if err := database.SetIdentity(c.Request.Context(), testutil.Identity); err != nil {
			t.Fatal(err)
		}
		c.Next()
	}))
	return r, db, program
}

func TestSetPlanSchedule(t *testing.T) {
	r, db, program := scheduleRouter(t)
	plan := models.WorkoutPlan{Name: "Conditioning", WorkoutProgramID: &program.ID, ScheduleKind: models.ScheduleWeekly, ScheduleEvery: 1}
	if err := db.Create(&plan).Error; err != nil {
		t.Fatal(err)
	}
	path := fmt.Sprintf("/workout/plans/%d/schedule", plan.ID)

	cases := []struct {
		name, body string
		code       int
		kind       string
		every      float64
		anchor     any
	}{
		{"every n days", `{"kind":"every_n_days","every":3,"anchor":"2026-12-07"}`, 200, "every_n_days", 3, "2026-12-07"},
		{"monthly drops the anchor", `{"kind":"monthly","every":2,"anchor":"2026-12-07"}`, 200, "monthly", 2, nil},
		{"every n weeks", `{"kind":"weekly","every":2,"anchor":"2026-12-06"}`, 200, "weekly", 2, "2026-12-06"},
		{"plain weekly, every defaults to 1", `{"kind":"weekly"}`, 200, "weekly", 1, nil},
		{"every n days needs an anchor", `{"kind":"every_n_days","every":3}`, 400, "", 0, nil},
		{"every n weeks needs an anchor", `{"kind":"weekly","every":2}`, 400, "", 0, nil},
		{"monthly is 1st to 5th", `{"kind":"monthly","every":6}`, 400, "", 0, nil},
		{"every is capped", `{"kind":"every_n_days","every":366,"anchor":"2026-12-07"}`, 400, "", 0, nil},
		{"unknown kind", `{"kind":"yearly"}`, 400, "", 0, nil},
		{"bad anchor", `{"kind":"every_n_days","every":2,"anchor":"12/07/2026"}`, 400, "", 0, nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			code, out := do(t, r, http.MethodPut, path, tc.body)
			if code != tc.code {
				t.Fatalf("status %d, want %d: %v", code, tc.code, out)
			}
			if tc.code != 200 {
				return
			}
			got := out["plan"].(map[string]any)
			if got["schedule_kind"] != tc.kind || got["schedule_every"] != tc.every || got["schedule_anchor"] != tc.anchor {
				t.Fatalf("plan schedule %v/%v/%v, want %v/%v/%v",
					got["schedule_kind"], got["schedule_every"], got["schedule_anchor"], tc.kind, tc.every, tc.anchor)
			}
		})
	}

	if code, _ := do(t, r, http.MethodPut, "/workout/plans/9999/schedule", `{"kind":"weekly"}`); code != http.StatusNotFound {
		t.Fatalf("missing plan: status %d, want 404", code)
	}
}

func TestGetSchedule(t *testing.T) {
	r, db, program := scheduleRouter(t)
	plan := models.WorkoutPlan{Name: "Conditioning", WorkoutProgramID: &program.ID, ScheduleKind: models.ScheduleWeekly, ScheduleEvery: 1}
	if err := db.Create(&plan).Error; err != nil {
		t.Fatal(err)
	}
	if code, out := do(t, r, http.MethodPut, fmt.Sprintf("/workout/plans/%d/schedule", plan.ID),
		`{"kind":"every_n_days","every":2,"anchor":"2026-12-08"}`); code != 200 {
		t.Fatalf("set schedule: %d %v", code, out)
	}

	code, out := do(t, r, http.MethodGet, "/workout/schedule?from=2026-12-07&to=2026-12-13", "")
	if code != 200 {
		t.Fatalf("status %d: %v", code, out)
	}
	days := out["days"].(map[string]any)
	if len(days) != 7 {
		t.Fatalf("want 7 days, got %d: %v", len(days), days)
	}
	for date, want := range map[string]bool{"2026-12-07": false, "2026-12-08": true, "2026-12-09": false, "2026-12-10": true, "2026-12-12": true, "2026-12-13": false} {
		has := false
		for _, id := range days[date].([]any) {
			if id == float64(plan.ID) {
				has = true
			}
		}
		if has != want {
			t.Errorf("%s: conditioning due=%v, want %v (%v)", date, has, want, days[date])
		}
	}

	for _, q := range []string{"from=2026-12-07", "from=2026-12-10&to=2026-12-07", "from=2026-12-01&to=2027-02-01", "from=x&to=y"} {
		if code, _ := do(t, r, http.MethodGet, "/workout/schedule?"+q, ""); code != http.StatusBadRequest {
			t.Errorf("%s: status %d, want 400", q, code)
		}
	}
}
