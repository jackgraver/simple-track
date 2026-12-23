// Package upstream is how the server calls other servers.
//
// Client talks to one third-party JSON API (media lookup, food data) and adds what every such call
// needs: a timeout, a rate limit, retries, a circuit breaker, a body cap, and errors that never
// carry the API key. Cache sits in front of it, at the caller's level. It is for fixed, trusted
// hosts only: WebClient is the one for URLs a user typed.
package upstream

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"golang.org/x/time/rate"
)

const (
	userAgent = "simple-track/1.0"
	maxBody   = 5 << 20
	// A provider that throttles us without saying for how long, and the longest we believe one.
	defaultThrottle = 10 * time.Second
	maxThrottle     = 5 * time.Minute
)

// Config describes one provider. Zero values get the defaults in New, except Rate.
type Config struct {
	Name    string // for error details
	BaseURL string
	// Auth adds the credentials to each request; nil for a public API.
	Auth func(*http.Request)
	// Timeout is per attempt.
	Timeout time.Duration
	// Rate and Burst are the provider's documented limit; a zero Rate means none. A call waits up
	// to MaxWait for its turn, then fails with ErrThrottled.
	Rate    rate.Limit
	Burst   int
	MaxWait time.Duration
	// ThrottleStatus are statuses that mean "too many requests" besides 429.
	ThrottleStatus []int
	Retry          RetryPolicy
	Breaker        BreakerConfig

	Clock  Clock          // nil means the real clock
	Random func() float64 // in [0, 1), for the backoff jitter
}

type Client struct {
	cfg     Config
	http    *http.Client
	limiter *rate.Limiter
	breaker *breaker

	mu           sync.Mutex
	blockedUntil time.Time // the provider asked us to stop until then
}

func New(cfg Config) *Client {
	cfg.BaseURL = strings.TrimRight(cfg.BaseURL, "/")
	setDefault(&cfg.Timeout, 10*time.Second)
	setDefault(&cfg.MaxWait, time.Second)
	setDefault(&cfg.Retry, RetryPolicy{Max: 2, Base: 200 * time.Millisecond, Cap: 2 * time.Second})
	setDefault(&cfg.Breaker, BreakerConfig{Failures: 5, Window: time.Minute, Cooldown: 30 * time.Second})
	if cfg.Clock == nil {
		cfg.Clock = realClock{}
	}
	if cfg.Random == nil {
		cfg.Random = defaultRandom
	}
	if cfg.Rate == 0 {
		cfg.Rate = rate.Inf
	}
	return &Client{
		cfg:     cfg,
		http:    &http.Client{Timeout: cfg.Timeout},
		limiter: rate.NewLimiter(cfg.Rate, max(cfg.Burst, 1)),
		breaker: newBreaker(cfg.Breaker, cfg.Clock),
	}
}

func setDefault[T comparable](v *T, fallback T) {
	var zero T
	if *v == zero {
		*v = fallback
	}
}

// Get requests BaseURL+path and decodes the JSON response into out.
func (c *Client) Get(ctx context.Context, path string, params url.Values, out any) error {
	if len(params) > 0 {
		path += "?" + params.Encode()
	}
	return c.do(ctx, http.MethodGet, path, nil, out)
}

// Post sends body as JSON. It is retried like Get, so only for reads (GraphQL, search bodies).
func (c *Client) Post(ctx context.Context, path string, body, out any) error {
	raw, err := json.Marshal(body)
	if err != nil {
		return err
	}
	return c.do(ctx, http.MethodPost, path, raw, out)
}

// Reset forgets failures and throttling (the e2e suite, between tests).
func (c *Client) Reset() {
	c.breaker.reset()
	c.mu.Lock()
	defer c.mu.Unlock()
	c.blockedUntil = time.Time{}
	c.limiter = rate.NewLimiter(c.cfg.Rate, max(c.cfg.Burst, 1))
}

// do is one call: however many attempts it takes, the breaker counts it once.
func (c *Client) do(ctx context.Context, method, path string, body []byte, out any) error {
	done, ok := c.breaker.allow()
	if !ok {
		return Errorf(ErrOpen, "%s keeps failing, not asking for now", c.cfg.Name)
	}
	result := ignored // also when out's decoder panics
	defer func() { done(result) }()
	for retry := 0; ; retry++ {
		if err := c.waitTurn(ctx); err != nil {
			return err
		}
		a := c.attempt(ctx, method, path, body, out)
		result = a.outcome
		if a.err == nil || !a.retryable || retry >= c.cfg.Retry.Max {
			return a.err
		}
		wait := max(a.retryAfter, c.cfg.Retry.backoff(retry, c.cfg.Random))
		if wait > c.cfg.Retry.Cap || !c.fits(ctx, wait) {
			return a.err
		}
		if err := c.cfg.Clock.Sleep(ctx, wait); err != nil {
			return a.err
		}
	}
}

// fits reports whether ctx is still alive after waiting d.
func (c *Client) fits(ctx context.Context, d time.Duration) bool {
	deadline, ok := ctx.Deadline()
	return ctx.Err() == nil && (!ok || c.cfg.Clock.Now().Add(d).Before(deadline))
}

