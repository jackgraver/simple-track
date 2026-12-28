package restaurants

import (
	"errors"
	"net/http"

	"be-simpletracker/internal/api/apierr"
	"be-simpletracker/internal/api/bind"
	"be-simpletracker/internal/api/ratelimit"
	"be-simpletracker/internal/core/diet/restaurants/site"
	"be-simpletracker/internal/logx"
	"be-simpletracker/internal/upstream"

	"github.com/gin-gonic/gin"
)

type handlers struct {
	site *site.Client
}

func Register(group *gin.RouterGroup) { register(group, site.New()) }

func register(group *gin.RouterGroup, client *site.Client) {
	h := handlers{site: client}
	// Each call has the server fetch from other sites, up to 20 requests for a lookup.
	siteLimit := ratelimit.PerUser(0.5, 15)
	group.GET("/site", siteLimit, h.lookupSite)
	group.GET("/:id/cover", getCover)
	group.PUT("/:id/cover", siteLimit, h.setCover)
	group.DELETE("/:id/cover", removeCover)
	group.GET("", list)
	group.POST("", create)
	group.PUT("/want-to-try/order", reorder)
	group.GET("/:id", get)
	group.PATCH("/:id", update)
	group.DELETE("/:id", remove)
	group.POST("/:id/dishes", addDish)
	group.PATCH("/:id/dishes/:dishId", updateDish)
	group.DELETE("/:id/dishes/:dishId", removeDish)
}

func list(c *gin.Context) {
	rows, err := List(c.Request.Context())
	if err != nil {
		apierr.Respond(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"restaurants": rows})
}

func create(c *gin.Context) {
	var in RestaurantInput
	if !bind.JSON(c, &in) {
		return
	}
	r, err := Create(c.Request.Context(), in)
	if err != nil {
		apierr.Respond(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"restaurant": r})
}

func get(c *gin.Context) {
	id, ok := bind.ID(c, "id")
	if !ok {
		return
	}
	r, err := Get(c.Request.Context(), id)
	if err != nil {
		apierr.Respond(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"restaurant": r})
}

func update(c *gin.Context) {
	id, ok := bind.ID(c, "id")
	if !ok {
		return
	}
	var in RestaurantInput
	if !bind.JSON(c, &in) {
		return
	}
	r, err := Update(c.Request.Context(), id, in)
	if err != nil {
		apierr.Respond(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"restaurant": r})
}

func remove(c *gin.Context) {
	id, ok := bind.ID(c, "id")
	if !ok {
		return
	}
	if err := Delete(c.Request.Context(), id); err != nil {
		apierr.Respond(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

type reorderBody struct {
	IDs []uint `json:"ids" binding:"required"`
}

func reorder(c *gin.Context) {
	var body reorderBody
	if !bind.JSON(c, &body) {
		return
	}
	if err := ReorderWantToTry(c.Request.Context(), body.IDs); err != nil {
		apierr.Respond(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func addDish(c *gin.Context) {
	id, ok := bind.ID(c, "id")
	if !ok {
		return
	}
	var in DishInput
	if !bind.JSON(c, &in) {
		return
	}
	d, r, err := AddDish(c.Request.Context(), id, in)
	if err != nil {
		apierr.Respond(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"dish": d, "restaurant": r})
}

func updateDish(c *gin.Context) {
	id, ok := bind.ID(c, "id")
	if !ok {
		return
	}
	dishID, ok := bind.ID(c, "dishId")
	if !ok {
		return
	}
	var in DishInput
	if !bind.JSON(c, &in) {
		return
	}
	d, r, err := UpdateDish(c.Request.Context(), id, dishID, in)
	if err != nil {
		apierr.Respond(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"dish": d, "restaurant": r})
}

func removeDish(c *gin.Context) {
	id, ok := bind.ID(c, "id")
	if !ok {
		return
	}
	dishID, ok := bind.ID(c, "dishId")
	if !ok {
		return
	}
	r, err := DeleteDish(c.Request.Context(), id, dishID)
	if err != nil {
		apierr.Respond(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"restaurant": r})
}

// lookupSite offers a name and covers from a website: ?url=classclown.ca. It never touches the
// database, so no transaction is open while it waits on the site.
func (h *handlers) lookupSite(c *gin.Context) {
	result, err := h.site.Lookup(c.Request.Context(), c.Query("url"))
	if err != nil {
		respondSiteError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"site": result})
}

type coverBody struct {
	URL string `json:"url" binding:"required"`
}

// setCover fetches before its first query, for the same reason.
func (h *handlers) setCover(c *gin.Context) {
	id, ok := bind.ID(c, "id")
	if !ok {
		return
	}
	var body coverBody
	if !bind.JSON(c, &body) {
		return
	}
	img, err := h.site.Image(c.Request.Context(), body.URL)
	if err != nil {
		respondSiteError(c, err)
		return
	}
	r, err := SetCover(c.Request.Context(), id, img, body.URL)
	if err != nil {
		apierr.Respond(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"restaurant": r})
}

func removeCover(c *gin.Context) {
	id, ok := bind.ID(c, "id")
	if !ok {
		return
	}
	r, err := RemoveCover(c.Request.Context(), id)
	if err != nil {
		apierr.Respond(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"restaurant": r})
}

func getCover(c *gin.Context) {
	id, ok := bind.ID(c, "id")
	if !ok {
		return
	}
	cover, err := GetCover(c.Request.Context(), id)
	if err != nil {
		apierr.Respond(c, err)
		return
	}
	// The URL carries the version, so a changed cover is a new URL. Vary: another account on the
	// same browser must ask again.
	if c.Query("v") == cover.Version {
		c.Header("Cache-Control", "private, max-age=31536000, immutable")
		c.Header("Vary", "Cookie")
	}
	c.Data(http.StatusOK, cover.ContentType, cover.Image)
}

// respondSiteError never repeats the fetch error to the client: it would tell a prober what the
// server can reach.
func respondSiteError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, upstream.ErrBadURL):
		apierr.BadRequest(c, "that isn't a public web address")
	case errors.Is(err, site.ErrNotImage):
		apierr.BadRequest(c, "that isn't an image we can use")
	case errors.Is(err, upstream.ErrFailed):
		if c.Request.Context().Err() == nil { // else they typed on, which cancels the lookup
			logx.From(c).Warn("restaurant site fetch failed", "event", "restaurants.site_failed", "detail", upstream.Detail(err))
		}
		apierr.Respond(c, apierr.New(http.StatusUnprocessableEntity, "couldn't read that website"))
	default:
		apierr.Internal(c, err)
	}
}
