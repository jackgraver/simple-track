package media

import (
	"log/slog"

	"be-simpletracker/internal/core/media/lookup"
	"be-simpletracker/internal/e2e/onreset"
	"be-simpletracker/internal/env"

	"github.com/gin-gonic/gin"
)

func Register(group *gin.RouterGroup) {
	cfg := lookupConfig()
	lookupService := lookup.NewService(cfg)
	for _, name := range cfg.Disabled {
		if !lookupService.Has(name) {
			slog.Warn("LOOKUP_DISABLED names an unknown source", "event", "media.lookup_disabled_unknown", "source", name)
		}
	}
	onreset.Do(lookupService.Reset)
	registerRoutes(group, lookupService)
}

// lookupConfig reads the lookup settings. Outside production the sources can be pointed at other
// servers (the e2e suite's fake upstream); there a stray variable can't redirect real lookups.
func lookupConfig() lookup.Config {
	cfg := lookup.DefaultConfig()
	cfg.TMDBKey = env.OptionalString("TMDB_API_KEY")
	cfg.Disabled = env.SliceOr("LOOKUP_DISABLED", ",", nil)
	if env.IsProduction() {
		return cfg
	}
	for key, dst := range map[string]*string{
		"LOOKUP_TMDB_URL":        &cfg.TMDBBase,
		"LOOKUP_TMDB_IMAGE_URL":  &cfg.TMDBImageBase,
		"LOOKUP_OPENLIBRARY_URL": &cfg.OpenLibBase,
		"LOOKUP_OPENLIB_COVERS":  &cfg.OpenLibCovers,
		"LOOKUP_ANILIST_URL":     &cfg.AniListURL,
		"LOOKUP_ITUNES_URL":      &cfg.ITunesBase,
	} {
		if v := env.OptionalString(key); v != "" {
			*dst = v
		}
	}
	return cfg
}
