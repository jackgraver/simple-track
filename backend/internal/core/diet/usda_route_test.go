package diet

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"be-simpletracker/internal/core/diet/usda"

	"github.com/gin-gonic/gin"
)

func TestSearchUSDAFoodsErrors(t *testing.T) {
	down := httptest.NewServer(nil)
	down.Close()
	for _, tc := range []struct {
		key  string
		want int
	}{{"", http.StatusServiceUnavailable}, {"secretkey123", http.StatusBadGateway}} {
		rec := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(rec)
		c.Request = httptest.NewRequest(http.MethodGet, "/?q=chicken", nil)
		searchUSDAFoods(usda.NewService(down.URL, tc.key))(c)
		if rec.Code != tc.want || strings.Contains(rec.Body.String(), "secretkey123") || strings.Contains(rec.Body.String(), down.URL) {
			t.Errorf("key %q: %d %s, want %d with a fixed message", tc.key, rec.Code, rec.Body, tc.want)
		}
	}
}
