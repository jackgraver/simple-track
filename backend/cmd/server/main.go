package main

import (
	"context"
	"fmt"
	"log"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"be-simpletracker/internal/api/benchmark"
	"be-simpletracker/internal/core/auth"
	"be-simpletracker/internal/core/auth/accounts"
	diet "be-simpletracker/internal/core/diet"
	"be-simpletracker/internal/core/diet/grocery"
	"be-simpletracker/internal/core/diet/restaurants"
	"be-simpletracker/internal/core/diet/water"
	media "be-simpletracker/internal/core/media"
	money "be-simpletracker/internal/core/money"
	"be-simpletracker/internal/core/progress"
	"be-simpletracker/internal/core/share"
	"be-simpletracker/internal/core/timetrack"
	workout "be-simpletracker/internal/core/workout"
	"be-simpletracker/internal/core/workout/missed"
	"be-simpletracker/internal/core/workout/profile"
	"be-simpletracker/internal/core/workout/steps"
	"be-simpletracker/internal/core/workout/weight"
	"be-simpletracker/internal/database"
	"be-simpletracker/internal/e2e"
	"be-simpletracker/internal/env"
	"be-simpletracker/internal/events"
	"be-simpletracker/internal/features"
	"be-simpletracker/internal/logx"
	"be-simpletracker/internal/migrate"
	"be-simpletracker/internal/module"
	"be-simpletracker/migrations"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func main() {
	if err := env.Load(); err != nil {
		log.Fatal(err)
	}
	logx.Setup()
	if _, err := env.String("JWT_SECRET"); err != nil {
		fatal("config", err)
	}
	if err := auth.ValidateProductionConfig(); err != nil {
		fatal("config", err)
	}
	gin.SetMode(gin.ReleaseMode)
	router := gin.New()
	// One structured access-log line per request; first, so it times everything and sees every
	// response (see requestLogger).
	router.Use(requestLogger())
	router.Use(recovery())
	// Contexts derived from a *gin.Context (context.WithTimeout(c, ...)) still reach the
	// request context, so auth.UserID works on them.
	router.ContextWithFallback = true

	// First, so every response (including CORS preflights and 404s) gets it.
	router.Use(hardening(defaultBodyLimit, bodyLimits))
	router.Use(corsMiddleware(env.SliceOr("CORS_ORIGINS", ",", nil)))

	if !env.IsProduction() {
		router.Use(benchmark.Middleware(router))
	}

	trustedProxies := env.SliceOr("TRUSTED_PROXIES", ",", nil)
	if err := router.SetTrustedProxies(trustedProxies); err != nil {
		fatal("config: invalid TRUSTED_PROXIES", err)
	}
	if env.IsProduction() && len(trustedProxies) == 0 {
		slog.Warn("TRUSTED_PROXIES is empty; login protection will use the direct peer IP", "event", "config.trusted_proxies_empty")
	}
	db, err := database.ConnectApp()
	if err != nil {
		fatal("database", err)
	}
	if err := checkSchema(db); err != nil {
		fatal("database schema", err)
	}
	if err := checkRole(db); err != nil {
		if env.IsProduction() {
			fatal("database role", err)
		}
		slog.Warn("database role check failed", "event", "db.role_warning", "err", err)
	}

	// Test-only /__e2e endpoints; a no-op unless built with -tags e2e (e2e/README.md).
	e2e.Install(router, db)
	// After e2e.Install (its holds must not sit in an open transaction), before every route that
	// reaches the database.
	router.Use(database.Middleware(db))
	eventHub := events.NewEventHub()
	router.Use(events.Middleware(eventHub))
	CreateFeatures(db, router)
	// Last, after the schema check: see healthHandler.
	router.GET("/health", healthHandler(db))

	addr := env.StringOr("LISTEN_ADDR", "0.0.0.0:8080")
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go database.LogPoolStats(ctx, db, time.Minute)
	go progress.RunCloser(ctx, db, time.Duration(max(1, env.IntOr("PROGRESS_CLOSE_INTERVAL_MINUTES", int(progress.DefaultCloseInterval/time.Minute))))*time.Minute)
	// After the first signal, restore default handling so a second Ctrl-C/SIGTERM kills at once.
	go func() { <-ctx.Done(); stop() }()
	srv := newHTTPServer(addr, router)
	// Open event streams would otherwise hold up the drain until the grace period ends.
	srv.RegisterOnShutdown(eventHub.Close)
	if err := serve(ctx, srv, db); err != nil {
		fatal("server", err)
	}
}

// fatal logs err as a structured error and exits, like log.Fatal.
func fatal(msg string, err error) {
	slog.Error(msg, "event", "server.fatal", "err", err)
	os.Exit(1)
}

// checkRole: the server must not connect as a role that row-level security doesn't apply to.
func checkRole(db *gorm.DB) error {
	sqlDB, err := db.DB()
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	return database.CheckAppRole(ctx, sqlDB)
}

// checkSchema refuses to start against a database that is missing migrations
// this binary was built with. Migrations are applied separately by
// cmd/migrate (deploy step, or the `migrate` dev service).
func checkSchema(db *gorm.DB) error {
	sqlDB, err := db.DB()
	if err != nil {
		return err
	}
	m, err := migrate.New(sqlDB, migrations.FS, func(format string, args ...any) { slog.Info(fmt.Sprintf(format, args...), "event", "db.migrate") })
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	return m.Check(ctx)
}

func CreateFeatures(db *gorm.DB, router *gin.Engine) {
	accounts.RegisterRoutes(router, db)

	gate := func(key features.Key) gin.HandlerFunc { return auth.Gate(db, key) }
	module.Mount(router, gate,
		module.Module{Prefix: "/workout", Feature: features.Core, Register: workout.Register},
		module.Module{Prefix: "/tracking/weight", Feature: features.Core, Register: weight.Register},
		module.Module{Prefix: "/tracking/steps", Feature: features.Core, Register: steps.Register},
		module.Module{Prefix: "/tracking/profile", Feature: features.Core, Register: profile.Register},
		module.Module{Prefix: "/tracking/missed", Feature: features.Core, Register: missed.Register},
		module.Module{Prefix: "/diet", Feature: features.Diet, Register: diet.Register},
		module.Module{Prefix: "/tracking/water", Feature: features.Diet, Register: water.Register},
		module.Module{Prefix: "/tracking/grocery", Feature: features.Diet, Register: grocery.Register},
		module.Module{Prefix: "/diet/restaurants", Feature: features.Diet, Register: restaurants.Register},
		module.Module{Prefix: "/money", Feature: features.Finances, Register: money.Register},
		module.Module{Prefix: "/media", Feature: features.Media, Register: media.Register},
		module.Module{Prefix: "/progress", Feature: features.Progress, Register: progress.Register},
		module.Module{Prefix: "/time", Feature: features.Time, Register: timetrack.Register},
		module.Module{Prefix: "/sharing", Feature: features.Core, Register: share.Register},
		module.Module{Prefix: events.Route, Feature: features.Core, Register: events.Register},
	)
}
