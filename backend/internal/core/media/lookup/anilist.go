package lookup

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"be-simpletracker/internal/core/media/mediatype"
	"be-simpletracker/internal/upstream"

	"golang.org/x/time/rate"
)

// aniList looks up anime and comics.
type aniList struct{ api *upstream.Client }

func newAniList(cfg Config) *aniList {
	return &aniList{api: upstream.New(upstream.Config{
		Name: "AniList", BaseURL: cfg.AniListURL,
		// 30 a minute (90 once their "degraded state" ends). A search for every type makes two.
		Rate: rate.Every(2 * time.Second), Burst: 10, MaxWait: 3 * time.Second,
	})}
}

func (p *aniList) Name() string { return "anilist" }

const aniListFields = `id type format
  title { romaji english }
  startDate { year }
  coverImage { extraLarge large }
  description(asHtml: false)
  genres episodes chapters volumes
  studios(isMain: true) { nodes { name } }
  staff(perPage: 6, sort: [RELEVANCE]) { edges { role } nodes { name { full } } }`

type aniListMedia struct {
	ID     int    `json:"id"`
	Type   string `json:"type"`
	Format string `json:"format"`
	Title  struct {
		Romaji  string `json:"romaji"`
		English string `json:"english"`
	} `json:"title"`
	StartDate struct {
		Year int `json:"year"`
	} `json:"startDate"`
	CoverImage struct {
		ExtraLarge string `json:"extraLarge"`
		Large      string `json:"large"`
	} `json:"coverImage"`
	Description string   `json:"description"`
	Genres      []string `json:"genres"`
	Episodes    int      `json:"episodes"`
	Chapters    int      `json:"chapters"`
	Volumes     int      `json:"volumes"`
	Studios     struct {
		Nodes []struct {
			Name string `json:"name"`
		} `json:"nodes"`
	} `json:"studios"`
	Staff struct {
		Edges []struct {
			Role string `json:"role"`
		} `json:"edges"`
		Nodes []struct {
			Name struct {
				Full string `json:"full"`
			} `json:"name"`
		} `json:"nodes"`
	} `json:"staff"`
}

func (p *aniList) query(ctx context.Context, query string, vars map[string]any, out any) error {
	var resp struct {
		Data   json.RawMessage `json:"data"`
		Errors []struct {
			Message string `json:"message"`
			Status  int    `json:"status"`
		} `json:"errors"`
	}
	if err := p.api.Post(ctx, "", map[string]any{"query": query, "variables": vars}, &resp); err != nil {
		return err
	}
	if len(resp.Errors) > 0 {
		if resp.Errors[0].Status == http.StatusNotFound {
			return ErrNotFound
		}
		return upstream.Errorf(ErrUpstream, "anilist: %s", resp.Errors[0].Message)
	}
	return json.Unmarshal(resp.Data, out)
}

func (p *aniList) Search(ctx context.Context, mediaType mediatype.Type, query string) ([]Result, error) {
	kind := "ANIME"
	if mediaType == mediatype.Comic {
		kind = "MANGA"
	}
	var data struct {
		Page struct {
			Media []aniListMedia `json:"media"`
		} `json:"Page"`
	}
	q := `query ($search: String, $type: MediaType, $perPage: Int) {
  Page(perPage: $perPage) { media(search: $search, type: $type, isAdult: false) { ` + aniListFields + ` } }
}`
	vars := map[string]any{"search": query, "type": kind, "perPage": maxResults}
	if err := p.query(ctx, q, vars, &data); err != nil {
		return nil, err
	}
	results := make([]Result, 0, len(data.Page.Media))
	for _, m := range data.Page.Media {
		results = append(results, aniListResult(m))
	}
	return results, nil
}

func (p *aniList) Details(ctx context.Context, externalID string) (*Result, error) {
	id, err := strconv.Atoi(externalID)
	if err != nil || id <= 0 {
		return nil, fmt.Errorf("%w: bad anilist id %q", ErrNotFound, externalID)
	}
	var data struct {
		Media *aniListMedia `json:"Media"`
	}
	q := `query ($id: Int) { Media(id: $id) { ` + aniListFields + ` } }`
	if err := p.query(ctx, q, map[string]any{"id": id}, &data); err != nil {
		return nil, err
	}
	if data.Media == nil {
		return nil, ErrNotFound
	}
	r := aniListResult(*data.Media)
	return &r, nil
}

func aniListResult(m aniListMedia) Result {
	title := m.Title.English
	if title == "" {
		title = m.Title.Romaji
	}
	cover := m.CoverImage.ExtraLarge
	if cover == "" {
		cover = m.CoverImage.Large
	}
	r := Result{
		Source:      "anilist",
		ExternalID:  strconv.Itoa(m.ID),
		Title:       title,
		ReleaseYear: intPtr(m.StartDate.Year),
		Synopsis:    cleanText(m.Description),
		Genres:      joinLimit(m.Genres, 4),
		CoverURL:    cover,
	}
	if m.Type == "MANGA" {
		// Credit the author(s) from staff roles like "Story & Art", "Story".
		var authors []string
		for i, e := range m.Staff.Edges {
			role := strings.ToLower(e.Role)
			if i < len(m.Staff.Nodes) && (strings.Contains(role, "story") || strings.Contains(role, "art")) {
				authors = append(authors, m.Staff.Nodes[i].Name.Full)
			}
		}
		r.Creator = joinLimit(authors, 2)
		r.Length = intPtr(m.Chapters)
		if r.Length == nil {
			r.Length = intPtr(m.Volumes)
		}
	} else {
		studios := make([]string, 0, len(m.Studios.Nodes))
		for _, n := range m.Studios.Nodes {
			studios = append(studios, n.Name)
		}
		r.Creator = joinLimit(studios, 2)
		r.Length = intPtr(m.Episodes)
	}
	return r
}
