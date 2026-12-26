// Package site reads a restaurant's website for its name and images. The URLs come from users, so
// everything is fetched through upstream.WebClient.
package site

import (
	"strings"

	"be-simpletracker/internal/upstream"
)

const (
	maxPageBytes = 4 << 20
	maxImgBytes  = 12 << 20
)

type Client struct {
	web *upstream.WebClient
	// decoding bounds how many images are held uncompressed at once.
	decoding chan struct{}
}

func New() *Client { return newClient(allowPrivate) }

func newClient(allowPrivate bool) *Client {
	return &Client{web: upstream.NewWebClient(allowPrivate), decoding: make(chan struct{}, 2)}
}

// Normalize turns what someone typed ("classclown.ca") into a URL, or returns upstream.ErrBadURL.
func Normalize(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	if raw != "" && !strings.Contains(raw, "://") {
		raw = "https://" + raw
	}
	u, err := upstream.ParseWebURL(raw)
	if err != nil {
		return "", err
	}
	return u.String(), nil
}
