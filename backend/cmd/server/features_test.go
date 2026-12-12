package main

import (
	"testing"

	"be-simpletracker/internal/core/auth/features"

	"github.com/gin-gonic/gin"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// Every API route must say which feature it belongs to (or that it is core), in
// features.routeRules. AuthMiddleware refuses a route with no rule, so a new module or
// sub-route can't ship ungated: add its prefix there.
func TestEveryRouteHasAFeature(t *testing.T) {
	db, err := gorm.Open(postgres.Open("host=127.0.0.1 port=1 user=x dbname=x sslmode=disable connect_timeout=1"),
		&gorm.Config{DisableAutomaticPing: true})
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	gin.SetMode(gin.TestMode)
	router := gin.New()
	CreateFeatures(db, router)
	for _, r := range router.Routes() {
		if _, ok := features.ForRoute(r.Path); !ok {
			t.Errorf("%s %s: no rule in features.routeRules (internal/core/auth/features)", r.Method, r.Path)
		}
	}
}
