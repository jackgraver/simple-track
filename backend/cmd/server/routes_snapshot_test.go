package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"sort"
	"strings"
	"testing"

	"be-simpletracker/internal/core/auth"
	"be-simpletracker/internal/core/auth/models"
	"be-simpletracker/internal/features"

	"github.com/gin-gonic/gin"
	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

var updateRoutes = flag.Bool("update-routes", false, "rewrite testdata/routes.golden")

const routesGolden = "testdata/routes.golden"

// samplePath fills a route pattern's params so the request matches it.
func samplePath(pattern string) string {
	parts := strings.Split(pattern, "/")
	for i, p := range parts {
		if strings.HasPrefix(p, ":") || strings.HasPrefix(p, "*") {
			parts[i] = "1"
		}
	}
	return strings.Join(parts, "/")
}

// renderRoutes lists every route of the real router with who may call it, found by sending
// requests rather than by reading the gating code, so it holds whatever the wiring looks like:
//
//	public      answers without a session
//	admin       signed in, admins only
//	core        any signed-in user
//	<feature>   signed-in users with that feature on
func renderRoutes(t *testing.T) string {
	t.Helper()
	t.Setenv("JWT_SECRET", "test-jwt-secret-32-characters!!")
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(&models.User{}); err != nil {
		t.Fatal(err)
	}
	allOff, allOn := features.Overrides{}, features.Overrides{}
	for _, f := range features.All {
		allOff[f.Key], allOn[f.Key] = false, true
	}
	token := func(name string, o features.Overrides) string {
		u := models.User{Username: name, Password: "hash", Email: name + "@example.com", TokenVersion: models.InitialTokenVersion, FeatureOverrides: o}
		if err := db.Create(&u).Error; err != nil {
			t.Fatal(err)
		}
		tok, err := auth.GenerateToken(u)
		if err != nil {
			t.Fatal(err)
		}
		return tok
	}
	offTok, onTok := token("off", allOff), token("on", allOn)

	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.Use(gin.CustomRecovery(func(c *gin.Context, _ any) { c.AbortWithStatus(http.StatusInternalServerError) }))
	CreateFeatures(db, router)

	type answer struct {
		status        int
		code, feature string
		errMsg        string
	}
	send := func(method, path, tok string) answer {
		req := httptest.NewRequest(method, path, strings.NewReader("{}"))
		req.Header.Set("Content-Type", "application/json")
		if tok != "" {
			req.AddCookie(&http.Cookie{Name: auth.AuthTokenCookieName, Value: tok})
		}
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		var body struct{ Code, Feature, Error string }
		_ = json.Unmarshal(rec.Body.Bytes(), &body)
		return answer{rec.Code, body.Code, body.Feature, body.Error}
	}

	lines := make([]string, 0, len(router.Routes()))
	for _, r := range router.Routes() {
		path := samplePath(r.Path)
		access := "core"
		off := send(r.Method, path, offTok)
		switch {
		case send(r.Method, path, "").status != http.StatusUnauthorized:
			access = "public"
		case off.status == http.StatusForbidden && off.code == auth.FeatureDisabledCode:
			access = off.feature
			if on := send(r.Method, path, onTok); on.code == auth.FeatureDisabledCode {
				t.Errorf("%s %s refused with every feature on", r.Method, r.Path)
			}
		case off.status == http.StatusForbidden && off.errMsg == "Admin only":
			access = "admin"
		}
		lines = append(lines, fmt.Sprintf("%-7s %-60s %s", r.Method, r.Path, access))
	}
	sort.Strings(lines)
	return strings.Join(lines, "\n") + "\n"
}

// The API surface (every method + path and who may call it) must not change by accident: refactors keep it byte-identical. An intended change reruns with -update-routes and
// the diff of testdata/routes.golden shows up in review.
func TestRoutesSnapshot(t *testing.T) {
	got := renderRoutes(t)
	if *updateRoutes {
		if err := os.MkdirAll("testdata", 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(routesGolden, []byte(got), 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	want, err := os.ReadFile(routesGolden)
	if err != nil {
		t.Fatalf("%v (run go test ./cmd/server -run TestRoutesSnapshot -update-routes)", err)
	}
	if got != string(want) {
		t.Fatalf("routes differ from %s; if intended, rerun with -update-routes and review the diff.\n%s", routesGolden, lineDiff(string(want), got))
	}
}

func lineDiff(want, got string) string {
	in := func(s string) map[string]bool {
		m := map[string]bool{}
		for _, l := range strings.Split(s, "\n") {
			m[l] = true
		}
		return m
	}
	w, g := in(want), in(got)
	var b strings.Builder
	for _, l := range strings.Split(want, "\n") {
		if !g[l] {
			b.WriteString("- " + l + "\n")
		}
	}
	for _, l := range strings.Split(got, "\n") {
		if !w[l] {
			b.WriteString("+ " + l + "\n")
		}
	}
	return b.String()
}
