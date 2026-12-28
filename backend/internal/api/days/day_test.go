package days_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"be-simpletracker/internal/api/days"

	"github.com/gin-gonic/gin"
)

func TestFromQuery(t *testing.T) {
	gin.SetMode(gin.TestMode)
	for query, want := range map[string]string{
		"date=2026-03-08":           "2026-03-08",
		"offset=5&date=2026-03-08":  "2026-03-08",
		"":                          "date is required (YYYY-MM-DD)",
		"date=":                     "date is required (YYYY-MM-DD)",
		"offset=2":                  "date is required (YYYY-MM-DD)",
		"date=22-11-2026":           "date must be YYYY-MM-DD",
		"date=2026-02-30":           "date must be YYYY-MM-DD",
		"date=2026-03-08T07:00:00Z": "date must be YYYY-MM-DD",
	} {
		c, _ := gin.CreateTestContext(httptest.NewRecorder())
		c.Request = httptest.NewRequest(http.MethodGet, "/?"+query, nil)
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
