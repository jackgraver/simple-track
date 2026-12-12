package module

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"be-simpletracker/internal/features"

	"github.com/gin-gonic/gin"
)

func TestMountGatesEveryRoute(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	gate := func(key features.Key) gin.HandlerFunc {
		return func(c *gin.Context) {
			c.Header("X-Gate", string(key))
		}
	}
	ok := func(c *gin.Context) { c.Status(http.StatusOK) }
	Mount(r, gate,
		Module{Prefix: "/tracking", Feature: features.Core, Register: func(g *gin.RouterGroup) { g.GET("/weight", ok) }},
		Module{Prefix: "/tracking/water", Feature: features.Diet, Register: func(g *gin.RouterGroup) { g.GET("", ok) }},
	)
	for path, want := range map[string]string{"/tracking/weight": "", "/tracking/water": "diet"} {
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
		if rec.Code != http.StatusOK || rec.Header().Get("X-Gate") != want {
			t.Errorf("%s: status %d gate %q, want 200 gate %q", path, rec.Code, rec.Header().Get("X-Gate"), want)
		}
	}
}

func TestMountRefusesDuplicatePrefix(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("want a panic for two modules at one prefix")
		}
	}()
	noop := func(*gin.RouterGroup) {}
	Mount(gin.New(), func(features.Key) gin.HandlerFunc { return func(*gin.Context) {} },
		Module{Prefix: "/a", Register: noop}, Module{Prefix: "/a", Register: noop})
}
