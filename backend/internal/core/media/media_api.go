package media

import (
	"be-simpletracker/internal/core/media/controller"
	"be-simpletracker/internal/core/media/lookup"
	"be-simpletracker/internal/env"
	"be-simpletracker/internal/features"
	"be-simpletracker/internal/module"

	"github.com/gin-gonic/gin"
)

var Module = module.Module{Prefix: "/media", Feature: features.Media, Register: func(group *gin.RouterGroup) {
	lookupService := lookup.NewService(env.OptionalString("TMDB_API_KEY"))
	applyLookupURLOverrides(lookupService)
	controller.RegisterMediaRoutes(group, lookupService)
}}

// applyLookupURLOverrides points the lookup sources at other servers (the e2e suite's fake
// upstream). Ignored in production so a stray variable can't redirect real lookups.
func applyLookupURLOverrides(s *lookup.Service) {
	if env.IsProduction() {
		return
	}
	for key, dst := range map[string]*string{
		"LOOKUP_TMDB_URL":        &s.TMDBBase,
		"LOOKUP_TMDB_IMAGE_URL":  &s.TMDBImageBase,
		"LOOKUP_OPENLIBRARY_URL": &s.OpenLibBase,
		"LOOKUP_OPENLIB_COVERS":  &s.OpenLibCovers,
		"LOOKUP_ANILIST_URL":     &s.AniListURL,
		"LOOKUP_ITUNES_URL":      &s.ITunesBase,
	} {
		if v := env.OptionalString(key); v != "" {
			*dst = v
		}
	}
}
