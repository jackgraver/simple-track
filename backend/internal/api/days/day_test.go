package days_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"be-simpletracker/internal/api/days"
	"be-simpletracker/internal/core/workout/testutil"

	"github.com/gin-gonic/gin"
)

func TestFromQuery(t *testing.T) {
	gin.SetMode(gin.TestMode)
	ctx := testutil.Ctx(testutil.SetupTestDB(t))
	for query, want := range map[string]string{
		"":                         testutil.Day(0).String(),
		"offset=2":                 testutil.Day(2).String(),
		"offset=-1":                testutil.Day(-1).String(),
		"date=2026-03-08":          "2026-03-08",
		"offset=5&date=2026-03-08": "2026-03-08",
		"offset=x&date=2026-03-08": "2026-03-08",
		"offset=x":                 "offset must be an integer",
		"date=22-11-2026":          "date must be YYYY-MM-DD",
		"offset=1&date=2026-02-30": "date must be YYYY-MM-DD",
	} {
		c, _ := gin.CreateTestContext(httptest.NewRecorder())
		c.Request = httptest.NewRequest(http.MethodGet, "/?"+query, nil).WithContext(ctx)
		day, err := days.FromQuery(c)
		got := day.String()
		if err != nil {
			got = err.Error()
		}
		if got != want {
			t.Errorf("%q = %s, want %s", query, got, want)
		}
	}
}
