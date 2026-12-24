package apierr

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"be-simpletracker/internal/logx"

	"github.com/gin-gonic/gin"
)

func serveInternal(t *testing.T, ctx context.Context, err error) (*httptest.ResponseRecorder, string) {
	t.Helper()
	var buf bytes.Buffer
	old := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&buf, nil)))
	t.Cleanup(func() { slog.SetDefault(old) })
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.GET("/x", func(c *gin.Context) { Internal(c, err) })
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/x", nil).WithContext(ctx))
	return rec, buf.String()
}

func TestInternal_logsAnErrorAndAnswers500(t *testing.T) {
	rec, log := serveInternal(t, context.Background(), errors.New("boom"))
	if rec.Code != http.StatusInternalServerError || !strings.Contains(log, "level=ERROR") {
		t.Fatalf("status %d log %q: want 500 and an ERROR", rec.Code, log)
	}
}

func TestInternal_clientGoneIsNotAServerError(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	rec, log := serveInternal(t, ctx, context.Canceled)
	if rec.Code != logx.StatusClientClosed {
		t.Fatalf("status %d, want %d", rec.Code, logx.StatusClientClosed)
	}
	if strings.Contains(log, "level=ERROR") || !strings.Contains(log, "http.client_gone") {
		t.Fatalf("want an info client_gone line, no ERROR: %q", log)
	}
}
