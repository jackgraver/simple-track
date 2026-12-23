package media

import (
	"errors"
	"io"
	"math/rand/v2"
	"net/http"
	"strconv"
	"strings"

	"be-simpletracker/internal/api/apierr"
	"be-simpletracker/internal/api/bind"
	"be-simpletracker/internal/api/ratelimit"
	"be-simpletracker/internal/clock"
	"be-simpletracker/internal/core/auth"
	"be-simpletracker/internal/core/media/lookup"
	"be-simpletracker/internal/core/media/mediatype"
	"be-simpletracker/internal/logx"
	"be-simpletracker/internal/search"
	"be-simpletracker/internal/sharing"
	"be-simpletracker/internal/upstream"

	"github.com/gin-gonic/gin"
)

var (
	needsRead  = auth.Need(sharing.Media, sharing.Read)
	needsWrite = auth.Need(sharing.Media, sharing.Write)
)

type handlers struct {
	lookup *lookup.Service
}

// registerRoutes adds the media routes; lookupService is the one dependency they share. The
// lookup routes never call database.From, so they run without a database transaction while they
// wait on the external sources. They and the catalog edits stay owner-only: neither touches the
// owner's library.
func registerRoutes(group *gin.RouterGroup, lookupService *lookup.Service) {
	h := handlers{lookup: lookupService}
	group.GET("", needsRead, h.list)
	group.POST("", needsWrite, h.create)
	group.GET("/meta", needsRead, h.meta)
	group.GET("/stats", needsRead, h.stats)
	// The sources' rate limits are shared by everyone, so nobody gets to use them up alone.
	lookupLimit := ratelimit.PerUser(1, 10)
	group.GET("/lookup", lookupLimit, h.lookupSearch)
	group.GET("/lookup/details", lookupLimit, h.lookupDetails)
	group.GET("/catalog", needsRead, h.catalogSearch)
	group.POST("/catalog/:id/save", needsWrite, h.catalogSave)
	group.PATCH("/catalog/:id", h.catalogUpdate)
	group.DELETE("/catalog/:id", h.catalogDelete)
	group.PUT("/planned/order", needsWrite, h.reorderPlanned)
	group.GET("/ranking", needsRead, h.ranking)
	group.POST("/ranking/moves", needsWrite, h.moveInRanking)
	group.DELETE("/ranking/moves/:id", needsWrite, h.clearMove)
	group.GET("/compare/next", needsRead, h.nextComparison)
	group.GET("/compare/place", needsRead, h.placeItem)
	group.GET("/comparisons", needsRead, h.listComparisons)
	group.POST("/comparisons", needsWrite, h.createComparison)
	group.PATCH("/comparisons/:id", needsWrite, h.updateComparison)
	group.DELETE("/comparisons/:id", needsWrite, h.deleteComparison)
	group.GET("/:id", needsRead, h.get)
	group.PATCH("/:id", needsWrite, h.update)
	group.DELETE("/:id", needsWrite, h.delete)
}

// list supports ?type=&status=a,b&favorite=true|false&sort=updated|created|title|rating|finished|release|priority
// plus the internal/search params (q, limit, offset, exclude) and returns the caller's own saves:
// ranked for q (sort ignored), else in sort order, all of them unless limit is given.
func (h *handlers) list(c *gin.Context) {
	q, err := search.FromRequest(c)
	if err != nil {
		apierr.BadRequest(c, err.Error())
		return
	}
	filter := ListFilter{
		Type:   c.Query("type"),
		Sort:   c.Query("sort"),
		Search: q,
	}
	if raw := c.Query("status"); raw != "" {
		filter.Statuses = strings.Split(raw, ",")
	}
	if raw := c.Query("favorite"); raw != "" {
		fav, err := strconv.ParseBool(raw)
		if err != nil {
			apierr.BadRequest(c, "invalid favorite")
			return
		}
		filter.Favorite = &fav
	}
	items, err := ListMedia(c.Request.Context(), filter)
	if err != nil {
		apierr.Respond(c, err)
		return
	}
	for i := range items {
		items[i].CoverURL = h.safeCover(items[i].CoverURL)
	}
	c.JSON(http.StatusOK, gin.H{"items": items})
}

type reorderBody struct {
	IDs []uint `json:"ids" binding:"required"`
}

func (h *handlers) reorderPlanned(c *gin.Context) {
	var body reorderBody
	if !bind.JSON(c, &body) {
		return
	}
	if err := ReorderPlanned(c.Request.Context(), body.IDs); err != nil {
		apierr.Respond(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *handlers) meta(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"types": mediatype.All, "statuses": MediaStatuses})
}

