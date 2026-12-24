package bind

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func serve(t *testing.T, path, body string, h gin.HandlerFunc) *httptest.ResponseRecorder {
	t.Helper()
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.POST("/items/:id", h)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, path, strings.NewReader(body)))
	return rec
}

func TestJSON(t *testing.T) {
	type req struct {
		Name string `json:"name" binding:"required"`
	}
	for _, tc := range []struct {
		body string
		want int
	}{
		{`{"name":"a"}`, http.StatusOK},
		{`{"name":`, http.StatusBadRequest},
		{`{}`, http.StatusBadRequest},
	} {
		rec := serve(t, "/items/1", tc.body, func(c *gin.Context) {
			var r req
			if !JSON(c, &r) {
				return
			}
			c.Status(http.StatusOK)
		})
		if rec.Code != tc.want {
			t.Errorf("%s: status %d, want %d", tc.body, rec.Code, tc.want)
		}
		if tc.want == http.StatusBadRequest && !strings.Contains(rec.Body.String(), `"Invalid request body"`) {
			t.Errorf("%s: body %s leaks the bind error", tc.body, rec.Body)
		}
	}
}

func TestID(t *testing.T) {
	for path, want := range map[string]int{
		"/items/7":    http.StatusOK,
		"/items/0":    http.StatusBadRequest,
		"/items/-1":   http.StatusBadRequest,
		"/items/abc":  http.StatusBadRequest,
		"/items/9e99": http.StatusBadRequest,
	} {
		rec := serve(t, path, "", func(c *gin.Context) {
			if _, ok := ID(c, "id"); !ok {
				return
			}
			c.Status(http.StatusOK)
		})
		if rec.Code != want {
			t.Errorf("%s: status %d, want %d", path, rec.Code, want)
		}
	}
}
