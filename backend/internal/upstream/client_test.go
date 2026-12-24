package upstream

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

type reply struct {
	status     int
	retryAfter string
	body       string
}

// serve answers with replies in order, then keeps repeating the last one.
func serve(t *testing.T, replies ...reply) (url string, calls *atomic.Int32) {
	t.Helper()
	calls = new(atomic.Int32)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		r := replies[min(int(calls.Add(1)), len(replies))-1]
		if r.retryAfter != "" {
			w.Header().Set("Retry-After", r.retryAfter)
		}
		w.WriteHeader(r.status)
		io.WriteString(w, r.body)
	}))
	t.Cleanup(srv.Close)
	return srv.URL, calls
}

var ok = reply{status: 200, body: `{"name":"x"}`}

func testClient(url string, change ...func(*Config)) (*Client, *fakeClock) {
	clock := newFakeClock()
	cfg := Config{Name: "test", BaseURL: url, Clock: clock, Random: func() float64 { return 0.5 }}
	for _, f := range change {
		f(&cfg)
	}
	return New(cfg), clock
}

func get(c *Client) error {
	var out struct{ Name string }
	err := c.Get(context.Background(), "/x", nil, &out)
	if err == nil && out.Name != "x" {
		return errors.New("response not decoded")
	}
	return err
}

func TestBackoffDoublesUpToTheCap(t *testing.T) {
	p := RetryPolicy{Base: 100 * time.Millisecond, Cap: 500 * time.Millisecond}
	almostOne := func() float64 { return 0.999999 }
	for retry, want := range []time.Duration{100, 200, 400, 500, 500} {
		want *= time.Millisecond
		if got := p.backoff(retry, almostOne); got >= want || got < want-time.Millisecond {
			t.Errorf("backoff(%d) = %v, want just under %v", retry, got, want)
		}
		if got := p.backoff(retry, func() float64 { return 0 }); got != 0 {
			t.Errorf("backoff(%d) = %v at the low end, want 0", retry, got)
		}
	}
	if got := p.backoff(1000, almostOne); got <= 0 || got >= p.Cap {
		t.Errorf("backoff(1000) = %v", got)
	}
}

func TestRetries(t *testing.T) {
	for _, tc := range []struct {
		name      string
		replies   []reply
		wantErr   error
		wantCalls int32
		wantSlept []time.Duration
	}{
		{"none needed", []reply{ok}, nil, 1, nil},
		{"503 then ok", []reply{{status: 503}, ok}, nil, 2, []time.Duration{100 * time.Millisecond}},
		{"gives up", []reply{{status: 502}}, ErrFailed, 3, []time.Duration{100 * time.Millisecond, 200 * time.Millisecond}},
		{"500 is not retried", []reply{{status: 500}, ok}, ErrFailed, 1, nil},
		{"404 is not retried", []reply{{status: 404}, ok}, ErrNotFound, 1, nil},
		{"401 is not retried", []reply{{status: 401}, ok}, ErrNotConfigured, 1, nil},
		{"bad JSON is not retried", []reply{{status: 200, body: "<html>"}, ok}, ErrFailed, 1, nil},
		{"429 with a short wait", []reply{{status: 429, retryAfter: "1"}, ok}, nil, 2, []time.Duration{time.Second}},
		{"429 with a long wait", []reply{{status: 429, retryAfter: "30"}, ok}, ErrThrottled, 1, nil},
		{"429 without a wait", []reply{{status: 429}, ok}, ErrThrottled, 1, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			url, calls := serve(t, tc.replies...)
			c, clock := testClient(url)
			if err := get(c); !errors.Is(err, tc.wantErr) {
				t.Errorf("err = %v, want %v", err, tc.wantErr)
			}
			if calls.Load() != tc.wantCalls {
				t.Errorf("%d calls, want %d", calls.Load(), tc.wantCalls)
			}
			if !slices.Equal(clock.slept, tc.wantSlept) {
				t.Errorf("slept %v, want %v", clock.slept, tc.wantSlept)
			}
		})
	}
}

func TestRetryStopsAtTheDeadline(t *testing.T) {
	url, calls := serve(t, reply{status: 503})
	c, _ := testClient(url, func(cfg *Config) {
		cfg.Retry = RetryPolicy{Max: 5, Base: time.Hour, Cap: time.Hour}
	})
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	if err := c.Get(ctx, "/x", nil, &struct{}{}); !errors.Is(err, ErrFailed) || calls.Load() != 1 {
		t.Fatalf("err = %v after %d calls, want ErrFailed after 1", err, calls.Load())
	}
}

func TestOpenCircuitStopsAskingUntilTheCooldown(t *testing.T) {
	replies := slices.Repeat([]reply{{status: 500}}, 5)
	url, calls := serve(t, append(replies, ok)...)
	c, clock := testClient(url)
	for range 5 {
		if err := get(c); errors.Is(err, ErrOpen) {
			t.Fatal("opened too early")
		}
	}
	if err := get(c); !errors.Is(err, ErrOpen) || !errors.Is(err, ErrFailed) || calls.Load() != 5 {
		t.Fatalf("err = %v after %d calls, want ErrOpen after 5", err, calls.Load())
	}
	clock.Advance(30 * time.Second)
	if err := get(c); err != nil {
		t.Fatalf("probe failed: %v", err)
	}
}

