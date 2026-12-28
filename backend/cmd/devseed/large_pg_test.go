package main

import (
	"strings"
	"testing"

	authm "be-simpletracker/internal/core/auth/models"
	"be-simpletracker/internal/database/pgtest"

	"gorm.io/gorm"
)

var largeTables = map[string]int64{ // minimum rows
	"workout_logs":      550,
	"logged_exercises":  2800,
	"logged_sets":       7000,
	"days":              700,
	"meal_items":        14000,
	"day_logs":          2800,
	"planned_meals":     1400,
	"body_weight_logs":  700,
	"step_logs":         700,
	"water_logs":        2900,
	"grocery_items":     250,
	"user_media":        400,
	"media_comparisons": 400,
}

func seedBoth(t *testing.T) *gorm.DB {
	t.Helper()
	db := pgtest.Open(t, pgtest.Migrated(t, "devseed_large"))
	user := authm.User{Username: "dev", Password: "x", Email: "dev@localhost", IsAdmin: true, TokenVersion: authm.InitialTokenVersion}
	if err := db.Create(&user).Error; err != nil {
		t.Fatal(err)
	}
	if err := seed(db, user.ID); err != nil {
		t.Fatal(err)
	}
	before := financeRows(t, db)
	if err := seedLarge(db, user.ID); err != nil {
		t.Fatal(err)
	}
	if after := financeRows(t, db); after != before {
		t.Errorf("finance rows went from %d to %d: the large seed must leave finance alone", before, after)
	}
	return db
}

func financeRows(t *testing.T, db *gorm.DB) (n int64) {
	t.Helper()
	if err := db.Raw(`SELECT (SELECT count(*) FROM investment_accounts) + (SELECT count(*) FROM account_balances) + (SELECT count(*) FROM investment_deposits)`).Scan(&n).Error; err != nil {
		t.Fatal(err)
	}
	return n
}

func TestLargeSeedVolumeAndDeterminism(t *testing.T) {
	a, b := seedBoth(t), seedBoth(t)
	var active []string
	if err := a.Raw(`SELECT name FROM workout_programs WHERE is_active`).Scan(&active).Error; err != nil {
		t.Fatal(err)
	}
	if len(active) != 1 || active[0] != "Push Pull Legs" {
		t.Errorf("active programs: %v, want only Push Pull Legs", active)
	}
	digest := func(db *gorm.DB, table string) (out struct {
		N    int64
		Hash string
	}) {
		err := db.Raw(`SELECT count(*) AS n, md5(string_agg(r, '|' ORDER BY r)) AS hash
			FROM (SELECT (to_jsonb(t) - 'created_at' - 'updated_at' - 'listed_at')::text AS r FROM ` + table + ` t) rows`).Scan(&out).Error
		if err != nil {
			t.Fatal(err)
		}
		return out
	}
	for table, atLeast := range largeTables {
		first, second := digest(a, table), digest(b, table)
		if first.N < atLeast {
			t.Errorf("%s has %d rows, want at least %d", table, first.N, atLeast)
		}
		if first != second {
			t.Errorf("%s differs between two runs", table)
		}
	}
}

func TestLargeSeedRefusals(t *testing.T) {
	t.Run("production", func(t *testing.T) {
		t.Setenv("APP_ENV", "production")
		if err := run(true); err == nil || !strings.Contains(err.Error(), "refusing") {
			t.Errorf("got %v, want a refusal", err)
		}
	})
	t.Run("remote database", func(t *testing.T) {
		t.Setenv("DATABASE_OWNER_URL", "postgresql://u:p@db.example.com:5432/x")
		if err := run(true); err == nil || !strings.Contains(err.Error(), "only seeds a database on this machine") {
			t.Errorf("got %v, want a refusal before connecting", err)
		}
	})
	for host, allowed := range map[string]bool{"localhost": true, "127.0.0.1": true, "[::1]": true, "db.example.com": false, "10.0.0.5": false} {
		t.Setenv("DATABASE_OWNER_URL", "postgresql://u:p@"+host+":5432/x")
		if err := requireLocalDatabase(); (err == nil) != allowed {
			t.Errorf("host %s: got %v, want allowed=%v", host, err, allowed)
		}
	}
}