func (h *handlers) stats(c *gin.Context) {
	stats, err := GetMediaStats(c.Request.Context(), clock.Now())
	if err != nil {
		apierr.Respond(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"stats": stats})
}

func (h *handlers) get(c *gin.Context) {
	id, ok := bind.ID(c, "id")
	if !ok {
		return
	}
	item, err := GetMedia(c.Request.Context(), id)
	if err != nil {
		apierr.Respond(c, err)
		return
	}
	item.CoverURL = h.safeCover(item.CoverURL)
	c.JSON(http.StatusOK, gin.H{"item": item})
}

// create saves a catalog entry for the caller, adding it to the catalog unless one with the same
// source + external_id exists (then that row is reused). 201 for a new save, 200 when the caller
// already had it saved.
func (h *handlers) create(c *gin.Context) {
	var body MediaInput
	if !bind.JSON(c, &body) {
		return
	}
	if !h.coverOK(c, body.CatalogInput) {
		return
	}
	item, created, err := CreateMedia(c.Request.Context(), body, clock.Now())
	if err != nil {
		apierr.Respond(c, err)
		return
	}
	h.respondSave(c, item, created)
}

func (h *handlers) respondSave(c *gin.Context, item *Entry, created bool) {
	item.CoverURL = h.safeCover(item.CoverURL)
	status := http.StatusOK
	if created {
		status = http.StatusCreated
	}
	c.JSON(status, gin.H{"item": item})
}

// update changes the caller's own fields of a save. Catalog fields go through PATCH /catalog/:id.
func (h *handlers) update(c *gin.Context) {
	id, ok := bind.ID(c, "id")
	if !ok {
		return
	}
	var body PersonalInput
	if !bind.JSON(c, &body) {
		return
	}
	item, err := UpdateMedia(c.Request.Context(), id, body, clock.Now())
	if err != nil {
		apierr.Respond(c, err)
		return
	}
	item.CoverURL = h.safeCover(item.CoverURL)
	c.JSON(http.StatusOK, gin.H{"item": item})
}

