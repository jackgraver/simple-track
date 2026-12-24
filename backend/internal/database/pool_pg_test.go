package database

import (
	"sync"
	"testing"
	"time"

	"be-simpletracker/internal/database/pgtest"
)

func TestPoolKeepsWarmConnsAndGrowsToMax(t *testing.T) {
	dsn := pgtest.NewDatabase(t, "pool")
	db, err := Open(dsn, Pool{MinConns: 3, MaxConns: 6, MaxLifetime: time.Hour, MaxIdleTime: time.Hour})
	if err != nil {
		t.Fatal(err)
	}
	pool := pgxPoolOf(db)
	if pool == nil {
		t.Fatal("no pgxpool registered for the db")
	}

	deadline := time.Now().Add(5 * time.Second)
	for pool.Stat().IdleConns() < 3 && time.Now().Before(deadline) {
		time.Sleep(20 * time.Millisecond)
	}
	if n := pool.Stat().IdleConns(); n < 3 {
		t.Fatalf("idle at startup: %d, want at least 3", n)
	}

	var wg sync.WaitGroup
	for range 10 {
		wg.Go(func() {
			if err := db.Exec("SELECT pg_sleep(0.2)").Error; err != nil {
				t.Error(err)
			}
		})
	}
	wg.Wait()
	if n := pool.Stat().TotalConns(); n != 6 {
		t.Fatalf("after a burst of 10: %d conns, want the max 6", n)
	}

	sqlDB, _ := db.DB()
	if err := sqlDB.Close(); err != nil {
		t.Fatal(err)
	}
	if n := pool.Stat().TotalConns(); n != 0 {
		t.Fatalf("pgxpool still holds %d conns after the *sql.DB closed", n)
	}
	if pgxPoolOf(db) != nil {
		t.Fatal("closed pool still registered")
	}
}
