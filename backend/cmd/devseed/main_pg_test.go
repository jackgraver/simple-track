package main

import (
	"testing"

	authm "be-simpletracker/internal/core/auth/models"
	"be-simpletracker/internal/database/pgtest"
)

var unseededTables = map[string]string{
	"schema_migrations":    "migration bookkeeping",
	"users":                "devuser creates the login",
	"user_setup_tokens":    "one-time links an admin creates",
	"auth_events":          "written by logins",
	"week_snapshots":       "written when a week closes (the server ticker or the first read after its grace period)",
	"progress_actions":     "written by the dashboard's quick actions",
	"workout_log_plans":    "only written when a day mixes plans; a single-plan log uses workout_plan_id",
	"access_grants":        "sharing needs a second account; seeded with the sharing UI (simple-track-173)",
	"grocery_lists":        "sharing needs a second account; seeded with the sharing UI (simple-track-173)",
	"grocery_list_members": "sharing needs a second account; seeded with the sharing UI (simple-track-173)",
}

func TestDevseedCoversEveryTable(t *testing.T) {
	db := pgtest.Open(t, pgtest.Migrated(t, "devseed"))
	user := authm.User{Username: "dev", Password: "x", Email: "dev@localhost", IsAdmin: true, TokenVersion: authm.InitialTokenVersion}
	if err := db.Create(&user).Error; err != nil {
		t.Fatal(err)
	}
	if err := seed(db, user.ID); err != nil {
		t.Fatal(err)
	}

	var tables []string
	if err := db.Raw(`SELECT tablename FROM pg_tables WHERE schemaname = 'public' ORDER BY 1`).Scan(&tables).Error; err != nil {
		t.Fatal(err)
	}
	for _, tb := range tables {
		if _, ok := unseededTables[tb]; ok {
			continue
		}
		var n int64
		if err := db.Table(tb).Count(&n).Error; err != nil {
			t.Fatal(err)
		}
		if n == 0 {
			t.Errorf("devseed leaves %s empty: seed it in cmd/devseed, or add it to unseededTables with a reason", tb)
		}
	}
}
