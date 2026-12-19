package auth

import (
	"bytes"
	"context"
	"crypto/sha256"
	"fmt"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"be-simpletracker/internal/database"
)

// Two backend nodes share one database: concurrent attempts on both still get exactly the
// configured budget, as if they had all reached one node.
func TestLoginLimiterNodesShareOneBudget(t *testing.T) {
	db := limiterDB(t)
	ctx := database.WithDB(context.Background(), db)
	config := LoginProtectionConfig{Window: time.Hour, MaxPerIP: 1000, MaxPerUsername: 5}
	secret := []byte("shared secret")
	nodes := []*LoginProtection{
		NewLoginProtection(config, newPostgresLimiterStore("login", secret), nil),
		NewLoginProtection(config, newPostgresLimiterStore("login", secret), nil),
	}

	var allowed atomic.Int32
	var wg sync.WaitGroup
	errs := make(chan error, 40)
	for i := 0; i < 40; i++ {
		wg.Add(1)
		go func(node *LoginProtection) {
			defer wg.Done()
			d, err := node.Allow(ctx, "192.0.2.1", "jack")
			if err != nil {
				errs <- err
				return
			}
			if d.Allowed {
				allowed.Add(1)
			}
		}(nodes[i%2])
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Fatal(err)
	}
	if n := allowed.Load(); n != 5 {
		t.Fatalf("two nodes allowed %d attempts, want 5", n)
	}
}

// The username-wide queue is one queue across nodes: parallel sources on both nodes get distinct,
// increasing slots instead of one queue per node.
func TestLoginLimiterNodesShareUsernameQueue(t *testing.T) {
	db := limiterDB(t)
	ctx := database.WithDB(context.Background(), db)
	config := LoginProtectionConfig{Window: time.Hour, MaxPerIP: 1000, MaxPerUsername: 1}
	nodes := []*LoginProtection{
		NewLoginProtection(config, newPostgresLimiterStore("login", []byte("s")), nil),
		NewLoginProtection(config, newPostgresLimiterStore("login", []byte("s")), nil),
	}

	type slot struct {
		at    time.Time
		delay time.Duration
	}
	var mu sync.Mutex
	var slots []slot
	var wg sync.WaitGroup
	for i := 0; i < 12; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			d, err := nodes[i%2].Allow(ctx, fmt.Sprintf("10.9.0.%d", i), "jack")
			if err != nil {
				t.Error(err)
				return
			}
			if d.Allowed && d.Delay > 0 {
				mu.Lock()
				slots = append(slots, slot{time.Now().Add(d.Delay), d.Delay})
				mu.Unlock()
			}
		}(i)
	}
	wg.Wait()
	if len(slots) < 3 {
		t.Fatalf("only %d delayed attempts; the queue never formed", len(slots))
	}
	// Each delayed attempt holds its own slot: no two end within less than the first step of
	// each other, which is what two separate queues would produce.
	for i := range slots {
		for j := i + 1; j < len(slots); j++ {
			gap := slots[i].at.Sub(slots[j].at)
			if gap < 0 {
				gap = -gap
			}
			if gap < usernameDelayBase/2 {
				t.Fatalf("attempts got overlapping slots (%v and %v apart by %v): two queues", slots[i].delay, slots[j].delay, gap)
			}
		}
	}
}

// Neither client addresses nor attempted usernames are stored: keys and members are digests.
func TestLoginLimiterStoresDigestsOnly(t *testing.T) {
	db := limiterDB(t)
	ctx := database.WithDB(context.Background(), db)
	p := NewLoginProtection(LoginProtectionConfig{}, newPostgresLimiterStore("login", []byte("s")), nil)
	if _, err := p.Allow(ctx, "192.0.2.77", "hunter2-typed-as-username"); err != nil {
		t.Fatal(err)
	}
	if _, err := p.RecordFailure(ctx, "192.0.2.77", "hunter2-typed-as-username"); err != nil {
		t.Fatal(err)
	}
	var rows []struct {
		Scope   string
		Key     []byte
		Members []byte
	}
	if err := db.Raw("SELECT scope, key, members FROM login_limiter").Scan(&rows).Error; err != nil {
		t.Fatal(err)
	}
	if len(rows) == 0 {
		t.Fatal("nothing stored")
	}
	for _, r := range rows {
		if len(r.Key) != sha256.Size || len(r.Members)%sha256.Size != 0 {
			t.Fatalf("row is not digests: key %d bytes, members %d bytes", len(r.Key), len(r.Members))
		}
		for _, plain := range []string{"hunter2", "192.0.2.77"} {
			if bytes.Contains(r.Key, []byte(plain)) || bytes.Contains(r.Members, []byte(plain)) {
				t.Fatalf("%q stored in the clear", plain)
			}
		}
	}
}
