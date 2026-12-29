package site

import (
	"bytes"
	"net/url"
	"path"
	"regexp"
	"strings"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

// Pages likely to have photos of the food or the room.
var photoPage = regexp.MustCompile(`(?i)(about|menu|food|gallery|photo|story)`)

type page struct {
	siteName string
	title    string
	previews []string // og:image and twitter:image
	images   []string
	links    []string // same-site pages worth looking at for more images
}

func parsePage(body []byte, base *url.URL) page {
	var p page
	doc, err := html.Parse(bytes.NewReader(body))
	if err != nil {
		return p
	}
	for n := range doc.Descendants() {
		if n.Type != html.ElementNode {
			continue
		}
		switch n.DataAtom {
		case atom.Title:
			if p.title == "" && n.FirstChild != nil {
				p.title = squash(n.FirstChild.Data)
			}
		case atom.Meta:
			key := attr(n, "property")
			if key == "" {
				key = attr(n, "name")
			}
			switch strings.ToLower(key) {
			case "og:site_name":
				p.siteName = squash(attr(n, "content"))
			case "og:image", "og:image:secure_url", "twitter:image":
				p.previews = appendURL(p.previews, base, attr(n, "content"))
			}
		case atom.Img:
			// Lazy loaders keep the real URL in a data attribute and a placeholder in src.
			for _, key := range []string{"data-src", "data-image", "src"} {
				if v := attr(n, key); v != "" && !strings.HasPrefix(v, "data:") {
					p.images = appendURL(p.images, base, v)
					break
				}
			}
		case atom.A:
			u := resolve(base, attr(n, "href"))
			if u != nil && u.Host == base.Host && u.Path != base.Path && photoPage.MatchString(u.Path) {
				u.RawQuery = ""
				p.links = appendURL(p.links, base, u.String())
			}
		}
	}
	return p
}

// name is the site's own name, else the page title up to its first separator.
func (p page) name() string {
	if p.siteName != "" {
		return p.siteName
	}
	for _, sep := range []string{" | ", " – ", " — ", " - "} {
		if before, _, ok := strings.Cut(p.title, sep); ok {
			return strings.TrimSpace(before)
		}
	}
	return p.title
}

func resolve(base *url.URL, ref string) *url.URL {
	u, err := base.Parse(strings.TrimSpace(ref))
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return nil
	}
	u.Fragment = ""
	return u
}

func appendURL(list []string, base *url.URL, ref string) []string {
	if strings.TrimSpace(ref) == "" {
		return list
	}
	u := resolve(base, ref)
	if u == nil || strings.EqualFold(path.Ext(u.Path), ".svg") {
		return list
	}
	// Squarespace serves full-size originals unless asked for a width.
	if u.Hostname() == "images.squarespace-cdn.com" {
		u.RawQuery = "format=1000w"
	}
	s := u.String()
	for _, have := range list {
		if have == s {
			return list
		}
	}
	return append(list, s)
}

func attr(n *html.Node, key string) string {
	for _, a := range n.Attr {
		if a.Key == key {
			return a.Val
		}
	}
	return ""
}

func squash(s string) string { return strings.Join(strings.Fields(s), " ") }
