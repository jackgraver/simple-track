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

	// The logged stack includes file paths, so the markers must not be words a checkout path could contain.
	const idMarker, queryMarker = "leaked-id-7f3a9c", "leaked-query-7f3a9c"
	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/media/"+idMarker+"?q="+queryMarker, nil))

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
	for _, leak := range []string{idMarker, queryMarker} {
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
	var panicLine, reqLine map[string]any
	for _, l := range lines() {
		switch l["event"] {
		case "http.panic":
			panicLine = l
		case "http.request":
			reqLine = l
		}
	}
	if panicLine == nil || panicLine["level"] != "WARN" || panicLine["stack"] != nil {
		t.Errorf("want a warn http.panic line without stack, got %v", panicLine)
	}
	// The access line must not read as a success.
	if reqLine == nil || reqLine["status"] != float64(499) || reqLine["level"] != "WARN" {
		t.Errorf("want status 499 at warn on the access line, got %v", reqLine)
	}
}
