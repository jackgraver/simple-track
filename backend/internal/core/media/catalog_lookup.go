package media

import (
	"context"
	"errors"
	"time"

	"be-simpletracker/internal/clock"
	"be-simpletracker/internal/core/media/lookup"
	"be-simpletracker/internal/database"
)

// catalogMaxAge is how long a catalog entry answers for its source: long enough to spare most
// calls, short enough that a running show's episode count catches up.
const catalogMaxAge = 30 * 24 * time.Hour

// LookupDetails returns the full record for a search result. A recent catalog entry for it answers
// without asking the source; an older one still does when the source can't. refresh always asks the
// source, for replacing a catalog entry's data with it.
func LookupDetails(ctx context.Context, sources *lookup.Service, source, externalID string, refresh bool) (*lookup.Result, error) {
	if refresh {
		return sources.Details(ctx, source, externalID)
	}
	item, err := catalogItemFor(ctx, source, externalID)
	if err != nil {
		return nil, err
	}
	if item != nil && item.FetchedAt != nil && clock.Now().Sub(*item.FetchedAt) < catalogMaxAge {
		return lookupResult(item), nil
	}
	result, err := sources.Details(ctx, source, externalID)
	if item != nil && (errors.Is(err, lookup.ErrUpstream) || errors.Is(err, lookup.ErrNotConfigured)) {
		return lookupResult(item), nil
	}
	return result, err
}

// catalogItemFor returns the catalog entry for a source's id, or nil. It reads outside the request
// transaction, which would otherwise stay open during the call to the source.
func catalogItemFor(ctx context.Context, source, externalID string) (*MediaItem, error) {
	if source == "" || externalID == "" {
		return nil, nil
	}
	var item *MediaItem
	err := database.Apart(ctx, func(ctx context.Context) error {
		var found MediaItem
		err := database.From(ctx).Where("source = ? AND external_id = ?", source, externalID).First(&found).Error
		if database.IsNotFound(err) {
			return nil
		}
		item = &found
		return err
	})
	if err != nil {
		return nil, err
	}
	return item, nil
}

func lookupResult(item *MediaItem) *lookup.Result {
	return &lookup.Result{
		Source: item.Source, ExternalID: item.ExternalID,
		Title: item.Title, Creator: item.Author, ReleaseYear: item.ReleaseYear, Synopsis: item.Synopsis,
		Genres: item.Genres, CoverURL: item.CoverURL, Length: item.Length,
	}
}
