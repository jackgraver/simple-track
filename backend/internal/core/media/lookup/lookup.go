// Package lookup searches public media databases (TMDB, Open Library,
// AniList, iTunes) so items can be filled in without manual research.
package lookup

import (
	"context"
	"errors"
	"fmt"
	"html"
	"regexp"
	"slices"
	"strings"
	"sync"
	"time"

	"be-simpletracker/internal/core/media/mediatype"
	"be-simpletracker/internal/upstream"
)

var (
	ErrNotConfigured = upstream.ErrNotConfigured
	ErrUnsupported   = errors.New("no lookup source for this media type")
	ErrNotFound      = upstream.ErrNotFound
	ErrUpstream      = upstream.ErrFailed
)

// Result is a provider-neutral match, shaped like the MediaItem fields it fills.
type Result struct {
	Type        mediatype.Type `json:"type,omitempty"` // set by Search; Details leaves it empty
	Source      string         `json:"source"`         // tmdb, openlibrary, anilist, itunes
	ExternalID  string         `json:"external_id"`    // provider-specific, e.g. "movie/949"
	Title       string         `json:"title"`
	Creator     string         `json:"creator"`
	ReleaseYear *int           `json:"release_year"`
	Synopsis    string         `json:"synopsis"`
	Genres      string         `json:"genres"`
	CoverURL    string         `json:"cover_url"`
	Length      *int           `json:"length"`
}

// Provider is one online source.
type Provider interface {
	// Name is the Source of its results.
	Name() string
	// Search returns candidate matches for a title. Results may be partial (e.g. no creator for
	// TMDB); Details has the rest.
	Search(ctx context.Context, mediaType mediatype.Type, query string) ([]Result, error)
	// Details returns the full record for an ExternalID this provider issued.
	Details(ctx context.Context, externalID string) (*Result, error)
}

// Config has the providers' addresses (overridden in tests) and what differs per install.
type Config struct {
	TMDBKey string
	// Disabled names providers to leave alone, e.g. while one misbehaves.
	Disabled []string

	TMDBBase      string
	TMDBImageBase string
	OpenLibBase   string
	OpenLibCovers string
	AniListURL    string
	ITunesBase    string
}

func DefaultConfig() Config {
	return Config{
		TMDBBase:      "https://api.themoviedb.org/3",
		TMDBImageBase: "https://image.tmdb.org/t/p",
		OpenLibBase:   "https://openlibrary.org",
		OpenLibCovers: "https://covers.openlibrary.org",
		AniListURL:    "https://graphql.anilist.co",
		ITunesBase:    "https://itunes.apple.com",
	}
}

type Service struct {
	// byType lists the providers for each type, preferred first: Search uses the next one when
	// one fails.
	byType map[mediatype.Type][]Provider
	byName map[string]Provider
	// coverBases are the configured image hosts (CoverAllowed).
	coverBases []string

	searches *upstream.Cache[[]Result]
	details  *upstream.Cache[Result]
	clients  []*upstream.Client
}

func NewService(cfg Config) *Service {
	tmdb := newTMDB(cfg)
	books := newOpenLibrary(cfg)
	aniList := newAniList(cfg)
	iTunes := newITunes(cfg)
	s := newService(map[mediatype.Type][]Provider{
		mediatype.Movie:   {tmdb},
		mediatype.TV:      {tmdb},
		mediatype.Book:    {books},
		mediatype.Anime:   {aniList},
		mediatype.Comic:   {aniList},
		mediatype.Album:   {iTunes},
		mediatype.Podcast: {iTunes},
	}, cfg.Disabled)
	s.coverBases = []string{cfg.TMDBImageBase, cfg.OpenLibCovers}
	s.clients = []*upstream.Client{tmdb.api, books.api, aniList.api, iTunes.api}
	return s
}

func newService(byType map[mediatype.Type][]Provider, disabled []string) *Service {
	s := &Service{
		byType: make(map[mediatype.Type][]Provider, len(byType)),
		byName: map[string]Provider{},
		searches: upstream.NewCache[[]Result](upstream.CacheConfig{
			Max: 1000, TTL: time.Hour, StaleFor: 24 * time.Hour, FetchTimeout: fetchTimeout,
		}),
		details: upstream.NewCache[Result](upstream.CacheConfig{
			Max: 1000, TTL: 6 * time.Hour, StaleFor: 7 * 24 * time.Hour, FetchTimeout: fetchTimeout,
		}),
	}
	for t, providers := range byType {
		s.byType[t] = []Provider{}
		for _, p := range providers {
			if slices.Contains(disabled, p.Name()) {
				p = disabledProvider{p.Name()}
			} else {
				s.byType[t] = append(s.byType[t], p)
			}
			s.byName[p.Name()] = p
		}
	}
	return s
}

// Has reports whether name is a provider, disabled or not.
func (s *Service) Has(name string) bool { return s.byName[name] != nil }

// disabledProvider stands in for a provider in Config.Disabled when its details are asked for.
type disabledProvider struct{ name string }

func (d disabledProvider) Name() string { return d.name }
func (d disabledProvider) Search(context.Context, mediatype.Type, string) ([]Result, error) {
	return nil, upstream.Errorf(ErrNotConfigured, "%s is disabled", d.name)
}
func (d disabledProvider) Details(context.Context, string) (*Result, error) {
	return nil, upstream.Errorf(ErrNotConfigured, "%s is disabled", d.name)
}

// Reset forgets everything learned from the providers: cached answers, failures, throttling.
func (s *Service) Reset() {
	s.searches.Reset()
	s.details.Reset()
	for _, c := range s.clients {
		c.Reset()
	}
}

