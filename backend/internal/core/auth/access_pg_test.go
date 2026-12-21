package auth_test

import (
	"net/http"
	"strconv"
	"testing"

	"be-simpletracker/internal/api/apierr"
	"be-simpletracker/internal/core/auth"
	"be-simpletracker/internal/core/diet/water"
	"be-simpletracker/internal/database"
	"be-simpletracker/internal/database/twousers"
	"be-simpletracker/internal/sharing"

	"github.com/gin-gonic/gin"
)

type whoResponse struct {
	Owner  uint `json:"owner"`
	Actor  uint `json:"actor"`
	Shared uint `json:"shared"`
	Level  int  `json:"level"`
}

func who(c *gin.Context) {
	id, _ := database.CurrentIdentity(c)
	s, _ := auth.CurrentOwner(c)
	c.JSON(http.StatusOK, whoResponse{Owner: id.Owner(), Actor: id.UserID, Shared: s.ID, Level: int(s.Level)})
}

func accessRoutes(g *gin.RouterGroup) {
	g.GET("/own", who)
	g.GET("/diet", auth.Need(sharing.Diet, "view"), who)
	g.POST("/diet", auth.Need(sharing.Diet, "log"), who)
	g.GET("/gym", auth.Need(sharing.Gym, "view"), who)
	g.GET("/presets", auth.Need(sharing.Diet, "view"), func(c *gin.Context) {
		var rows []water.DrinkSizePreset
		if err := database.From(c).Scopes(database.Owned(c)).Find(&rows).Error; err != nil {
			apierr.Internal(c, err)
			return
		}
		c.JSON(http.StatusOK, rows)
	})
	g.POST("/presets", auth.Need(sharing.Diet, "log"), func(c *gin.Context) {
		row := water.DrinkSizePreset{Name: "Cup", AmountOz: 8}
		if err := database.From(c).Create(&row).Error; err != nil {
			apierr.Internal(c, err)
			return
		}
		c.JSON(http.StatusOK, row)
	})
}

func TestSharedAccess(t *testing.T) {
	h := twousers.New(t)
	A, B := h.Alice, h.Bob
	api := h.Router(accessRoutes)
	send := func(u twousers.User, method, path, forUser string) *twousers.Response {
		t.Helper()
		var header http.Header
		if forUser != "" {
			header = http.Header{auth.OwnerHeader: {forUser}}
		}
		return api.DoHeader(u, method, path, nil, header)
	}
	alice := strconv.Itoa(int(A.ID))

	ok := func(u twousers.User, method, path, forUser string, wantOwner twousers.User) whoResponse {
		t.Helper()
		var got whoResponse
		send(u, method, path, forUser).Status(t, http.StatusOK).JSON(t, &got)
		if got.Owner != wantOwner.ID || got.Actor != u.ID {
			t.Fatalf("%s %s as %s for %q: owner %d actor %d, want owner %d actor %d", method, path, u.Username, forUser, got.Owner, got.Actor, wantOwner.ID, u.ID)
		}
		return got
	}
	refused := func(u twousers.User, method, path, forUser, wantModule, wantLevel string) {
		t.Helper()
		rec := send(u, method, path, forUser)
		var body struct{ Code, Module, Level string }
		rec.JSON(t, &body)
		if rec.Code != http.StatusForbidden || body.Code != auth.NotSharedCode || body.Module != wantModule || body.Level != wantLevel {
			t.Fatalf("%s %s as %s for %q: %d %s, want 403 not_shared module %q level %q", method, path, u.Username, forUser, rec.Code, rec.Body, wantModule, wantLevel)
		}
	}
	grant := func(module string, level int) {
		t.Helper()
		if err := h.Owner.Exec(`INSERT INTO access_grants (owner_id, grantee_id, module, level) VALUES (?, ?, ?, ?)
			ON CONFLICT (owner_id, grantee_id, module) DO UPDATE SET level = EXCLUDED.level`, A.ID, B.ID, module, level).Error; err != nil {
			t.Fatal(err)
		}
	}
	setUser := func(sql string, id uint) {
		t.Helper()
		if err := h.Owner.Exec(sql, id).Error; err != nil {
			t.Fatal(err)
		}
	}

	ok(B, "GET", "/diet", "", B)
	ok(B, "GET", "/diet", strconv.Itoa(int(B.ID)), B)
	ok(B, "GET", "/own", "", B)

	refused(B, "GET", "/diet", alice, "diet", "view")
	refused(B, "GET", "/diet", "nope", "", "")
	refused(B, "GET", "/diet", "999999", "", "")

	grant("diet", 1)
	got := ok(B, "GET", "/diet", alice, A)
	if got.Shared != A.ID || got.Level != 1 {
		t.Fatalf("shared owner %d level %d, want alice at 1", got.Shared, got.Level)
	}
	refused(B, "POST", "/diet", alice, "diet", "log")
	refused(B, "GET", "/gym", alice, "gym", "view")
	refused(B, "GET", "/own", alice, "", "") // no Need: owner-only, whatever the grants

	grant("diet", 2)
	ok(B, "POST", "/diet", alice, A)

	setUser(`UPDATE users SET feature_overrides = '{"diet": false}' WHERE id = ?`, A.ID)
	refused(B, "GET", "/diet", alice, "diet", "view") // owner's feature off: the grant is dormant
	setUser(`UPDATE users SET feature_overrides = '{"diet": true}' WHERE id = ?`, A.ID)
	setUser(`UPDATE users SET feature_overrides = '{"diet": false}' WHERE id = ?`, B.ID)
	refused(B, "GET", "/diet", alice, "diet", "view")
	setUser(`UPDATE users SET feature_overrides = '{"diet": true}' WHERE id = ?`, B.ID)
	ok(B, "GET", "/diet", alice, A)

	setUser(`UPDATE users SET disabled_at = now() WHERE id = ?`, A.ID)
	refused(B, "GET", "/diet", alice, "", "")
	setUser(`UPDATE users SET disabled_at = NULL WHERE id = ?`, A.ID)

	// Row-level security still checks the level itself: the route lets a log grant through,
	// but drink presets need manage, so Bob sees Alice's presets and can't add to them.
	if err := h.Owner.Exec(`INSERT INTO drink_size_presets (user_id, name, amount_oz, created_at, updated_at) VALUES (?, 'Mug', 12, now(), now())`, A.ID).Error; err != nil {
		t.Fatal(err)
	}
	var seen []water.DrinkSizePreset
	api.DoFor(B, A, "GET", "/presets", nil).Status(t, http.StatusOK).JSON(t, &seen)
	if len(seen) != 1 || seen[0].Name != "Mug" {
		t.Fatalf("GET /presets for alice as bob: %+v, want her mug", seen)
	}
	if rec := api.DoFor(B, A, "POST", "/presets", nil); rec.Code != http.StatusInternalServerError {
		t.Fatalf("POST /presets for alice as bob: %d %s, want 500 (refused by RLS)", rec.Code, rec.Body)
	}
	var presets int64
	h.Owner.Raw(`SELECT count(*) FROM drink_size_presets`).Scan(&presets)
	if presets != 1 {
		t.Fatalf("%d presets, want only alice's own", presets)
	}
	if rec := api.Do(A, "GET", "/presets", nil); rec.Code != http.StatusOK || string(rec.Body) == "[]" {
		t.Fatalf("GET /presets as alice: %d %s, want her preset", rec.Code, rec.Body)
	}
}
