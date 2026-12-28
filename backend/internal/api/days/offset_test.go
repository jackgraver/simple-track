package days_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"be-simpletracker/internal/api/days"
	"be-simpletracker/internal/core/workout/testutil"
	"be-simpletracker/internal/userday"

	"github.com/gin-gonic/gin"
)

func TestDayOffsetMiddleware_missingQueryDefaultsToZero(t *testing.T) {
	gin.SetMode(gin.TestMode)
	var got int
	r := gin.New()
	r.GET("/", days.OffsetMiddleware(), func(c *gin.Context) {
		got = days.Offset(c)
	})
	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/", nil))
	if w.Code != http.StatusOK {
		t.Fatalf("status %d", w.Code)
	}
	if got != 0 {
		t.Fatalf("Offset: got %d want 0", got)
	}
}

func TestDayOffsetMiddleware_validOffset(t *testing.T) {
	gin.SetMode(gin.TestMode)
	var got int
	r := gin.New()
	r.GET("/", days.OffsetMiddleware(), func(c *gin.Context) {
		got = days.Offset(c)
	})
	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/?offset=7", nil))
	if w.Code != http.StatusOK {
		t.Fatalf("status %d", w.Code)
	}
	if got != 7 {
		t.Fatalf("Offset: got %d want 7", got)
	}
}

func TestDayOffsetMiddleware_invalidOffsetReturns400AndSkipsHandler(t *testing.T) {
	gin.SetMode(gin.TestMode)
	handlerRan := false
	r := gin.New()
	r.GET("/", days.OffsetMiddleware(), func(c *gin.Context) {
		handlerRan = true
		_ = days.Offset(c)
	})
	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/?offset=xyz", nil))
	if w.Code != http.StatusBadRequest {
		t.Fatalf("status %d want %d", w.Code, http.StatusBadRequest)
	}
	if handlerRan {
		t.Fatal("handler ran after invalid offset")
	}
	var body struct {
		Error string `json:"error"`
	}
	if err := json.NewDecoder(w.Body).Decode(&body); err != nil {
		t.Fatalf("decode body: %v", err)
	}
	if body.Error != "offset must be an integer" {
		t.Fatalf("error message: got %q", body.Error)
	}
}

func TestDayOffsetMiddleware_dateTakesPrecedence(t *testing.T) {
	gin.SetMode(gin.TestMode)
	var got int
	r := gin.New()
	r.GET("/", days.OffsetMiddleware(), func(c *gin.Context) {
		got = days.Offset(c)
	})
	yesterday := userday.ServerMidnight(1).Format("2006-01-02")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/?offset=5&date="+yesterday, nil).WithContext(testutil.Ctx(testutil.SetupTestDB(t))))
	if w.Code != http.StatusOK {
		t.Fatalf("status %d", w.Code)
	}
	if got != 1 {
		t.Fatalf("Offset: got %d want 1", got)
	}
}

func TestDayOffsetMiddleware_invalidDateReturns400(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.GET("/", days.OffsetMiddleware(), func(c *gin.Context) {})
	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/?date=22-11-2026", nil))
	if w.Code != http.StatusBadRequest {
		t.Fatalf("status %d want %d", w.Code, http.StatusBadRequest)
	}
}
