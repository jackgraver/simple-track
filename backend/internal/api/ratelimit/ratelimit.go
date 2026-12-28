// Package ratelimit limits how often one user may call a route, for routes that spend a budget all
// users share (a third-party API's rate limit).
package ratelimit

import (
	"math"
	"net/http"
	"strconv"
	"sync"
	"time"

	"be-simpletracker/internal/database"

	"github.com/gin-gonic/gin"
	"golang.org/x/time/rate"
)

// PerUser allows each signed-in user burst requests at once and perSecond on average, and answers
// 429 with Retry-After beyond that. Routes sharing the returned handler share the budget. It counts
// in this process only.
func PerUser(perSecond rate.Limit, burst int) gin.HandlerFunc {
	var mu sync.Mutex
	limiters := map[uint]*rate.Limiter{}
	return func(c *gin.Context) {
		id, _ := database.CurrentIdentity(c.Request.Context())
		mu.Lock()
		limiter, ok := limiters[id.UserID]
		if !ok {
			limiter = rate.NewLimiter(perSecond, burst)
			limiters[id.UserID] = limiter
		}
		mu.Unlock()

		now := time.Now()
		r := limiter.ReserveN(now, 1)
		if wait := r.DelayFrom(now); wait > 0 {
			r.CancelAt(now)
			c.Header("Retry-After", strconv.Itoa(int(math.Ceil(wait.Seconds()))))
			c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{"error": "Too many requests, try again in a moment"})
			return
		}
		c.Next()
	}
}
