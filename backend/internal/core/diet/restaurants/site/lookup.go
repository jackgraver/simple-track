package site

import (
	"context"
	"encoding/base64"
	"slices"
	"sync"
	"time"
)

const (
	lookupTimeout = 15 * time.Second
	maxTried      = 16
	maxCovers     = 9
	maxSubpages   = 3
)

// Cover is an image the site offers. Preview is a small data: URL, so the picker never makes the
// user's browser load anything from the site.
type Cover struct {
	URL        string `json:"url"`
	Preview    string `json:"preview"`
	Fit        Fit    `json:"fit"`
	Background string `json:"background"`
}

type Result struct {
	URL    string  `json:"url"`
	Name   string  `json:"name"`
	Covers []Cover `json:"covers"`
}

// Lookup reads the page at rawURL: the image it gives link previews first, then the ones on the
// page, then those on its about and menu pages. A site without usable images has no covers.
func (c *Client) Lookup(ctx context.Context, rawURL string) (*Result, error) {
	normalized, err := Normalize(rawURL)
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(ctx, lookupTimeout)
	defer cancel()

	body, base, err := c.web.Get(ctx, normalized, "text/html,application/xhtml+xml", maxPageBytes)
	if err != nil {
		return nil, err
	}
	home := parsePage(body, base)
	links := home.links[:min(len(home.links), maxSubpages)]
	subpages := make([]page, len(links))
	each(links, len(links), func(i int, link string) {
		if body, base, err := c.web.Get(ctx, link, "text/html,application/xhtml+xml", maxPageBytes); err == nil {
			subpages[i] = parsePage(body, base)
		}
	})

	urls := slices.Concat(home.previews, home.images)
	for _, p := range subpages {
		urls = append(urls, p.images...)
	}
	return &Result{URL: normalized, Name: home.name(), Covers: c.covers(ctx, unique(urls))}, nil
}

func (c *Client) covers(ctx context.Context, urls []string) []Cover {
	urls = urls[:min(len(urls), maxTried)]
	found := make([]*Cover, len(urls))
	each(urls, 4, func(i int, u string) {
		img, err := c.image(ctx, u, previewSize)
		if err != nil {
			return
		}
		found[i] = &Cover{
			URL:        u,
			Preview:    "data:" + img.ContentType + ";base64," + base64.StdEncoding.EncodeToString(img.Data),
			Fit:        img.Fit,
			Background: img.Background,
		}
	})
	covers := []Cover{}
	seen := map[string]bool{}
	for _, f := range found {
		if f != nil && !seen[f.Preview] && len(covers) < maxCovers {
			seen[f.Preview] = true
			covers = append(covers, *f)
		}
	}
	return covers
}

// each runs do for every item, at most limit at a time.
func each(items []string, limit int, do func(i int, item string)) {
	var wg sync.WaitGroup
	slots := make(chan struct{}, max(limit, 1))
	for i, item := range items {
		wg.Add(1)
		slots <- struct{}{}
		go func() {
			defer func() { <-slots; wg.Done() }()
			do(i, item)
		}()
	}
	wg.Wait()
}

func unique(list []string) []string {
	seen := map[string]bool{}
	return slices.DeleteFunc(list, func(s string) bool {
		had := seen[s]
		seen[s] = true
		return had
	})
}
