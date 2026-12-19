package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"sync/atomic"
	"time"

	"gorm.io/gorm"
)

// HTTP server timeouts. Requests are small JSON calls; the slowest handlers are the media lookups
// (10 s outbound client timeout) and queries bounded by the app role's 15 s statement_timeout,
// so writeTimeout leaves room for both.
const (
	readHeaderTimeout = 5 * time.Second   // slow-loris guard: headers must arrive promptly
	readTimeout       = 30 * time.Second  // whole request incl. body (imports are small CSVs)
	writeTimeout      = 45 * time.Second  // handler + response
	idleTimeout       = 120 * time.Second // keep-alive between requests
	// shutdownTimeout is the whole stop after SIGTERM: the drain delay plus the time in-flight
	// requests get to finish. Keep it under the container's stop grace period
	// (stop_grace_period in deploy/docker-compose.vps.yml, 30 s), after which Docker sends SIGKILL.
	shutdownTimeout = 25 * time.Second
	// minShutdownGrace is what in-flight requests keep however long the drain delay is.
	minShutdownGrace = 10 * time.Second
)

// shutdownPlan is how serve stops once ctx ends. It first sets draining for drain: /health fails
// so load balancers take the node out of rotation, while requests still arriving are served.
// Then it stops accepting connections and gives in-flight requests up to grace.
type shutdownPlan struct {
	draining *atomic.Bool
	drain    time.Duration
	grace    time.Duration
}

// shutdownPlanFor splits shutdownTimeout into a drain delay (SHUTDOWN_DRAIN_SEC, set it above the
// load balancer's health-check interval when there are several nodes) and the grace for
// in-flight requests.
func shutdownPlanFor(draining *atomic.Bool, drain time.Duration) (shutdownPlan, error) {
	if drain < 0 || drain > shutdownTimeout-minShutdownGrace {
		return shutdownPlan{}, fmt.Errorf("SHUTDOWN_DRAIN_SEC must be between 0 and %d", int((shutdownTimeout-minShutdownGrace)/time.Second))
	}
	return shutdownPlan{draining: draining, drain: drain, grace: shutdownTimeout - drain}, nil
}

func newHTTPServer(addr string, h http.Handler) *http.Server {
	return &http.Server{
		Addr:              addr,
		Handler:           h,
		ReadHeaderTimeout: readHeaderTimeout,
		ReadTimeout:       readTimeout,
		WriteTimeout:      writeTimeout,
		IdleTimeout:       idleTimeout,
	}
}

// serve listens on srv.Addr until ctx is cancelled (SIGTERM/SIGINT), then stops as plan says
// and closes the database pool. A deploy therefore drains requests instead of cutting them off
// mid-transaction.
func serve(ctx context.Context, srv *http.Server, db *gorm.DB, plan shutdownPlan) error {
	ln, err := net.Listen("tcp", srv.Addr)
	if err != nil {
		return err
	}
	slog.Info("server listening", "event", "server.listening", "addr", ln.Addr().String())
	return serveListener(ctx, srv, ln, db, plan)
}

func serveListener(ctx context.Context, srv *http.Server, ln net.Listener, db *gorm.DB, plan shutdownPlan) error {
	errc := make(chan error, 1)
	go func() { errc <- srv.Serve(ln) }()

	select {
	case err := <-errc:
		// Serve only returns early on a listener failure.
		closeDB(db)
		return fmt.Errorf("http server: %w", err)
	case <-ctx.Done():
	}

	plan.draining.Store(true)
	if plan.drain > 0 {
		slog.Info("shutting down: leaving rotation", "event", "server.shutdown", "outcome", "leaving_rotation", "drain", plan.drain.String())
		// Closes idle connections now, while the node still accepts new ones, so the proxy doesn't
		// reuse a connection that Shutdown is about to close under it.
		srv.SetKeepAlivesEnabled(false)
		time.Sleep(plan.drain)
	}
	slog.Info("shutting down: draining requests", "event", "server.shutdown", "outcome", "draining", "grace", plan.grace.String())
	sctx, cancel := context.WithTimeout(context.Background(), plan.grace)
	defer cancel()
	shutdownErr := srv.Shutdown(sctx)
	if shutdownErr != nil {
		// Requests still running after the grace period: cut them off.
		slog.Warn("shutdown grace expired; closing remaining connections", "event", "server.shutdown", "outcome", "forced", "err", shutdownErr)
		srv.Close()
	}
	if err := <-errc; err != nil && !errors.Is(err, http.ErrServerClosed) {
		slog.Error("http server failed", "event", "server.serve_failed", "err", err)
	}
	closeDB(db)
	slog.Info("shutdown complete", "event", "server.shutdown", "outcome", "complete")
	if shutdownErr != nil {
		return fmt.Errorf("shutdown: %w", shutdownErr)
	}
	return nil
}

func closeDB(db *gorm.DB) {
	if db == nil {
		return
	}
	if sqlDB, err := db.DB(); err == nil {
		if err := sqlDB.Close(); err != nil {
			slog.Error("closing database failed", "event", "server.db_close_failed", "err", err)
		}
	}
}
