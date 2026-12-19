package database

import (
	"context"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// Separate runs fn now, in a transaction of its own on the pool, and commits it whatever the
// request transaction does later. fn must use the db it is given, not From(ctx). The transaction
// has no identity, so it only suits tables without row-level security (the login limiter).
//
// Inside a request transaction this takes a second pooled connection while the request may hold
// one, so keep fn short and don't call Separate from code that many requests run at once.
func Separate(ctx context.Context, fn func(tx *gorm.DB) error) error {
	if gc, ok := ctx.(*gin.Context); ok && gc.Request != nil {
		ctx = gc.Request.Context()
	}
	h, ok := ctx.Value(handleKey{}).(handle)
	if !ok {
		panic("database.Separate: no database handle on the context (route outside database.Middleware, or a test without database.WithDB)")
	}
	root := h.db
	if root == nil {
		root = h.req.root
	}
	return root.WithContext(ctx).Transaction(fn)
}
