package lookup

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"strings"

	"be-simpletracker/internal/core/media/mediatype"
	"be-simpletracker/internal/upstream"
)

// openLibrary looks up books.
type openLibrary struct {
	api    *upstream.Client
	covers string
}

func newOpenLibrary(cfg Config) *openLibrary {
	return &openLibrary{
		covers: cfg.OpenLibCovers,
		api: upstream.New(upstream.Config{
			Name: "Open Library", BaseURL: cfg.OpenLibBase,
			Rate: 1, Burst: 5, // 1 a second without a contact address in the User-Agent
		}),
	}
}

func (p *openLibrary) Name() string { return "openlibrary" }

const olSearchFields = "key,title,author_name,first_publish_year,cover_i,number_of_pages_median,subject"

type olDoc struct {
	Key              string   `json:"key"`
	Title            string   `json:"title"`
	AuthorName       []string `json:"author_name"`
	FirstPublishYear int      `json:"first_publish_year"`
	CoverID          int      `json:"cover_i"`
	Pages            int      `json:"number_of_pages_median"`
	Subject          []string `json:"subject"`
}

func (p *openLibrary) cover(id int, size string) string {
	if id <= 0 {
		return ""
	}
	return fmt.Sprintf("%s/b/id/%d-%s.jpg", p.covers, id, size)
}

func (p *openLibrary) search(ctx context.Context, q string, limit int) ([]olDoc, error) {
	var resp struct {
		Docs []olDoc `json:"docs"`
	}
	params := url.Values{"q": {q}, "limit": {fmt.Sprint(limit)}, "fields": {olSearchFields}}
	if err := p.api.Get(ctx, "/search.json", params, &resp); err != nil {
		return nil, err
	}
	return resp.Docs, nil
}

func (p *openLibrary) result(d olDoc, coverSize string) Result {
	return Result{
		Source:      "openlibrary",
		ExternalID:  d.Key,
		Title:       d.Title,
		Creator:     joinLimit(d.AuthorName, 2),
		ReleaseYear: intPtr(d.FirstPublishYear),
		Genres:      olGenres(d.Subject),
		CoverURL:    p.cover(d.CoverID, coverSize),
		Length:      intPtr(d.Pages),
	}
}

func (p *openLibrary) Search(ctx context.Context, _ mediatype.Type, query string) ([]Result, error) {
	docs, err := p.search(ctx, query, maxResults)
	if err != nil {
		return nil, err
	}
	results := make([]Result, 0, len(docs))
	for _, d := range docs {
		results = append(results, p.result(d, "M"))
	}
	return results, nil
}

var olWorkKeyRe = regexp.MustCompile(`^/works/OL\d+W$`)

func (p *openLibrary) Details(ctx context.Context, key string) (*Result, error) {
	if !olWorkKeyRe.MatchString(key) {
		return nil, fmt.Errorf("%w: bad open library key %q", ErrNotFound, key)
	}
	docs, err := p.search(ctx, "key:"+key, 1)
	if err != nil {
		return nil, err
	}
	if len(docs) == 0 {
		return nil, ErrNotFound
	}
	r := p.result(docs[0], "L")

	// The search index has no description; the work record does.
	var work struct {
		Description json.RawMessage `json:"description"`
	}
	// Failing beats answering without it: the answer is cached, then saved to the catalog.
	if err := p.api.Get(ctx, key+".json", nil, &work); err != nil && !errors.Is(err, ErrNotFound) {
		return nil, err
	}
	r.Synopsis = olDescription(work.Description)
	return &r, nil
}

// olDescription handles both "text" and {"type": ..., "value": "text"}.
func olDescription(raw json.RawMessage) string {
	if len(raw) == 0 {
		return ""
	}
	var text string
	if json.Unmarshal(raw, &text) != nil {
		var obj struct {
			Value string `json:"value"`
		}
		if json.Unmarshal(raw, &obj) != nil {
			return ""
		}
		text = obj.Value
	}
	// Strip trailing source/link boilerplate like "----------\nAlso contained in: ...".
	if i := strings.Index(text, "\n----"); i > 0 {
		text = text[:i]
	}
	return cleanText(text)
}

// olGenres picks a few readable subjects, skipping index noise like
// "nyt:..." / "award:..." tags and place/character headings.
func olGenres(subjects []string) string {
	keep := make([]string, 0, len(subjects))
	for _, sub := range subjects {
		lower := strings.ToLower(sub)
		if strings.ContainsAny(sub, ":(),") || strings.Contains(lower, "new york times") ||
			strings.Contains(lower, "award") || strings.Contains(lower, "large type") || len(sub) > 30 {
			continue
		}
		keep = append(keep, sub)
	}
	return joinLimit(keep, 3)
}
