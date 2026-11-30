// Package logx is the server's structured logging: slog setup, the per-request Event that
// collects one wide log line, and the context logger.
//
// Rules for what goes in a log line (docs/ARCHITECTURE.md, "Logging"): allowlist fields, never
// tokens, cookies, passwords, bodies, query strings or user data (workout/diet/money values),
// and log the matched route pattern, never the raw path.
package logx

import (
	"io"
	"log"
	"log/slog"
	"os"
	"strings"

	"be-simpletracker/internal/env"
)

// Setup installs the default slog logger and routes the stdlib log package through it, so
// log.Printf calls that haven't been migrated yet still come out structured.
//
// LOG_FORMAT is "json" or "text" (default json in production, text elsewhere); LOG_LEVEL is
// debug, info, warn or error (default info). LOG_DB_CALLS (always|never) overrides when the
// access-log line carries db_calls.
func Setup() {
	slog.SetDefault(New(os.Stderr, env.StringOr("LOG_FORMAT", ""), env.StringOr("LOG_LEVEL", ""), env.IsProduction()))
	setDBCallsMode(env.StringOr("LOG_DB_CALLS", ""))
	// The stdlib logger forwards at info level through the default handler.
	log.SetFlags(0)
	log.SetOutput(slog.NewLogLogger(slog.Default().Handler(), slog.LevelInfo).Writer())
}

// New builds a logger. format "" picks json when production, text otherwise.
func New(w io.Writer, format, level string, production bool) *slog.Logger {
	opts := &slog.HandlerOptions{Level: parseLevel(level)}
	format = strings.ToLower(strings.TrimSpace(format))
	if format == "" {
		format = "text"
		if production {
			format = "json"
		}
	}
	if format == "json" {
		return slog.New(slog.NewJSONHandler(w, opts))
	}
	return slog.New(slog.NewTextHandler(w, opts))
}

func parseLevel(s string) slog.Level {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "debug":
		return slog.LevelDebug
	case "warn", "warning":
		return slog.LevelWarn
	case "error":
		return slog.LevelError
	default:
		return slog.LevelInfo
	}
}
