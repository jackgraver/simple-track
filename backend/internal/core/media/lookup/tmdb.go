package lookup

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"be-simpletracker/internal/core/media/mediatype"
	"be-simpletracker/internal/upstream"
)

// tmdb looks up movies and TV.
type tmdb struct {
	api       *upstream.Client
	key       string
	imageBase string
}

func newTMDB(cfg Config) *tmdb {
	key := strings.TrimSpace(cfg.TMDBKey)
	return &tmdb{
		key:       key,
		imageBase: cfg.TMDBImageBase,
		api: upstream.New(upstream.Config{
			Name: "TMDB", BaseURL: cfg.TMDBBase, Auth: tmdbAuth(key),
			Rate: 20, Burst: 20, // they allow about 40 a second
		}),
	}
}

// tmdbAuth accepts either a v3 API key (query param) or a v4 read access token
// (bearer JWT); both are shown on the TMDB API settings page.
func tmdbAuth(key string) func(*http.Request) {
	return func(req *http.Request) {
		if strings.HasPrefix(key, "eyJ") {
			req.Header.Set("Authorization", "Bearer "+key)
			return
		}
		q := req.URL.Query()
		q.Set("api_key", key)
		req.URL.RawQuery = q.Encode()
	}
}

func (p *tmdb) Name() string { return "tmdb" }

func (p *tmdb) get(ctx context.Context, path string, params url.Values, out any) error {
	if p.key == "" {
		return upstream.Errorf(ErrNotConfigured, "set TMDB_API_KEY to look up movies and TV")
	}
	return p.api.Get(ctx, path, params, out)
}

func (p *tmdb) image(size, path string) string {
	if path == "" {
		return ""
	}
	return p.imageBase + "/" + size + path
}

type tmdbSearchItem struct {
	ID           int    `json:"id"`
	Title        string `json:"title"`
	Name         string `json:"name"`
	ReleaseDate  string `json:"release_date"`
	FirstAirDate string `json:"first_air_date"`
	Overview     string `json:"overview"`
	PosterPath   string `json:"poster_path"`
}

func (p *tmdb) Search(ctx context.Context, mediaType mediatype.Type, query string) ([]Result, error) {
	kind := "movie"
	if mediaType == mediatype.TV {
		kind = "tv"
	}
	var resp struct {
		Results []tmdbSearchItem `json:"results"`
	}
	params := url.Values{"query": {query}, "include_adult": {"false"}}
	if err := p.get(ctx, "/search/"+kind, params, &resp); err != nil {
		return nil, err
	}
	results := make([]Result, 0, len(resp.Results))
	for _, r := range resp.Results {
		title, date := r.Title, r.ReleaseDate
		if kind == "tv" {
			title, date = r.Name, r.FirstAirDate
		}
		results = append(results, Result{
			Source:      "tmdb",
			ExternalID:  fmt.Sprintf("%s/%d", kind, r.ID),
			Title:       title,
			ReleaseYear: yearFromDate(date),
			Synopsis:    r.Overview,
			CoverURL:    p.image("w185", r.PosterPath),
		})
	}
	return results, nil
}

type tmdbNamed struct {
	Name string `json:"name"`
}

func (p *tmdb) Details(ctx context.Context, externalID string) (*Result, error) {
	kind, id, ok := strings.Cut(externalID, "/")
	if !ok || (kind != "movie" && kind != "tv") || id == "" {
		return nil, fmt.Errorf("%w: bad tmdb id %q", ErrNotFound, externalID)
	}
	var d struct {
		tmdbSearchItem
		Runtime          int         `json:"runtime"`
		NumberOfEpisodes int         `json:"number_of_episodes"`
		Genres           []tmdbNamed `json:"genres"`
		CreatedBy        []tmdbNamed `json:"created_by"`
		Credits          struct {
			Crew []struct {
				Name string `json:"name"`
				Job  string `json:"job"`
			} `json:"crew"`
		} `json:"credits"`
	}
	params := url.Values{}
	if kind == "movie" {
		params.Set("append_to_response", "credits")
	}
	if err := p.get(ctx, "/"+kind+"/"+url.PathEscape(id), params, &d); err != nil {
		return nil, err
	}
	genres := make([]string, 0, len(d.Genres))
	for _, g := range d.Genres {
		genres = append(genres, g.Name)
	}
	r := &Result{
		Source:     "tmdb",
		ExternalID: externalID,
		Synopsis:   d.Overview,
		Genres:     joinLimit(genres, 4),
		CoverURL:   p.image("w500", d.PosterPath),
	}
	if kind == "movie" {
		var directors []string
		for _, c := range d.Credits.Crew {
			if c.Job == "Director" {
				directors = append(directors, c.Name)
			}
		}
		r.Title = d.Title
		r.ReleaseYear = yearFromDate(d.ReleaseDate)
		r.Creator = joinLimit(directors, 2)
		r.Length = intPtr(d.Runtime)
	} else {
		creators := make([]string, 0, len(d.CreatedBy))
		for _, c := range d.CreatedBy {
			creators = append(creators, c.Name)
		}
		r.Title = d.Name
		r.ReleaseYear = yearFromDate(d.FirstAirDate)
		r.Creator = joinLimit(creators, 2)
		r.Length = intPtr(d.NumberOfEpisodes)
	}
	return r, nil
}
