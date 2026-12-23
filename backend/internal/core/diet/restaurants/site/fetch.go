// Package site reads a restaurant's website for its name and images. The URLs come from users, so
// every connection is checked against private networks after DNS resolves (docs/ARCHITECTURE.md).
package site

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"strings"
	"syscall"
	"time"
)

const (
	maxURLLen    = 2048
	maxRedirects = 5
	fetchTimeout = 8 * time.Second
	maxPageBytes = 4 << 20
	maxImgBytes  = 12 << 20
)

var (
	ErrBadURL  = errors.New("not a public http(s) URL")
	ErrNoFetch = errors.New("couldn't fetch the URL")
)

// Networks netip's own predicates don't cover: carrier NAT, protocol assignments, benchmarking,
// reserved, and the IPv6 ranges that embed an IPv4 address.
var blockedNets = []netip.Prefix{
	netip.MustParsePrefix("0.0.0.0/8"),
	netip.MustParsePrefix("100.64.0.0/10"),
	netip.MustParsePrefix("192.0.0.0/24"),
	netip.MustParsePrefix("198.18.0.0/15"),
	netip.MustParsePrefix("240.0.0.0/4"),
	netip.MustParsePrefix("64:ff9b::/96"),
	netip.MustParsePrefix("64:ff9b:1::/48"),
	netip.MustParsePrefix("2001::/32"),
	netip.MustParsePrefix("2002::/16"),
}

func publicAddr(ip netip.Addr) bool {
	ip = ip.Unmap()
	if !ip.IsGlobalUnicast() || ip.IsPrivate() {
		return false
	}
	for _, n := range blockedNets {
		if n.Contains(ip) {
			return false
		}
	}
	return true
}

// Normalize turns what someone typed ("classclown.ca") into a URL, or returns ErrBadURL.
func Normalize(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	if raw != "" && !strings.Contains(raw, "://") {
		raw = "https://" + raw
	}
	u, err := parse(raw)
	if err != nil {
		return "", err
	}
	return u.String(), nil
}

func parse(raw string) (*url.URL, error) {
	u, err := url.Parse(raw)
	if err != nil || len(raw) > maxURLLen || (u.Scheme != "http" && u.Scheme != "https") || u.User != nil || u.Hostname() == "" {
		return nil, ErrBadURL
	}
	return u, nil
}

type Client struct {
	http *http.Client
	// decoding bounds how many images are held uncompressed at once.
	decoding chan struct{}
}

func New() *Client { return newClient(allowPrivate) }

func newClient(allowPrivate bool) *Client {
	dialer := &net.Dialer{Timeout: 5 * time.Second}
	if !allowPrivate {
		// Control sees the resolved address of each attempt, so DNS can't answer differently
		// between a check and the connection, and redirects are covered too.
		dialer.Control = func(_, address string, _ syscall.RawConn) error {
			ap, err := netip.ParseAddrPort(address)
			if err != nil || !publicAddr(ap.Addr()) || (ap.Port() != 80 && ap.Port() != 443) {
				return ErrBadURL
			}
			return nil
		}
	}
	return &Client{
		decoding: make(chan struct{}, 2),
		http: &http.Client{
			Timeout: fetchTimeout,
			// No Proxy: a proxy would dial for us, past the address check.
			Transport: &http.Transport{
				DialContext:           dialer.DialContext,
				TLSHandshakeTimeout:   5 * time.Second,
				ResponseHeaderTimeout: fetchTimeout,
				MaxIdleConnsPerHost:   4,
				IdleConnTimeout:       30 * time.Second,
				ForceAttemptHTTP2:     true,
			},
			CheckRedirect: func(req *http.Request, via []*http.Request) error {
				if len(via) >= maxRedirects {
					return ErrNoFetch
				}
				_, err := parse(req.URL.String())
				return err
			},
		},
	}
}

// get returns the body and the URL it came from after redirects. A body over limit is an error.
func (c *Client) get(ctx context.Context, rawURL, accept string, limit int64) ([]byte, *url.URL, error) {
	u, err := parse(rawURL)
	if err != nil {
		return nil, nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return nil, nil, ErrBadURL
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (compatible; LinkPreview/1.0)")
	req.Header.Set("Accept", accept)
	res, err := c.http.Do(req)
	if err != nil {
		if errors.Is(err, ErrBadURL) {
			return nil, nil, ErrBadURL
		}
		return nil, nil, fmt.Errorf("%w: %w", ErrNoFetch, err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return nil, nil, fmt.Errorf("%w: status %d", ErrNoFetch, res.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(res.Body, limit+1))
	if err != nil {
		return nil, nil, fmt.Errorf("%w: %w", ErrNoFetch, err)
	}
	if int64(len(body)) > limit {
		return nil, nil, fmt.Errorf("%w: larger than %d bytes", ErrNoFetch, limit)
	}
	return body, res.Request.URL, nil
}
