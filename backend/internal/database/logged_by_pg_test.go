package database_test

import (
	"context"
	"testing"

	"be-simpletracker/internal/database"
	"be-simpletracker/internal/database/twousers"
	"be-simpletracker/internal/sharing"
)

func TestLoggedBy_clearsOnlyWhenLoggerIsDeleted(t *testing.T) {
	h := twousers.New(t)
	h.Share(h.Alice, h.Bob, sharing.Tracking, map[sharing.Node]sharing.Access{sharing.Tracking: sharing.Write})
	exec := func(u twousers.User, sql string, args ...any) {
		t.Helper()
		err := h.Run(u, func(ctx context.Context) error {
			if err := database.SetOwner(ctx, h.Alice.ID); err != nil {
				return err
			}
			return database.From(ctx).Exec(sql, args...).Error
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	loggedBy := func() *uint {
		t.Helper()
		var id *uint
		if err := h.Owner.Raw(`SELECT logged_by FROM step_logs`).Row().Scan(&id); err != nil {
			t.Fatal(err)
		}
		return id
	}

	exec(h.Bob, `INSERT INTO step_logs (user_id, date, steps) VALUES (?, '2026-11-17', 9000)`, h.Alice.ID)
	for _, forged := range []any{nil, h.Admin.ID} {
		exec(h.Alice, `UPDATE step_logs SET logged_by = ?`, forged)
		if got := loggedBy(); got == nil || *got != h.Bob.ID {
			t.Fatalf("logged_by %v after setting it to %v, want bob's kept", got, forged)
		}
	}

	if err := h.Owner.Exec(`DELETE FROM users WHERE id = ?`, h.Bob.ID).Error; err != nil {
		t.Fatal(err)
	}
	if got := loggedBy(); got != nil {
		t.Fatalf("logged_by %d after deleting bob, want NULL", *got)
	}
}
