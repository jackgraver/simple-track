package main

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"be-simpletracker/internal/logx"

	"github.com/gin-gonic/gin"
)

// capture swaps the default logger for a JSON one and returns the lines it wrote.
func capture(t *testing.T) func() []map[string]any {
	t.Helper()
	var buf bytes.Buffer
	old := slog.Default()
	slog.SetDefault(slog.New(slog.NewJSONHandler(&buf, nil)))
	t.Cleanup(func() { slog.SetDefault(old) })
	return func() []map[string]any {
		var out []map[string]any
		for _, line := range strings.Split(strings.TrimSpace(buf.String()), "\n") {
			if line == "" {
				continue
			}
			m := map[string]any{}
			if err := json.Unmarshal([]byte(line), &m); err != nil {
				t.Fatalf("log line is not JSON: %q", line)
			}
			out = append(out, m)
		}
		return out
	}
}

func newRouter() *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(requestLogger())
	return r
}

func TestRequestLogger_logsRoutePatternNotPathOrQuery(t *testing.T) {
	lines := capture(t)
	r := newRouter()
	r.GET("/media/:id", func(c *gin.Context) { c.Status(http.StatusOK) })
	for _, path := range []string{"/media/42?q=private+search", "/setup/secret-token"} {
		r.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, path, nil))
	}
	raw, _ := json.Marshal(lines())
	for _, leak := range []string{"private", "search", "/media/42", "secret-token"} {
		if strings.Contains(string(raw), leak) {
			t.Errorf("log contains %q:\n%s", leak, raw)
		}
	}
	got := lines()
	if len(got) != 2 || got[0]["route"] != "/media/:id" || got[1]["route"] != "(no route)" {
		t.Errorf("want the route pattern then the no-route marker, got %v", got)
	}
}

func TestRequestLogger_userAndRequestID(t *testing.T) {
	lines := capture(t)
	r := newRouter()
	r.GET("/me", func(c *gin.Context) {
		logx.EventFrom(c).SetUser(7, "alice", false) // what AuthMiddleware does
		logx.EventFrom(c).Step("greeted")
		c.Status(http.StatusOK)
	})
	r.GET("/open", func(c *gin.Context) { c.Status(http.StatusUnauthorized) })

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/me", nil)
	req.Header.Set("X-Request-Id", "client-chosen") // never trusted
	r.ServeHTTP(w, req)
	r.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/open", nil))

	got := lines()
	if len(got) != 2 {
		t.Fatalf("want 2 lines, got %v", got)
	}
	me := got[0]
	if me["username"] != "alice" || me["user_id"] != float64(7) || me["level"] != "INFO" || me["event"] != "http.request" {
		t.Errorf("authenticated line lacks the user: %v", me)
	}
	id, _ := me["request_id"].(string)
	if id == "" || id == "client-chosen" || w.Header().Get("X-Request-Id") != id {
		t.Errorf("request id %q should be generated and echoed, header %q", id, w.Header().Get("X-Request-Id"))
	}
	if steps, _ := me["steps"].([]any); len(steps) != 1 || steps[0] != "greeted" {
		t.Errorf("steps missing: %v", me["steps"])
	}
	if _, has := got[1]["user_id"]; has || got[1]["level"] != "WARN" {
		t.Errorf("unauthenticated 401 should have no user and warn level: %v", got[1])
	}
}

func TestRequestLogger_healthSkippedUnlessFailing(t *testing.T) {
	lines := capture(t)
	r := newRouter()
	r.GET("/health", func(c *gin.Context) {
		if c.Query("fail") != "" {
			c.Status(http.StatusServiceUnavailable)
			return
		}
		c.Status(http.StatusOK)
	})
	r.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/health", nil))
	if got := lines(); len(got) != 0 {
		t.Errorf("healthy probe should not log, got %v", got)
	}
	r.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/health?fail=1", nil))
	if got := lines(); len(got) != 1 || got[0]["level"] != "ERROR" {
		t.Errorf("failing probe should log at error, got %v", got)
	}
}
