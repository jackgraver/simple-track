package weight_test

import (
	"net/http"
	"testing"

	"be-simpletracker/internal/core/auth"
	"be-simpletracker/internal/core/workout/steps"
	"be-simpletracker/internal/core/workout/weight"
	"be-simpletracker/internal/database"
	"be-simpletracker/internal/database/twousers"
	"be-simpletracker/internal/sharing"

	"github.com/gin-gonic/gin"
)

// Tracking shared with a grant (simple-track-173.6): Bob acts on Alice's weight and steps with
// X-Owner.

type trackingLog struct {
	Date      string   `json:"date"`
	WeightLbs float64  `json:"weight_lbs"`
	Steps     int      `json:"steps"`
	LoggedBy  *uint    `json:"logged_by"`
	BMI       *float64 `json:"bmi"`
}

func TestTrackingShared(t *testing.T) {
	h := twousers.New(t)
	api := h.RouterAt("/tracking", func(g *gin.RouterGroup) {
		weight.Register(g.Group("/weight"))
		steps.Register(g.Group("/steps"))
	})
	A, B := h.Alice, h.Bob
	carol := h.NewUser("carol", false)
	grant := func(access sharing.Access) {
		h.Share(A, B, sharing.Tracking, map[sharing.Node]sharing.Access{sharing.Tracking: access})
	}
	refused := func(rec *twousers.Response, need string) {
		t.Helper()
		var body struct{ Code, Node, Access string }
		rec.JSON(t, &body)
		if rec.Code != http.StatusForbidden || body.Code != auth.NotSharedCode || body.Node+":"+body.Access != need {
			t.Fatalf("%d %s, want 403 not_shared needing %s", rec.Code, rec.Body, need)
		}
	}
	logs := func(rec *twousers.Response) []trackingLog {
		t.Helper()
		var out struct{ Logs []trackingLog }
		rec.Status(t, http.StatusOK).JSON(t, &out)
		return out.Logs
	}
	day := func(date string, weightLbs float64, stepCount int) (map[string]any, map[string]any) {
		return map[string]any{"date": date, "weight_lbs": weightLbs}, map[string]any{"date": date, "steps": stepCount}
	}
	imp := map[string]any{"csv": "Date,Weight(lb),BMI\n2026.11.19,163.0,23.1\n"}

	w, s := day("2026-11-17", 180, 9000)
	api.Do(A, http.MethodPost, "/weight", w).Status(t, http.StatusOK)
	api.Do(A, http.MethodPost, "/steps", s).Status(t, http.StatusOK)

	refused(api.DoFor(B, A, http.MethodGet, "/weight", nil), "tracking:read")
	refused(api.DoFor(B, A, http.MethodGet, "/steps", nil), "tracking:read")

	// Read: Bob sees Alice's logs, can't change them, and his own stay his.
	grant(sharing.Read)
	if got := logs(api.DoFor(B, A, http.MethodGet, "/weight", nil)); len(got) != 1 || got[0].WeightLbs != 180 {
		t.Fatalf("bob's view of alice's weight: %+v", got)
	}
	if got := logs(api.DoFor(B, A, http.MethodGet, "/steps", nil)); len(got) != 1 || got[0].Steps != 9000 {
		t.Fatalf("bob's view of alice's steps: %+v", got)
	}
	if got := logs(api.Do(B, http.MethodGet, "/weight", nil)); len(got) != 0 {
		t.Fatalf("bob's own weight shows %+v, want none", got)
	}
	w, s = day("2026-11-18", 179, 10000)
	refused(api.DoFor(B, A, http.MethodPost, "/weight", w), "tracking:write")
	refused(api.DoFor(B, A, http.MethodPost, "/steps", s), "tracking:write")
	refused(api.DoFor(B, A, http.MethodPost, "/weight/import", imp), "tracking:write")
	refused(api.DoFor(B, A, http.MethodDelete, "/weight/2026-11-17", nil), "tracking:write")
	refused(api.DoFor(carol, A, http.MethodGet, "/weight", nil), "tracking:read")

	// Row-level security holds on its own: with the app's checks skipped, a read grant still
	// can't write Alice's logs.
	for _, row := range []any{&weight.BodyWeightLog{WeightLbs: 1}, &steps.StepLog{Steps: 1}} {
		ctx, end := h.Ctx(B)
		if err := database.SetOwner(ctx, A.ID); err != nil {
			t.Fatal(err)
		}
		if err := database.From(ctx).Create(row).Error; err == nil {
			t.Fatalf("bob wrote alice's %T with a read grant", row)
		}
		_ = end(false)
	}

	// Write: Bob's entries land in Alice's logs, marked as his.
	grant(sharing.Write)
	api.DoFor(B, A, http.MethodPost, "/weight", w).Status(t, http.StatusOK)
	api.DoFor(B, A, http.MethodPost, "/steps", s).Status(t, http.StatusOK)
	api.DoFor(B, A, http.MethodPost, "/weight/import", imp).Status(t, http.StatusOK)
	ws, ss := logs(api.Do(A, http.MethodGet, "/weight", nil)), logs(api.Do(A, http.MethodGet, "/steps", nil))
	if len(ws) != 3 || len(ss) != 2 {
		t.Fatalf("alice has %d weights and %d step logs, want 3 and 2", len(ws), len(ss))
	}
	for _, l := range append(ws, ss...) {
		hers := l.Date[:10] == "2026-11-17"
		if hers && l.LoggedBy != nil || !hers && (l.LoggedBy == nil || *l.LoggedBy != B.ID) {
			t.Fatalf("alice's log %+v: want logged_by bob on every day but her own", l)
		}
	}
	if ws[0].BMI == nil || *ws[0].BMI != 23.1 {
		t.Fatalf("bob's import into alice's weights: %+v", ws[0])
	}
	if got := logs(api.Do(B, http.MethodGet, "/weight", nil)); len(got) != 0 {
		t.Fatalf("bob's writes for alice landed in his own weights: %+v", got)
	}
	refused(api.DoFor(carol, A, http.MethodPost, "/weight", w), "tracking:write")
	api.DoFor(B, A, http.MethodDelete, "/weight/2026-11-18", nil).Status(t, http.StatusOK)
	if got := logs(api.Do(A, http.MethodGet, "/weight", nil)); len(got) != 2 {
		t.Fatalf("alice's weights after bob's delete: %+v, want 2", got)
	}

	// Revoked: refused, and row-level security shows Bob nothing of Alice's. (Tracking is core, so
	// there's no feature to turn off.)
	h.Share(A, B, sharing.Tracking, nil)
	refused(api.DoFor(B, A, http.MethodGet, "/weight", nil), "tracking:read")
	ctx, end := h.Ctx(B)
	defer func() { _ = end(false) }()
	if err := database.SetOwner(ctx, A.ID); err != nil {
		t.Fatal(err)
	}
	var visible int64
	database.From(ctx).Raw(`SELECT (SELECT count(*) FROM body_weight_logs WHERE user_id = @a) + (SELECT count(*) FROM step_logs WHERE user_id = @a)`,
		map[string]any{"a": A.ID}).Scan(&visible)
	if visible != 0 {
		t.Fatalf("bob still sees %d of alice's tracking rows after the revoke", visible)
	}
}
