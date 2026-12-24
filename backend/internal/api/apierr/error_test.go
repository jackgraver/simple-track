package apierr

import (
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgconn"
	"gorm.io/gorm"
)

func TestRespond(t *testing.T) {
	gin.SetMode(gin.TestMode)
	errTaken := New(http.StatusConflict, "name taken")
	for name, tc := range map[string]struct {
		err      error
		status   int
		contains string
	}{
		"invalid":          {Invalid("amount must be positive"), http.StatusBadRequest, "amount must be positive"},
		"wrapped sentinel": {fmt.Errorf("saving: %w", errTaken), http.StatusConflict, `"name taken"`},
		"withf":            {Invalid("bad").(*Error).Withf("day %d", 9), http.StatusBadRequest, "bad: day 9"},
		"not found":        {fmt.Errorf("load: %w", gorm.ErrRecordNotFound), http.StatusNotFound, NotFoundMessage},
		"unique race":      {&pgconn.PgError{Code: "23505", Message: "dup key idx_secret"}, http.StatusConflict, "Already exists"},
		"5xx Error":        {New(http.StatusBadGateway, "upstream said x"), http.StatusInternalServerError, "Internal server error"},
		"anything else":    {errors.New("pq: relation foo"), http.StatusInternalServerError, "Internal server error"},
	} {
		r := gin.New()
		r.GET("/x", func(c *gin.Context) { Respond(c, tc.err) })
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/x", nil))
		if rec.Code != tc.status || !strings.Contains(rec.Body.String(), tc.contains) {
			t.Errorf("%s: got %d %s, want %d containing %q", name, rec.Code, rec.Body, tc.status, tc.contains)
		}
	}
}

func TestWithfMatchesItsSentinel(t *testing.T) {
	base, other := New(http.StatusBadRequest, "invalid"), New(http.StatusBadRequest, "invalid")
	err := fmt.Errorf("ctx: %w", base.Withf("x"))
	if !errors.Is(err, base) || errors.Is(err, other) {
		t.Fatal("Withf error should match its own sentinel and no other")
	}
}
