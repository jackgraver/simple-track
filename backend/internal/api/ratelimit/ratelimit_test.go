package ratelimit

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"be-simpletracker/internal/database"

	"github.com/gin-gonic/gin"
)

func TestPerUser(t *testing.T) {
	gin.SetMode(gin.TestMode)
	var user uint
	r := gin.New()
	r.Use(func(c *gin.Context) {
		c.Request = c.Request.WithContext(database.WithIdentity(c.Request.Context(), database.Identity{UserID: user}))
	})
	limit := PerUser(0.01, 2)
	ok := func(c *gin.Context) { c.Status(http.StatusOK) }
	r.GET("/a", limit, ok)
	r.GET("/b", limit, ok)

	for _, step := range []struct {
		user uint
		path string
		want int
	}{
		{1, "/a", 200}, {1, "/b", 200}, {1, "/a", 429}, {1, "/b", 429}, {2, "/a", 200},
	} {
		user = step.user
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, step.path, nil))
		if rec.Code != step.want {
			t.Fatalf("user %d %s: %d, want %d", step.user, step.path, rec.Code, step.want)
		}
		if step.want == 429 && rec.Header().Get("Retry-After") == "" {
			t.Error("429 without Retry-After")
		}
	}
}
