package events

import (
	"bufio"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"be-simpletracker/internal/core/auth"

	"github.com/gin-gonic/gin"
)

const userID = 7

func streamServer(t *testing.T, h *EventHub, timeout time.Duration) *httptest.Server {
	t.Helper()
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(Middleware(h), func(c *gin.Context) {
		c.Request = c.Request.WithContext(auth.WithUser(c.Request.Context(), auth.User{ID: userID}))
	})
	Register(r.Group(Route))
	srv := httptest.NewUnstartedServer(r)
	srv.Config.ReadTimeout, srv.Config.WriteTimeout = timeout, timeout
	srv.Start()
	t.Cleanup(srv.Close)
	return srv
}

func open(t *testing.T, srv *httptest.Server) (*http.Response, *bufio.Scanner) {
	t.Helper()
	resp, err := http.Get(srv.URL + Route)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { resp.Body.Close() })
	return resp, bufio.NewScanner(resp.Body)
}

func nextData(sc *bufio.Scanner) string {
	for sc.Scan() {
		if data, ok := strings.CutPrefix(sc.Text(), "data: "); ok {
			return data
		}
	}
	return ""
}

func TestStream_outlivesServerTimeouts(t *testing.T) {
	const timeout = 100 * time.Millisecond
	h := NewEventHub()
	resp, sc := open(t, streamServer(t, h, timeout))
	if ct := resp.Header.Get("Content-Type"); resp.StatusCode != http.StatusOK || ct != "text/event-stream" {
		t.Fatalf("status %d, content type %q", resp.StatusCode, ct)
	}
	time.Sleep(3 * timeout)
	h.publish([]uint{userID + 1}, "not-mine")
	h.publish([]uint{userID}, "grocery")
	if got := nextData(sc); got != "grocery" {
		t.Fatalf("got %q (%v), want grocery", got, sc.Err())
	}
}

func TestStream_endsWhenEventHubCloses(t *testing.T) {
	h := NewEventHub()
	srv := streamServer(t, h, 0)
	_, sc := open(t, srv)
	h.Close()
	if got := nextData(sc); got != "" || sc.Err() != nil {
		t.Fatalf("got %q, %v; want a clean end", got, sc.Err())
	}
	if resp, _ := open(t, srv); resp.StatusCode != http.StatusServiceUnavailable {
		t.Fatalf("new stream after Close: %d, want 503", resp.StatusCode)
	}
}

func TestStream_forgetsDisconnectedClient(t *testing.T) {
	h := NewEventHub()
	resp, _ := open(t, streamServer(t, h, 0))
	resp.Body.Close()
	deadline := time.Now().Add(5 * time.Second)
	for {
		h.mu.Lock()
		n := len(h.streams)
		h.mu.Unlock()
		if n == 0 {
			return
		}
		if time.Now().After(deadline) {
			t.Fatal("stream still registered after the client left")
		}
		time.Sleep(5 * time.Millisecond)
	}
}

func TestEventHub_repeatsCollapseForSlowClient(t *testing.T) {
	h := NewEventHub()
	take, err := h.Subscribe(userID)
	if err != nil {
		t.Fatal(err)
	}
	for range 1000 {
		h.publish([]uint{userID}, "a")
		h.publish([]uint{userID}, "b")
	}
	if got := strings.Join(take(), ","); got != "a,b" {
		t.Fatalf("pending %q, want a,b", got)
	}
}

func TestEventHub_limitsStreamsPerUser(t *testing.T) {
	h := NewEventHub()
	for range maxStreamsPerUser {
		if _, err := h.Subscribe(userID); err != nil {
			t.Fatal(err)
		}
	}
	if resp, _ := open(t, streamServer(t, h, 0)); resp.StatusCode != http.StatusTooManyRequests {
		t.Fatalf("status %d, want 429", resp.StatusCode)
	}
}
