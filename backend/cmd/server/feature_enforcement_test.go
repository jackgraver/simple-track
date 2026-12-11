package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"be-simpletracker/internal/core/auth"
	"be-simpletracker/internal/core/auth/features"
	"be-simpletracker/internal/core/auth/models"

	"github.com/gin-gonic/gin"
	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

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

// TestEveryRouteHasAFeature proves each route has a rule; this proves the rule is enforced: every
// route behind a feature answers 403 feature_disabled to a user who has it off, and not to one
// who has it on. A module that mounts routes without AuthMiddleware fails here.
func TestEveryGatedRouteEnforcesItsFeature(t *testing.T) {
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

	send := func(method, path, tok string) (int, string, string) {
		req := httptest.NewRequest(method, path, strings.NewReader("{}"))
		req.Header.Set("Content-Type", "application/json")
		req.AddCookie(&http.Cookie{Name: auth.AuthTokenCookieName, Value: tok})
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		var body struct{ Code, Feature string }
		_ = json.Unmarshal(rec.Body.Bytes(), &body)
		return rec.Code, body.Code, body.Feature
	}

	gated := 0
	for _, r := range router.Routes() {
		key, ok := features.ForRoute(r.Path)
		if !ok || key == features.Core {
			continue
		}
		gated++
		path := samplePath(r.Path)
		if status, code, feature := send(r.Method, path, offTok); status != http.StatusForbidden || code != auth.FeatureDisabledCode || feature != string(key) {
			t.Errorf("%s %s with %s off: status %d code %q feature %q, want 403 %s %s", r.Method, r.Path, key, status, code, feature, auth.FeatureDisabledCode, key)
		}
		if _, code, _ := send(r.Method, path, onTok); code == auth.FeatureDisabledCode {
			t.Errorf("%s %s with %s on: refused as feature_disabled", r.Method, r.Path, key)
		}
	}
	if gated == 0 {
		t.Fatal("no gated routes found")
	}
}
