package database

import (
	"context"

	"github.com/gin-gonic/gin"
)

// AfterCommit runs fn once the request transaction has committed, and never if it rolls back. By
// then other connections see the request's writes. fn runs while the response waits, so it must
// not block, and it can't use From(ctx). Without a request transaction (WithDB) writes are already
// visible, so fn runs right away.
func AfterCommit(ctx context.Context, fn func()) {
	if gc, ok := ctx.(*gin.Context); ok && gc.Request != nil {
		ctx = gc.Request.Context()
	}
	h, ok := ctx.Value(handleKey{}).(handle)
	switch {
	case !ok:
		panic("database.AfterCommit: no database handle on the context (route outside database.Middleware, or a test without database.WithDB)")
	case h.db != nil:
		fn()
		return
	}
	h.req.mu.Lock()
	defer h.req.mu.Unlock()
	h.req.afterCommit = append(h.req.afterCommit, fn)
}
