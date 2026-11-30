package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestRecovery_logsPanicAndAnswers500(t *testing.T) {
	lines := capture(t)
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(requestLogger(), recovery())
	r.GET("/media/:id", func(c *gin.Context) { panic("boom") })

	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/media/42?q=private+search", nil))

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500", w.Code)
	}
	var body map[string]string
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil || body["error"] != "Internal server error" {
		t.Fatalf("body = %q", w.Body.String())
	}

	var panicLine map[string]any
	for _, l := range lines() {
		if l["event"] == "http.panic" {
			panicLine = l
		}
	}
	if panicLine == nil {
		t.Fatalf("no http.panic line in %v", lines())
	}
	if panicLine["level"] != "ERROR" || panicLine["route"] != "/media/:id" || panicLine["method"] != "GET" || panicLine["panic"] != "boom" {
		t.Errorf("unexpected line: %v", panicLine)
	}
	if id, _ := panicLine["request_id"].(string); id == "" || id != w.Header().Get("X-Request-Id") {
		t.Errorf("request_id = %v, header %q", panicLine["request_id"], w.Header().Get("X-Request-Id"))
	}
	if stack, _ := panicLine["stack"].(string); !strings.Contains(stack, "recovery_test.go") {
		t.Errorf("stack missing or lacks the panic site: %v", panicLine["stack"])
	}
	raw, _ := json.Marshal(lines())
	for _, leak := range []string{"private", "search", "/media/42"} {
		if strings.Contains(string(raw), leak) {
			t.Errorf("log contains %q:\n%s", leak, raw)
		}
	}
}

func TestRecovery_abortHandlerIsWarnWithoutStack(t *testing.T) {
	lines := capture(t)
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(requestLogger(), recovery())
	r.GET("/x", func(c *gin.Context) { panic(http.ErrAbortHandler) })
	r.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/x", nil))
	for _, l := range lines() {
		if l["event"] == "http.panic" {
			if l["level"] != "WARN" || l["stack"] != nil {
				t.Errorf("want warn without stack, got %v", l)
			}
			return
		}
	}
	t.Fatal("no http.panic line")
}
