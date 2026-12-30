package main

import (
	"context"
	"net/http"
	"sync/atomic"
	"time"

	"be-simpletracker/internal/logx"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// healthHandler reports ok only when Postgres answers. It is registered
// after the startup schema check (checkSchema) has passed, and the server
// only starts listening after that, so a 200 also means the schema has every
// migration this binary needs. The deploy agent's health check (the compose
// healthcheck on /health) relies on both: a release whose database is
// unreachable or not migrated never counts as healthy, and gets rolled back.
//
// Once shutdown starts (draining) it answers 503 without asking Postgres, so a load balancer
// stops sending this node requests before it stops accepting them (shutdownPlan).
func healthHandler(db *gorm.DB, draining *atomic.Bool) gin.HandlerFunc {
	return func(c *gin.Context) {
		if draining.Load() {
			c.JSON(http.StatusServiceUnavailable, gin.H{"status": "draining"})
			return
		}
		if err := pingDB(c.Request.Context(), db); err != nil {
			// Details go to the log, not the response: /health is public.
			logx.From(c).Error("health check failed", "event", "health.db_unreachable", "err", err)
			c.JSON(http.StatusServiceUnavailable, gin.H{"status": "unavailable"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	}
}

func pingDB(ctx context.Context, db *gorm.DB) error {
	sqlDB, err := db.DB()
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	return sqlDB.PingContext(ctx)
}
