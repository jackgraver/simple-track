package restaurants

import (
	"fmt"
	"net/http"
	"testing"

	"be-simpletracker/internal/api/apierr"
	"be-simpletracker/internal/core/diet/restaurants/site"
	"be-simpletracker/internal/database/twousers"

	"github.com/gin-gonic/gin"
)

type coverJSON struct {
	Restaurant struct {
		ID      uint       `json:"ID"`
		Website string     `json:"website"`
		Cover   *CoverInfo `json:"cover"`
	} `json:"restaurant"`
}

// coverAPI adds a route that stores a cover without the fetch (covered in the site tests).
func coverAPI(t *testing.T) (*twousers.Harness, *twousers.API) {
	h := twousers.New(t)
	return h, h.RouterAt("/diet", func(g *gin.RouterGroup) {
		r := g.Group("/restaurants")
		Register(r)
		r.POST("/:id/test-cover/:bytes", func(c *gin.Context) {
			var id uint
			_, _ = fmt.Sscan(c.Param("id"), &id)
			img := &site.Image{Data: []byte(c.Param("bytes")), ContentType: "image/png", Fit: site.FitContain, Background: "#fbe9c6"}
			d, err := SetCover(c.Request.Context(), id, img, "https://a.com/logo.png")
			if err != nil {
				apierr.Respond(c, err)
				return
			}
			c.JSON(http.StatusOK, gin.H{"restaurant": d})
		})
	})
}

func TestCovers_storedPerRestaurantAndPrivate(t *testing.T) {
	h, api := coverAPI(t)
	r := addRestaurant(t, api, h.Alice, map[string]any{"name": "Pizzaface", "website": "therealpizzaface.com"})
	base := fmt.Sprintf("/restaurants/%d", r.ID)

	var first, second coverJSON
	api.Do(h.Alice, http.MethodGet, base+"/cover", nil).NotFound(t)
	api.Do(h.Alice, http.MethodPost, base+"/test-cover/one", nil).Status(t, http.StatusOK).JSON(t, &first)
	api.Do(h.Alice, http.MethodPost, base+"/test-cover/two", nil).Status(t, http.StatusOK).JSON(t, &second)
	if first.Restaurant.Website != "https://therealpizzaface.com" {
		t.Errorf("website = %q", first.Restaurant.Website)
	}
	if first.Restaurant.Cover == nil || second.Restaurant.Cover == nil || first.Restaurant.Cover.Version == second.Restaurant.Cover.Version {
		t.Fatalf("covers %+v then %+v, want two versions", first.Restaurant.Cover, second.Restaurant.Cover)
	}

	var list struct {
		Restaurants []struct{ Cover *CoverInfo }
	}
	api.Do(h.Alice, http.MethodGet, "/restaurants", nil).Status(t, http.StatusOK).JSON(t, &list)
	if len(list.Restaurants) != 1 || list.Restaurants[0].Cover == nil || *list.Restaurants[0].Cover != *second.Restaurant.Cover {
		t.Fatalf("list = %+v, want the second cover", list.Restaurants)
	}

	api.Do(h.Alice, http.MethodGet, base+"/cover?v="+second.Restaurant.Cover.Version, nil).Status(t, http.StatusOK)
	api.Do(h.Bob, http.MethodGet, base+"/cover", nil).NotFound(t)
	api.Do(h.Bob, http.MethodDelete, base+"/cover", nil).NotFound(t)
	api.Do(h.Bob, http.MethodPost, base+"/test-cover/bob", nil).NotFound(t)

	var after coverJSON
	api.Do(h.Alice, http.MethodDelete, base+"/cover", nil).Status(t, http.StatusOK).JSON(t, &after)
	if after.Restaurant.Cover != nil {
		t.Errorf("cover after delete = %+v", after.Restaurant.Cover)
	}
	api.Do(h.Alice, http.MethodGet, base+"/cover", nil).NotFound(t)
}

func TestCovers_deletedWithTheRestaurant(t *testing.T) {
	h, api := coverAPI(t)
	r := addRestaurant(t, api, h.Alice, map[string]any{"name": "Gone"})
	base := fmt.Sprintf("/restaurants/%d", r.ID)
	api.Do(h.Alice, http.MethodPost, base+"/test-cover/one", nil).Status(t, http.StatusOK)
	api.Do(h.Alice, http.MethodDelete, base, nil).Status(t, http.StatusNoContent)
	api.Do(h.Alice, http.MethodGet, base+"/cover", nil).NotFound(t)
}

func TestCovers_refusesPrivateAndBadURLs(t *testing.T) {
	h, api := coverAPI(t)
	r := addRestaurant(t, api, h.Alice, map[string]any{"name": "Pizzaface"})
	base := fmt.Sprintf("/restaurants/%d", r.ID)
	for _, u := range []string{"http://127.0.0.1/a.png", "http://169.254.169.254/latest", "file:///etc/passwd"} {
		api.Do(h.Alice, http.MethodPut, base+"/cover", map[string]any{"url": u}).Status(t, http.StatusBadRequest)
		api.Do(h.Alice, http.MethodGet, "/restaurants/site?url="+u, nil).Status(t, http.StatusBadRequest)
	}
	api.Do(h.Alice, http.MethodPatch, base, map[string]any{"website": "javascript://a.com/%0aalert(1)"}).Status(t, http.StatusBadRequest)
}

func TestSiteLookup_limitedPerUser(t *testing.T) {
	h, api := coverAPI(t)
	// No url fails before any request goes out, but still counts.
	for range 15 {
		api.Do(h.Alice, http.MethodGet, "/restaurants/site", nil).Status(t, http.StatusBadRequest)
	}
	api.Do(h.Alice, http.MethodGet, "/restaurants/site", nil).Status(t, http.StatusTooManyRequests)
	api.Do(h.Bob, http.MethodGet, "/restaurants/site", nil).Status(t, http.StatusBadRequest)
}