// delete removes the caller's save; the catalog entry stays.
func (h *handlers) delete(c *gin.Context) {
	id, ok := bind.ID(c, "id")
	if !ok {
		return
	}
	if err := DeleteMedia(c.Request.Context(), id); err != nil {
		apierr.Respond(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

// catalogSearch lists shared catalog entries: ?type= plus the internal/search params (q, limit,
// offset, exclude). Ranked for q; newest first (50) without.
func (h *handlers) catalogSearch(c *gin.Context) {
	q, err := search.FromRequest(c)
	if err != nil {
		apierr.BadRequest(c, err.Error())
		return
	}
	items, err := SearchCatalog(c.Request.Context(), q, c.Query("type"))
	if err != nil {
		apierr.Respond(c, err)
		return
	}
	for i := range items {
		items[i].CoverURL = h.safeCover(items[i].CoverURL)
	}
	c.JSON(http.StatusOK, gin.H{"items": items})
}

// catalogSave saves an existing catalog entry for the caller (optional personal fields in the body).
func (h *handlers) catalogSave(c *gin.Context) {
	id, ok := bind.ID(c, "id")
	if !ok {
		return
	}
	var body PersonalInput
	if c.Request.ContentLength != 0 {
		if err := c.ShouldBindJSON(&body); err != nil && !errors.Is(err, io.EOF) { // EOF: empty chunked body
			apierr.BadRequest(c, "invalid request body")
			return
		}
	}
	item, created, err := SaveCatalogItem(c.Request.Context(), id, body, clock.Now())
	if err != nil {
		apierr.Respond(c, err)
		return
	}
	h.respondSave(c, item, created)
}

// catalogUpdate edits a catalog entry (its creator or an admin).
func (h *handlers) catalogUpdate(c *gin.Context) {
	id, ok := bind.ID(c, "id")
	if !ok {
		return
	}
	var body CatalogInput
	if !bind.JSON(c, &body) {
		return
	}
	if !h.coverOK(c, body) {
		return
	}
	item, err := UpdateCatalog(c.Request.Context(), id, body)
	if err != nil {
		apierr.Respond(c, err)
		return
	}
	item.CoverURL = h.safeCover(item.CoverURL)
	c.JSON(http.StatusOK, gin.H{"item": item})
}

// catalogDelete removes a catalog entry for everyone (admin only).
func (h *handlers) catalogDelete(c *gin.Context) {
	id, ok := bind.ID(c, "id")
	if !ok {
		return
	}
	if err := DeleteCatalog(c.Request.Context(), id); err != nil {
		apierr.Respond(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

// coverOK rejects a cover URL that isn't https on a lookup source's image host: a
// catalog cover loads in every user's browser.
func (h *handlers) coverOK(c *gin.Context, in CatalogInput) bool {
	if in.CoverURL.Set && in.CoverURL.Value != nil && !h.lookup.CoverAllowed(*in.CoverURL.Value) {
		apierr.BadRequest(c, "cover_url must be an https image from a supported lookup source")
		return false
	}
	return true
}

// safeCover drops a stored cover that wouldn't pass coverOK (rows from before the rule), so an
// old arbitrary URL is never handed to another user's browser.
func (h *handlers) safeCover(u string) string {
	if h.lookup.CoverAllowed(u) {
		return u
	}
	return ""
}

// lookupSearch returns candidate matches: ?type=movie&q=heat. Without a type it searches every
// source and lists the types whose source failed in "failed", so the rest still show.
func (h *handlers) lookupSearch(c *gin.Context) {
	if c.Query("type") == "" {
		results, failed := h.lookup.SearchAll(c.Request.Context(), c.Query("q"))
		failedTypes := make([]mediatype.Type, 0, len(failed))
		for _, f := range failed {
			failedTypes = append(failedTypes, f.Type)
			if c.Request.Context().Err() == nil {
				logx.From(c).Warn("media lookup source failed", "event", "media.lookup_source_failed", "type", f.Type, "detail", upstream.Detail(f.Err))
			}
		}
		c.JSON(http.StatusOK, gin.H{"results": results, "failed": failedTypes})
		return
	}
	results, err := h.lookup.Search(c.Request.Context(), mediatype.Type(c.Query("type")), c.Query("q"))
	if err != nil {
		respondLookupError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"results": results})
}

// lookupDetails returns the full record for one match: ?source=tmdb&id=movie/949. It may come from
// the shared catalog; refresh=1 always asks the source.
func (h *handlers) lookupDetails(c *gin.Context) {
	result, err := LookupDetails(c.Request.Context(), h.lookup, c.Query("source"), c.Query("id"), c.Query("refresh") == "1")
	if err != nil {
		respondLookupError(c, err)
		return
	}
	result.CoverURL = h.safeCover(result.CoverURL)
	c.JSON(http.StatusOK, gin.H{"result": result})
}

// respondLookupError maps lookup errors to fixed client messages. The error text can
// describe the upstream request (URL, API key, response body), so it is only logged
// (redacted) and never sent to the client.
func respondLookupError(c *gin.Context, err error) {
	status, msg := http.StatusBadGateway, "Lookup service unavailable"
	switch {
	case errors.Is(err, lookup.ErrNotConfigured):
		status, msg = http.StatusServiceUnavailable, "Lookup is not configured"
	case errors.Is(err, lookup.ErrUnsupported):
		status, msg = http.StatusBadRequest, "Lookup is not supported for this media type"
	case errors.Is(err, lookup.ErrNotFound):
		status, msg = http.StatusNotFound, "Lookup result not found"
	}
	if status != http.StatusNotFound && status != http.StatusBadRequest {
		route := c.FullPath()
		if route == "" {
			route = "(no route)"
		}
		logx.From(c).Error("media lookup failed", "event", "media.lookup_failed", "method", c.Request.Method, "route", route, "status", status, "detail", upstream.Detail(err))
	}
	c.JSON(status, gin.H{"error": msg})
}

// ranking: ?type= (required). The caller's completed saves of that type, ranked from their
// comparisons.
func (h *handlers) ranking(c *gin.Context) {
	r, err := GetRanking(c.Request.Context(), c.Query("type"))
	if err != nil {
		apierr.Respond(c, err)
		return
	}
	h.respondRanking(c, r)
}

func (h *handlers) respondRanking(c *gin.Context, r *Ranking) {
	for i := range r.Items {
		r.Items[i].CoverURL = h.safeCover(r.Items[i].CoverURL)
	}
	c.JSON(http.StatusOK, gin.H{"ranking": r})
}

// moveInRanking puts a save between two others by hand (MoveInput) and returns the new ranking.
func (h *handlers) moveInRanking(c *gin.Context) {
	var body MoveInput
	if !bind.JSON(c, &body) {
		return
	}
	r, err := MoveInRanking(c.Request.Context(), body)
	if err != nil {
		apierr.Respond(c, err)
		return
	}
	h.respondRanking(c, r)
}

// clearMove: :id is the save. Its place goes back to its answers.
func (h *handlers) clearMove(c *gin.Context) {
	id, ok := bind.ID(c, "id")
	if !ok {
		return
	}
	if err := ClearMove(c.Request.Context(), id); err != nil {
		apierr.Respond(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

// nextComparison: ?type= (required) and skip=12-34,56-78 (save id pairs not to ask now).
// {"pair": null} when there is nothing left to compare.
func (h *handlers) nextComparison(c *gin.Context) {
	var skip []SavePair
	for _, raw := range strings.Split(c.Query("skip"), ",") {
		if raw == "" {
			continue
		}
		a, b, ok := strings.Cut(raw, "-")
		left, errA := strconv.ParseUint(a, 10, 64)
		right, errB := strconv.ParseUint(b, 10, 64)
		if !ok || errA != nil || errB != nil {
			apierr.BadRequest(c, "invalid skip")
			return
		}
		skip = append(skip, SavePair{uint(left), uint(right)})
	}
	pair, err := NextComparison(c.Request.Context(), c.Query("type"), skip, rand.Float64)
	if err != nil {
		apierr.Respond(c, err)
		return
	}
	if pair != nil {
		for i := range pair {
			pair[i].CoverURL = h.safeCover(pair[i].CoverURL)
		}
	}
	c.JSON(http.StatusOK, gin.H{"pair": pair})
}

// placeItem: ?id= (a completed save) and skip=12,34 (saves not to ask about now). Where the save
// belongs in its type's ranking so far, and who to compare it with next.
func (h *handlers) placeItem(c *gin.Context) {
	id, err := strconv.ParseUint(c.Query("id"), 10, 64)
	if err != nil {
		apierr.BadRequest(c, "invalid id")
		return
	}
	var skip []uint
	for _, raw := range strings.Split(c.Query("skip"), ",") {
		if raw == "" {
			continue
		}
		s, err := strconv.ParseUint(raw, 10, 64)
		if err != nil {
			apierr.BadRequest(c, "invalid skip")
			return
		}
		skip = append(skip, uint(s))
	}
	p, err := PlaceItem(c.Request.Context(), uint(id), skip)
	if err != nil {
		apierr.Respond(c, err)
		return
	}
	for _, e := range []*Entry{&p.Item, p.Opponent, p.Above, p.Below} {
		if e != nil {
			e.CoverURL = h.safeCover(e.CoverURL)
		}
	}
	c.JSON(http.StatusOK, gin.H{"placement": p})
}

// listComparisons: ?type= (optional). The caller's answers, newest first.
func (h *handlers) listComparisons(c *gin.Context) {
	items, err := ListComparisons(c.Request.Context(), c.Query("type"))
	if err != nil {
		apierr.Respond(c, err)
		return
	}
	for i := range items {
		h.safeSides(&items[i])
	}
	c.JSON(http.StatusOK, gin.H{"items": items})
}

func (h *handlers) createComparison(c *gin.Context) {
	var body ComparisonInput
	if !bind.JSON(c, &body) {
		return
	}
	item, err := CreateComparison(c.Request.Context(), body)
	if err != nil {
		apierr.Respond(c, err)
		return
	}
	h.safeSides(item)
	c.JSON(http.StatusCreated, gin.H{"item": item})
}

type comparisonUpdateBody struct {
	Outcome ComparisonOutcome `json:"outcome" binding:"required"`
}

func (h *handlers) updateComparison(c *gin.Context) {
	id, ok := bind.ID(c, "id")
	if !ok {
		return
	}
	var body comparisonUpdateBody
	if !bind.JSON(c, &body) {
		return
	}
	item, err := UpdateComparison(c.Request.Context(), id, body.Outcome)
	if err != nil {
		apierr.Respond(c, err)
		return
	}
	h.safeSides(item)
	c.JSON(http.StatusOK, gin.H{"item": item})
}

func (h *handlers) deleteComparison(c *gin.Context) {
	id, ok := bind.ID(c, "id")
	if !ok {
		return
	}
	if err := DeleteComparison(c.Request.Context(), id); err != nil {
		apierr.Respond(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *handlers) safeSides(e *ComparisonEntry) {
	e.Left.CoverURL = h.safeCover(e.Left.CoverURL)
	e.Right.CoverURL = h.safeCover(e.Right.CoverURL)
}
