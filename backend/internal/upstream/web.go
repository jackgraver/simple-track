package upstream

import (
	"context"
	"errors"
	"io"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"syscall"
	"time"
)

const (
	maxURLLen    = 2048
	maxRedirects = 5
	webTimeout   = 8 * time.Second
	// Some sites turn away anything that doesn't look like a browser or a link preview.
	webUserAgent = "Mozilla/5.0 (compatible; LinkPreview/1.0)"
)

// ErrBadURL: not an http(s) URL on the public internet.
var ErrBadURL = errors.New("not a public http(s) URL")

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

// ParseWebURL accepts absolute http(s) URLs without credentials, else returns ErrBadURL. Whether
// the host is public is only known once WebClient connects.
func ParseWebURL(raw string) (*url.URL, error) {
	u, err := url.Parse(raw)
	if err != nil || len(raw) > maxURLLen || (u.Scheme != "http" && u.Scheme != "https") || u.User != nil || u.Hostname() == "" {
		return nil, ErrBadURL
	}
	return u, nil
}

// WebClient fetches URLs a user typed. It refuses private networks and ports other than 80 and
// 443. Every call may go to a different host, so it has none of Client's per-provider parts (retry,
// breaker, rate limit): put ratelimit.PerUser on the routes that use it.
type WebClient struct {
	http *http.Client
}

// NewWebClient takes allowPrivate for tests, whose servers are on localhost.
func NewWebClient(allowPrivate bool) *WebClient {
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
	return &WebClient{http: &http.Client{
		Timeout: webTimeout,
		// No Proxy: a proxy would dial for us, past the address check.
		Transport: &http.Transport{
			DialContext:           dialer.DialContext,
			TLSHandshakeTimeout:   5 * time.Second,
			ResponseHeaderTimeout: webTimeout,
			MaxIdleConnsPerHost:   4,
			IdleConnTimeout:       30 * time.Second,
			ForceAttemptHTTP2:     true,
		},
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= maxRedirects {
				return errors.New("too many redirects")
			}
			_, err := ParseWebURL(req.URL.String())
			return err
		},
	}}
}

// Get returns the body and the URL it came from after redirects. It fails with ErrBadURL, or with
// ErrFailed for anything but a 200 of at most limit bytes.
func (c *WebClient) Get(ctx context.Context, rawURL, accept string, limit int64) ([]byte, *url.URL, error) {
	u, err := ParseWebURL(rawURL)
	if err != nil {
		return nil, nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return nil, nil, ErrBadURL
	}
	req.Header.Set("User-Agent", webUserAgent)
	req.Header.Set("Accept", accept)
	resp, err := c.http.Do(req)
	if err != nil {
		if errors.Is(err, ErrBadURL) {
			return nil, nil, ErrBadURL
		}
		return nil, nil, Errorf(ErrFailed, "%s", transportDetail(err))
	}
	defer resp.Body.Close()
	host := resp.Request.URL.Host
	if resp.StatusCode != http.StatusOK {
		return nil, nil, Errorf(ErrFailed, "%s returned %d", host, resp.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	if err != nil {
		return nil, nil, Errorf(ErrFailed, "reading from %s: %s", host, transportDetail(err))
	}
	if int64(len(body)) > limit {
		return nil, nil, Errorf(ErrFailed, "%s response is over %d bytes", host, limit)
	}
	return body, resp.Request.URL, nil
}
