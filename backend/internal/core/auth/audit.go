package auth

import (
	"context"

	"be-simpletracker/internal/clock"
	"be-simpletracker/internal/core/auth/models"
	"be-simpletracker/internal/database"

	"gorm.io/gorm"
)

// InsertEvent appends to auth_events. Plain INSERT without RETURNING: under RLS anyone may
// insert but only the admin may read, and RETURNING would need the read policy to pass.
func InsertEvent(db *gorm.DB, ev models.AuthEvent) error {
	return db.Exec(`INSERT INTO auth_events (created_at, event, user_id, actor_id, client_ip, detail) VALUES (?, ?, ?, ?, ?, ?)`,
		ev.CreatedAt, ev.Event, ev.UserID, ev.ActorID, ev.ClientIP, ev.Detail).Error
}

// RecordEvent writes an audit event inside the request transaction, so it commits or rolls back
// with the change it describes (a "password changed" row for a change that was rolled back would
// be false). Use RecordRejection for attempts that fail.
func RecordEvent(ctx context.Context, ev models.AuthEvent) error {
	ev.CreatedAt = clock.Now()
	return InsertEvent(database.From(ctx), ev)
}

// RecordRejection writes an audit event for a rejected attempt through database.Always, so it
// survives the request's rollback. Its failure is logged, never returned.
func RecordRejection(ctx context.Context, ev models.AuthEvent) {
	ev.CreatedAt = clock.Now()
	database.Always(ctx, func(db *gorm.DB) error { return InsertEvent(db, ev) })
}