func TestCallerHangingUpIsNotTheProvidersFault(t *testing.T) {
	url, _ := serve(t, ok)
	c, _ := testClient(url)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	for range 10 {
		if err := c.Get(ctx, "/x", nil, &struct{}{}); !errors.Is(err, ErrFailed) || errors.Is(err, ErrOpen) {
			t.Fatalf("err = %v", err)
		}
	}
	if err := get(c); err != nil {
		t.Fatal(err)
	}
}

func TestOwnRateLimit(t *testing.T) {
	url, calls := serve(t, ok)
	c, clock := testClient(url, func(cfg *Config) { cfg.Rate, cfg.Burst, cfg.MaxWait = 2, 2, 600*time.Millisecond })
	for range 3 { // the third waits half a second for its turn
		if err := get(c); err != nil {
			t.Fatal(err)
		}
	}
	if len(clock.slept) != 1 || clock.slept[0] != 500*time.Millisecond {
		t.Fatalf("slept %v, want one 500ms", clock.slept)
	}
	c.cfg.MaxWait = 100 * time.Millisecond
	if err := get(c); !errors.Is(err, ErrThrottled) || calls.Load() != 3 {
		t.Fatalf("err = %v after %d calls, want ErrThrottled after 3", err, calls.Load())
	}
	clock.Advance(500 * time.Millisecond) // the refused call must not have used this turn
	if err := get(c); err != nil {
		t.Fatal(err)
	}
}

func TestThrottledProviderIsLeftAlone(t *testing.T) {
	url, calls := serve(t, reply{status: 403}, ok)
	c, clock := testClient(url, func(cfg *Config) { cfg.ThrottleStatus = []int{403} })
	for range 10 { // more than enough to open the circuit, if these counted
		if err := get(c); !errors.Is(err, ErrThrottled) || errors.Is(err, ErrOpen) {
			t.Fatalf("err = %v, want ErrThrottled", err)
		}
	}
	if calls.Load() != 1 {
		t.Fatalf("%d calls while throttled, want 1", calls.Load())
	}
	clock.Advance(defaultThrottle)
	if err := get(c); err != nil {
		t.Fatal(err)
	}
}

func TestParseRetryAfter(t *testing.T) {
	now := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
	for v, want := range map[string]time.Duration{
		"7":                             7 * time.Second,
		"99999999999":                   maxThrottle,
		"Thu, 01 Jan 2026 12:00:20 GMT": 20 * time.Second,
		"Thu, 01 Jan 2026 11:00:00 GMT": 0,
	} {
		if got, ok := parseRetryAfter(v, now); !ok || got != want {
			t.Errorf("parseRetryAfter(%q) = %v, %v; want %v", v, got, ok, want)
		}
	}
	for _, v := range []string{"", "soon", "-1"} {
		if _, ok := parseRetryAfter(v, now); ok {
			t.Errorf("parseRetryAfter(%q) accepted", v)
		}
	}
}

func TestBodyCap(t *testing.T) {
	url, _ := serve(t, reply{status: 200, body: `{"name":"` + strings.Repeat("x", maxBody) + `"}`})
	c, _ := testClient(url)
	if err := get(c); !errors.Is(err, ErrFailed) || !strings.Contains(Detail(err), "over") {
		t.Fatalf("err = %s", Detail(err))
	}
}

func TestErrorsNeverCarryTheKeyOrTheBody(t *testing.T) {
	auth := func(cfg *Config) {
		cfg.Auth = func(r *http.Request) {
			q := r.URL.Query()
			q.Set("api_key", "secretkey123")
			r.URL.RawQuery = q.Encode()
		}
	}
	down := httptest.NewServer(nil)
	down.Close()
	failing, _ := serve(t, reply{status: 500, body: "secret upstream body"})
	for _, url := range []string{down.URL, failing} {
		c, _ := testClient(url, auth)
		err := c.Post(context.Background(), "/x", map[string]string{"query": "q"}, &struct{}{})
		if !errors.Is(err, ErrFailed) {
			t.Fatalf("err = %v, want ErrFailed", err)
		}
		for _, s := range []string{err.Error(), Detail(err)} {
			if strings.Contains(s, "secret") || strings.Contains(s, "api_key") {
				t.Errorf("leaks: %s", s)
			}
		}
	}
}

func TestRedact(t *testing.T) {
	out := redact(`Get "https://x/3/search?api_key=abc&query=q&token=t2": boom`)
	if strings.Contains(out, "abc") || strings.Contains(out, "t2") || !strings.Contains(out, "query=q") {
		t.Errorf("bad redaction: %s", out)
	}
}
