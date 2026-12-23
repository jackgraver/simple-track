package database

import (
	"context"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// RunAs runs fn outside a request, in one transaction on root that has id as its identity, so
// row-level security applies exactly as it does for that user's requests. The transaction commits
// when fn returns nil and rolls back otherwise.
func RunAs(ctx context.Context, root *gorm.DB, id Identity, fn func(ctx context.Context) error) error {
	ctx, req := WithTx(ctx, root)
	if err := SetIdentity(ctx, id); err != nil {
		_ = req.Rollback()
		return err
	}
	if err := fn(ctx); err != nil {
		_ = req.Rollback()
		return err
	}
	return req.Commit()
}

// Apart runs fn in a short transaction of its own with the request's identity, separate from the
// request transaction. For a read that comes before slow work (an external call), so no
// connection is held during that work. With WithDB, fn just runs on that database.
func Apart(ctx context.Context, fn func(ctx context.Context) error) error {
	if gc, ok := ctx.(*gin.Context); ok && gc.Request != nil {
		ctx = gc.Request.Context()
	}
	h, ok := ctx.Value(handleKey{}).(handle)
	if !ok || h.req == nil {
		return fn(ctx)
	}
	h.req.mu.Lock()
	id := h.req.identity
	h.req.mu.Unlock()
	if id == nil {
		return ErrNoIdentity
	}
	return RunAs(ctx, h.req.root, *id, fn)
}

// RunAsUser is RunAs for a regular (non-admin) user.
func RunAsUser(ctx context.Context, root *gorm.DB, userID uint, fn func(ctx context.Context) error) error {
	return RunAs(ctx, root, Identity{UserID: userID}, fn)
}

// ActiveUserIDs lists the accounts that aren't deleted. users has no row-level security (the
// session lookup reads it before there is an identity), so the app role can list it.
func ActiveUserIDs(ctx context.Context, root *gorm.DB) ([]uint, error) {
	var ids []uint
	err := root.WithContext(ctx).Raw("SELECT id FROM users WHERE deleted_at IS NULL ORDER BY id").Scan(&ids).Error
	return ids, err
}
