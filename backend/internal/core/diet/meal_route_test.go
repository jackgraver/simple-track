package diet_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"be-simpletracker/internal/core/diet"
	"be-simpletracker/internal/core/diet/testutil"
	"be-simpletracker/internal/database"

	"github.com/gin-gonic/gin"
)

func dietRouter(t *testing.T) *gin.Engine {
	t.Helper()
	gin.SetMode(gin.TestMode)
	db := testutil.SetupTestDB(t)
	r := gin.New()
	r.Use(database.Middleware(db))
	r.Use(func(c *gin.Context) {
		c.Request = c.Request.WithContext(database.WithIdentity(c.Request.Context(), database.Identity{UserID: testutil.UserID}))
		c.Next()
	})
	diet.Register(r.Group(""))
	return r
}

func send(r *gin.Engine, method, path, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

// Review finding 4: a malformed client_id is a 400, not a uuid-cast 500 from Postgres.
func TestDietRoutes_rejectNonUUIDClientID(t *testing.T) {
	r := dietRouter(t)
	for _, tc := range []struct{ path, body string }{
		{"/meals/quick-log", `{"name": "Bar", "calories": 100, "client_id": "not-a-uuid"}`},
		{"/meals/planned/from-saved", `{"saved_meal_id": 1, "client_id": "not-a-uuid"}`},
	} {
		w := send(r, http.MethodPost, tc.path, tc.body)
		if w.Code != http.StatusBadRequest || !strings.Contains(w.Body.String(), "client_id") {
			t.Errorf("%s: want 400 about client_id, got %d %s", tc.path, w.Code, w.Body.String())
		}
	}
}

// Review finding 6: unlogging from a day that doesn't exist is a 404.
func TestDeleteLoggedMeal_unknownDayIs404(t *testing.T) {
	r := dietRouter(t)
	w := send(r, http.MethodDelete, "/meals/meal/logged", `{"day_id": 9999, "meal_id": 1}`)
	if w.Code != http.StatusNotFound {
		t.Fatalf("want 404, got %d %s", w.Code, w.Body.String())
	}
}

// e2e backlog: a duplicate food name is a 409 with a readable message, not a 500.
func TestPostFood_duplicateNameIs409(t *testing.T) {
	r := dietRouter(t)
	body := `{"name": "Oats", "serving_type": "g", "serving_amount": 40, "calories": 150}`
	if w := send(r, http.MethodPost, "/foods", body); w.Code != http.StatusCreated {
		t.Fatalf("first create: want 201, got %d %s", w.Code, w.Body.String())
	}
	w := send(r, http.MethodPost, "/foods", body)
	if w.Code != http.StatusConflict || !strings.Contains(w.Body.String(), "already exists") {
		t.Fatalf("duplicate: want 409, got %d %s", w.Code, w.Body.String())
	}
}

func TestFood_fatBreakdown(t *testing.T) {
	r := dietRouter(t)
	type body struct {
		Food struct {
			ID           uint     `json:"ID"`
			SaturatedFat *float32 `json:"saturated_fat"`
			TransFat     *float32 `json:"trans_fat"`
			MonoFat      *float32 `json:"mono_fat"`
		} `json:"food"`
	}
	decode := func(w *httptest.ResponseRecorder, want int) (b body) {
		t.Helper()
		if w.Code != want {
			t.Fatalf("want %d, got %d %s", want, w.Code, w.Body.String())
		}
		if err := json.Unmarshal(w.Body.Bytes(), &b); err != nil {
			t.Fatal(err)
		}
		return b
	}

	made := decode(send(r, http.MethodPost, "/foods",
		`{"name": "Butter", "fat": 11, "saturated_fat": 7, "trans_fat": 0}`), http.StatusCreated).Food
	if made.SaturatedFat == nil || *made.SaturatedFat != 7 || made.TransFat == nil || *made.TransFat != 0 || made.MonoFat != nil {
		t.Fatalf("created %+v: want saturated 7, trans 0, mono unknown", made)
	}

	path := fmt.Sprintf("/foods/%d", made.ID)
	edited := decode(send(r, http.MethodPut, path,
		`{"name": "Butter", "fat": 11, "saturated_fat": null, "trans_fat": 0, "mono_fat": 3}`), http.StatusOK).Food
	if edited.SaturatedFat != nil || edited.TransFat == nil || *edited.TransFat != 0 || edited.MonoFat == nil || *edited.MonoFat != 3 {
		t.Fatalf("edited %+v: want saturated unknown, trans 0, mono 3", edited)
	}

	for _, bad := range []string{
		`{"name": "Butter", "fat": 11, "saturated_fat": -1}`,
		`{"name": "Butter", "fat": 11, "saturated_fat": 8, "mono_fat": 6}`,
	} {
		if w := send(r, http.MethodPut, path, bad); w.Code != http.StatusBadRequest {
			t.Errorf("%s: want 400, got %d %s", bad, w.Code, w.Body.String())
		}
	}
	// Rounded labels can add up to a little more than the total.
	decode(send(r, http.MethodPut, path, `{"name": "Butter", "fat": 11, "saturated_fat": 7.5, "mono_fat": 4}`), http.StatusOK)
}