const (
	maxResults = 8
	// fetchTimeout bounds one search or details fetch, retries included.
	fetchTimeout = 15 * time.Second
)

// Search returns candidate matches for a title from the first provider for its type that answers.
// If none does, the error is the preferred provider's; ErrNotConfigured only when none is set up.
func (s *Service) Search(ctx context.Context, mediaType mediatype.Type, query string) ([]Result, error) {
	query = strings.Join(strings.Fields(query), " ")
	if query == "" {
		return []Result{}, nil
	}
	providers, ok := s.byType[mediaType]
	if !ok {
		return nil, fmt.Errorf("%w: %s", ErrUnsupported, mediaType)
	}
	var firstErr error
	for _, p := range providers {
		results, err := s.searchOne(ctx, p, mediaType, query)
		if err == nil {
			return results, nil
		}
		if firstErr == nil || errors.Is(firstErr, ErrNotConfigured) {
			firstErr = err
		}
		if ctx.Err() != nil {
			break
		}
	}
	if firstErr == nil {
		firstErr = upstream.Errorf(ErrNotConfigured, "every source for %s is disabled", mediaType)
	}
	return nil, firstErr
}

func (s *Service) searchOne(ctx context.Context, p Provider, mediaType mediatype.Type, query string) ([]Result, error) {
	key := strings.Join([]string{p.Name(), string(mediaType), strings.ToLower(query)}, "|")
	results, err := s.searches.Do(ctx, key, func(ctx context.Context) ([]Result, error) {
		results, err := p.Search(ctx, mediaType, query)
		if err != nil {
			return nil, err
		}
		if len(results) > maxResults {
			results = results[:maxResults]
		}
		for i := range results {
			results[i].Type = mediaType
		}
		return results, nil
	})
	if err != nil {
		return nil, err
	}
	return append([]Result{}, results...), nil // the cached slice is shared
}

// Searchable is every media type with an online source, in the order SearchAll returns them.
var Searchable = []mediatype.Type{mediatype.Movie, mediatype.TV, mediatype.Book, mediatype.Anime, mediatype.Comic, mediatype.Album, mediatype.Podcast}

// sourceTimeout bounds each source in SearchAll, so one slow source doesn't hold up the rest.
const sourceTimeout = 5 * time.Second

// SourceError is one type's search that failed in SearchAll.
type SourceError struct {
	Type mediatype.Type
	Err  error
}

// SearchAll searches every source at once, for when the type isn't known yet. A failed or slow
// source is left out and reported in failed; one that isn't configured (no TMDB key) is left out
// without a report, as there's nothing to retry.
func (s *Service) SearchAll(ctx context.Context, query string) (results []Result, failed []SourceError) {
	found := make([][]Result, len(Searchable))
	errs := make([]error, len(Searchable))
	var wg sync.WaitGroup
	for i, t := range Searchable {
		wg.Go(func() {
			ctx, cancel := context.WithTimeout(ctx, sourceTimeout)
			defer cancel()
			found[i], errs[i] = s.Search(ctx, t, query)
		})
	}
	wg.Wait()
	results = []Result{}
	for i, t := range Searchable {
		switch {
		case errs[i] == nil:
			results = append(results, found[i]...)
		case !errors.Is(errs[i], ErrNotConfigured):
			failed = append(failed, SourceError{Type: t, Err: errs[i]})
		}
	}
	return results, failed
}

// Details returns the full record for a result previously returned by Search, from the provider
// that issued its id.
func (s *Service) Details(ctx context.Context, source, externalID string) (*Result, error) {
	p, ok := s.byName[source]
	if !ok {
		return nil, fmt.Errorf("%w: unknown source %q", ErrUnsupported, source)
	}
	r, err := s.details.Do(ctx, source+"|"+externalID, func(ctx context.Context) (Result, error) {
		r, err := p.Details(ctx, externalID)
		if err != nil {
			return Result{}, err
		}
		return *r, nil
	})
	if err != nil {
		return nil, err
	}
	return &r, nil
}

// yearFromDate parses the year from "2006-01-02"-style or RFC3339 strings.
func yearFromDate(s string) *int {
	if len(s) < 4 {
		return nil
	}
	var y int
	if _, err := fmt.Sscanf(s[:4], "%d", &y); err != nil || y <= 0 {
		return nil
	}
	return &y
}

func intPtr(n int) *int {
	if n <= 0 {
		return nil
	}
	return &n
}

var (
	tagRe        = regexp.MustCompile(`<[^>]*>`)
	blankLinesRe = regexp.MustCompile(`\n{3,}`)
)

// cleanText strips HTML tags/entities and tidies whitespace.
func cleanText(s string) string {
	s = strings.ReplaceAll(s, "<br>", "\n")
	s = strings.ReplaceAll(s, "<br/>", "\n")
	s = strings.ReplaceAll(s, "<br />", "\n")
	s = html.UnescapeString(tagRe.ReplaceAllString(s, ""))
	s = strings.ReplaceAll(s, "\r\n", "\n")
	return strings.TrimSpace(blankLinesRe.ReplaceAllString(s, "\n\n"))
}

func joinLimit(items []string, limit int) string {
	out := make([]string, 0, limit)
	seen := map[string]bool{}
	for _, it := range items {
		it = strings.TrimSpace(it)
		key := strings.ReplaceAll(strings.ToLower(it), "-", " ")
		if it == "" || seen[key] {
			continue
		}
		seen[key] = true
		out = append(out, it)
		if len(out) == limit {
			break
		}
	}
	return strings.Join(out, ", ")
}
