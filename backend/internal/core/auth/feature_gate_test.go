package auth

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"be-simpletracker/internal/core/auth/features"
	"be-simpletracker/internal/core/auth/models"
	"be-simpletracker/internal/database"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type gateBody struct {
	Error   string `json:"error"`
	Code    string `json:"code"`
	Feature string `json:"feature"`
}

// serveRoute sends a GET for path (a route pattern with no params) through AuthMiddleware.
func serveRoute(t *testing.T, path, cookie string) (int, gateBody) {
	t.Helper()
	rec := serveRouteRec(t, path, cookie)
	var body gateBody
	_ = json.Unmarshal(rec.Body.Bytes(), &body)
	return rec.Code, body
}

func serveRouteRec(t *testing.T, path, cookie string) *httptest.ResponseRecorder {
	t.Helper()
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(database.Middleware(usersDB))
	r.GET(path, AuthMiddleware(usersDB), func(c *gin.Context) { c.JSON(http.StatusOK, gin.H{}) })
	req := httptest.NewRequest(http.MethodGet, path, nil)
	req.AddCookie(&http.Cookie{Name: AuthTokenCookieName, Value: cookie})
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	return rec
}

func setOverrides(t *testing.T, db *gorm.DB, user models.User, o features.Overrides) {
	t.Helper()
	if err := db.Model(&user).Update("feature_overrides", o).Error; err != nil {
		t.Fatal(err)
	}
}

func TestAuthMiddleware_featureOffRefusesItsRoutes(t *testing.T) {
	t.Setenv("APP_ENV", "prod")
	db := setupUsers(t)
	user := createUser(t, db, "first", false)
	tok := tokenFor(t, user)

	if code, _ := serveRoute(t, "/media/stats", tok); code != http.StatusOK {
		t.Fatalf("defaults: /media status %d, want 200", code)
	}

	// Takes effect on the next request: the row is read every time, the token is unchanged.
	setOverrides(t, db, user, features.Overrides{features.Media: false})
	code, body := serveRoute(t, "/media/stats", tok)
	if code != http.StatusForbidden || body.Code != FeatureDisabledCode || body.Feature != string(features.Media) {
		t.Fatalf("media off: status %d body %+v, want 403 %s media", code, body, FeatureDisabledCode)
	}
	if code, _ := serveRoute(t, "/diet/plans", tok); code != http.StatusOK {
		t.Fatalf("other features unaffected: /diet status %d, want 200", code)
	}
	if code, _ := serveRoute(t, "/workout/logs", tok); code != http.StatusOK {
		t.Fatalf("core is always on: /workout status %d, want 200", code)
	}
}

func TestAuthMiddleware_financesOffByDefault(t *testing.T) {
	t.Setenv("APP_ENV", "prod")
	db := setupUsers(t)
	user := createUser(t, db, "first", false)
	tok := tokenFor(t, user)
	if code, _ := serveRoute(t, "/money/accounts", tok); code != http.StatusForbidden {
		t.Fatalf("defaults: /money status %d, want 403", code)
	}
	setOverrides(t, db, user, features.Overrides{features.Finances: true})
	if code, _ := serveRoute(t, "/money/accounts", tok); code != http.StatusOK {
		t.Fatalf("finances switched on: /money status %d, want 200", code)
	}
}

func TestAuthMiddleware_featureGateAppliesToSubRoutes(t *testing.T) {
	t.Setenv("APP_ENV", "prod")
	db := setupUsers(t)
	user := createUser(t, db, "first", false)
	setOverrides(t, db, user, features.Overrides{features.Diet: false})
	tok := tokenFor(t, user)
	if code, _ := serveRoute(t, "/tracking/water", tok); code != http.StatusForbidden {
		t.Fatalf("water belongs to diet: status %d, want 403", code)
	}
	if code, _ := serveRoute(t, "/tracking/weight", tok); code != http.StatusOK {
		t.Fatalf("weight is core: status %d, want 200", code)
	}
}

func TestAuthMiddleware_adminHasEveryFeature(t *testing.T) {
	t.Setenv("APP_ENV", "prod")
	db := setupUsers(t)
	admin := createUser(t, db, "wanda", true)
	setOverrides(t, db, admin, features.Overrides{features.Media: false})
	if code, _ := serveRoute(t, "/media/stats", tokenFor(t, admin)); code != http.StatusOK {
		t.Fatalf("admin: status %d, want 200", code)
	}
}

func TestAuthMiddleware_unclassifiedRouteRefused(t *testing.T) {
	t.Setenv("APP_ENV", "prod")
	db := setupUsers(t)
	tok := tokenFor(t, createUser(t, db, "first", false))
	if code, _ := serveRoute(t, "/brand-new-module", tok); code != http.StatusInternalServerError {
		t.Fatalf("route with no feature rule: status %d, want 500 (fail closed)", code)
	}
}

func TestHasFeature(t *testing.T) {
	ctx := WithUser(t.Context(), User{ID: 1, Features: features.Set{features.Diet: true}})
	if !HasFeature(ctx, features.Diet) || HasFeature(ctx, features.Media) {
		t.Fatal("HasFeature should follow the context user's set")
	}
	if HasFeature(t.Context(), features.Diet) {
		t.Fatal("no user: no features")
	}
}

func TestAuthMiddleware_featuresHeaderFollowsOverrides(t *testing.T) {
	t.Setenv("APP_ENV", "prod")
	db := setupUsers(t)
	user := createUser(t, db, "first", false)
	tok := tokenFor(t, user)

	all := features.Resolve(false, nil).Fingerprint()
	if got := serveRouteRec(t, "/workout/logs", tok).Header().Get(FeaturesHeader); got != all {
		t.Fatalf("defaults: %s = %q, want %q", FeaturesHeader, got, all)
	}
	setOverrides(t, db, user, features.Overrides{features.Media: false})
	want := features.Resolve(false, features.Overrides{features.Media: false}).Fingerprint()
	if want == all {
		t.Fatal("fingerprint should change when a feature goes off")
	}
	if got := serveRouteRec(t, "/workout/logs", tok).Header().Get(FeaturesHeader); got != want {
		t.Fatalf("media off: %s = %q, want %q", FeaturesHeader, got, want)
	}
	if got := serveRouteRec(t, "/media/stats", tok).Header().Get(FeaturesHeader); got != want {
		t.Fatalf("the 403 carries it too: %s = %q, want %q", FeaturesHeader, got, want)
	}
}