// waitTurn waits for the rate limiter, unless that takes too long or the provider throttled us.
func (c *Client) waitTurn(ctx context.Context) error {
	now := c.cfg.Clock.Now()
	c.mu.Lock()
	blocked, limiter := c.blockedUntil.Sub(now), c.limiter
	c.mu.Unlock()
	if blocked > 0 {
		return Errorf(ErrThrottled, "%s asked us to wait %s more", c.cfg.Name, blocked.Round(time.Second))
	}
	r := limiter.ReserveN(now, 1)
	wait := r.DelayFrom(now)
	if wait == 0 {
		return nil
	}
	if wait > c.cfg.MaxWait || !c.fits(ctx, wait) {
		r.CancelAt(now)
		return Errorf(ErrThrottled, "over our own rate limit for %s", c.cfg.Name)
	}
	if err := c.cfg.Clock.Sleep(ctx, wait); err != nil {
		r.CancelAt(c.cfg.Clock.Now())
		return Errorf(ErrFailed, "waiting to call %s: %v", c.cfg.Name, err)
	}
	return nil
}

type attemptResult struct {
	err        error
	outcome    outcome
	retryable  bool
	retryAfter time.Duration
}

func (c *Client) attempt(ctx context.Context, method, path string, body []byte, out any) attemptResult {
	req, err := http.NewRequestWithContext(ctx, method, c.cfg.BaseURL+path, bytes.NewReader(body))
	if err != nil {
		return attemptResult{err: Errorf(ErrFailed, "building the %s request: %s", c.cfg.Name, transportDetail(err)), outcome: ignored}
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", userAgent)
	if method == http.MethodPost {
		req.Header.Set("Content-Type", "application/json")
	}
	if c.cfg.Auth != nil {
		c.cfg.Auth(req)
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return transportFailure(ctx, transportDetail(err))
	}
	defer resp.Body.Close()

	status := resp.StatusCode
	switch {
	case status == http.StatusTooManyRequests || slices.Contains(c.cfg.ThrottleStatus, status):
		return c.throttled(resp)
	case status == http.StatusNotFound:
		return attemptResult{err: ErrNotFound}
	case status == http.StatusUnauthorized:
		return attemptResult{err: Errorf(ErrNotConfigured, "credentials rejected by %s", c.cfg.Name)}
	case status >= 500:
		return attemptResult{
			err:       Errorf(ErrFailed, "%s returned %d", c.cfg.Name, status),
			outcome:   failed,
			retryable: status == http.StatusBadGateway || status == http.StatusServiceUnavailable || status == http.StatusGatewayTimeout,
		}
	case status >= 300:
		return attemptResult{err: Errorf(ErrFailed, "%s returned %d", c.cfg.Name, status)}
	}
	raw, err := io.ReadAll(io.LimitReader(resp.Body, maxBody+1))
	if err != nil {
		return transportFailure(ctx, "reading the "+c.cfg.Name+" response: "+transportDetail(err))
	}
	if len(raw) > maxBody {
		return attemptResult{err: Errorf(ErrFailed, "%s response is over %d bytes", c.cfg.Name, maxBody)}
	}
	if err := json.Unmarshal(raw, out); err != nil {
		return attemptResult{err: Errorf(ErrFailed, "decoding the %s response: %v", c.cfg.Name, err), outcome: failed}
	}
	return attemptResult{}
}

// transportFailure is a request that got no full response. It counts against the provider unless
// our caller hung up; a deadline that ran out does count, that is what slow looks like.
func transportFailure(ctx context.Context, detail string) attemptResult {
	r := attemptResult{err: Errorf(ErrFailed, "%s", detail), outcome: failed, retryable: true}
	if errors.Is(ctx.Err(), context.Canceled) {
		r.outcome, r.retryable = ignored, false
	}
	return r
}

// throttled blocks further calls for as long as the provider asked. The provider is up, so the
// breaker doesn't count it. Only a wait it stated itself is retried.
func (c *Client) throttled(resp *http.Response) attemptResult {
	now := c.cfg.Clock.Now()
	after, stated := parseRetryAfter(resp.Header.Get("Retry-After"), now)
	if !stated {
		after = defaultThrottle
	}
	after = min(after, maxThrottle)
	c.mu.Lock()
	if until := now.Add(after); until.After(c.blockedUntil) {
		c.blockedUntil = until
	}
	c.mu.Unlock()
	return attemptResult{
		err:        Errorf(ErrThrottled, "%s returned %d", c.cfg.Name, resp.StatusCode),
		outcome:    ignored,
		retryable:  stated,
		retryAfter: after,
	}
}

// parseRetryAfter reads both forms of the header: seconds and an HTTP date.
func parseRetryAfter(v string, now time.Time) (time.Duration, bool) {
	if secs, err := strconv.Atoi(strings.TrimSpace(v)); err == nil && secs >= 0 {
		return time.Duration(min(secs, int(maxThrottle/time.Second))) * time.Second, true
	}
	if at, err := http.ParseTime(v); err == nil {
		return max(at.Sub(now), 0), true
	}
	return 0, false
}
