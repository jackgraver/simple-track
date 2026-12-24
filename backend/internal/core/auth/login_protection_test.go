package auth

import (
	"bytes"
	"context"
	"fmt"
	"log/slog"
	"strings"
	"testing"
	"time"

	"be-simpletracker/internal/database"
	"be-simpletracker/internal/database/pgtest"

	"gorm.io/gorm"
)

type limiterEnv struct {
	t        *testing.T
	ctx      context.Context
	p        *LoginProtection
	now      time.Time
	rowCount func() int
}

func (e *limiterEnv) allow(ip, username string) LoginDecision {
	e.t.Helper()
	d, err := e.p.Allow(e.ctx, ip, username)
	if err != nil {
		e.t.Fatal(err)
	}
	return d
}

func (e *limiterEnv) failure(ip, username string) LoginDecision {
	e.t.Helper()
	d, err := e.p.RecordFailure(e.ctx, ip, username)
	if err != nil {
		e.t.Fatal(err)
	}
	return d
}

func (e *limiterEnv) success(ip, username string) {
	e.t.Helper()
	if err := e.p.RecordSuccess(e.ctx, ip, username); err != nil {
		e.t.Fatal(err)
	}
}

// eachStore runs fn on the memory store and on Postgres (skipped without TEST_DATABASE_URL), so
// both enforce the same rules.
func eachStore(t *testing.T, config LoginProtectionConfig, fn func(t *testing.T, e *limiterEnv)) {
	start := time.Date(2026, 8, 15, 0, 0, 0, 0, time.UTC)
	t.Run("memory", func(t *testing.T) {
		e := &limiterEnv{t: t, ctx: context.Background(), now: start}
		store := newMemoryLimiterStore()
		store.now = func() time.Time { return e.now }
		e.rowCount = func() int { return len(store.rows) }
		e.p = NewLoginProtection(config, store, nil)
		fn(t, e)
	})
	t.Run("postgres", func(t *testing.T) {
		db := limiterDB(t)
		e := &limiterEnv{t: t, ctx: database.WithDB(context.Background(), db), now: start}
		store := newPostgresLimiterStore("login", []byte("test secret"))
		store.now = func() time.Time { return e.now }
		e.rowCount = func() int { return countLimiterRows(t, db) }
		e.p = NewLoginProtection(config, store, nil)
		fn(t, e)
	})
}

func limiterDB(t *testing.T) *gorm.DB {
	t.Helper()
	return pgtest.OpenAsApp(t, pgtest.Migrated(t, "login_limiter"))
}

func countLimiterRows(t *testing.T, db *gorm.DB) int {
	t.Helper()
	var n int
	if err := db.Raw("SELECT count(*) FROM login_limiter").Scan(&n).Error; err != nil {
		t.Fatal(err)
	}
	return n
}

func TestLoginProtectionLimitsPairAndSuppressesRepeatedRejectionLogs(t *testing.T) {
	eachStore(t, LoginProtectionConfig{Window: time.Minute, MaxPerIP: 100, MaxPerUsername: 2}, func(t *testing.T, e *limiterEnv) {
		for i := 0; i < 2; i++ {
			if decision := e.allow("192.0.2.1", "Alice"); !decision.Allowed {
				t.Fatalf("attempt %d unexpectedly blocked", i+1)
			}
		}
		decision := e.allow("192.0.2.1", "alice")
		if decision.Allowed || !decision.LogRejection || decision.RetryAfter != time.Minute {
			t.Fatalf("unexpected first rejection: %#v", decision)
		}
		decision = e.allow("192.0.2.1", "ALICE")
		if decision.Allowed || decision.LogRejection {
			t.Fatalf("unexpected repeated rejection: %#v", decision)
		}
		// Other usernames from the same IP are unaffected by the pair block.
		if !e.allow("192.0.2.1", "bob").Allowed {
			t.Fatal("pair block leaked to another username")
		}

		e.now = e.now.Add(time.Minute)
		if decision = e.allow("192.0.2.1", "alice"); !decision.Allowed {
			t.Fatalf("attempt after reset unexpectedly blocked: %#v", decision)
		}
	})
}

func TestLoginProtectionOneIPCannotLockUsernameForOthers(t *testing.T) {
	eachStore(t, LoginProtectionConfig{Window: 15 * time.Minute, MaxPerIP: 1000, MaxPerUsername: 5}, func(t *testing.T, e *limiterEnv) {
		for i := 0; i < 50; i++ {
			e.allow("192.0.2.1", "jack")
		}
		if e.allow("192.0.2.1", "jack").Allowed {
			t.Fatal("hammering IP was not blocked")
		}
		d := e.allow("198.51.100.7", "jack")
		if !d.Allowed {
			t.Fatalf("owner from another IP blocked: %#v", d)
		}
		// Rejected attempts don't count username-wide, so one IP adds at most MaxPerUsername.
		if d.Delay < 0 || d.Delay > usernameDelayMax {
			t.Fatalf("unbounded delay %v", d.Delay)
		}
		e.success("198.51.100.7", "jack")
		if d := e.allow("198.51.100.7", "jack"); !d.Allowed || d.Delay != 0 {
			t.Fatalf("success did not clear username delay: %#v", d)
		}
	})
}

func TestLoginProtectionUsernameDelayGrowsAndIsCapped(t *testing.T) {
	eachStore(t, LoginProtectionConfig{Window: time.Hour, MaxPerIP: 100000, MaxPerUsername: 2}, func(t *testing.T, e *limiterEnv) {
		var delays []time.Duration
		for i := 0; i < 60; i++ {
			// A distinct IP each time so only the username-wide counter grows; each client waits
			// out its delay before the next one arrives.
			d := e.allow(fmt.Sprintf("10.0.%d.%d", i/250, i%250), "jack")
			if !d.Allowed {
				t.Fatalf("attempt %d blocked: %#v", i, d)
			}
			delays = append(delays, d.Delay)
			e.now = e.now.Add(d.Delay)
		}
		// 2*MaxPerUsername = 4 free attempts, then 250ms doubling.
		for i := 0; i < 4; i++ {
			if delays[i] != 0 {
				t.Fatalf("attempt %d delayed %v", i, delays[i])
			}
		}
		if delays[4] != usernameDelayBase || delays[5] != 2*usernameDelayBase || delays[6] != 4*usernameDelayBase {
			t.Fatalf("delay did not double: %v", delays[:8])
		}
		for i := 1; i < len(delays); i++ {
			if delays[i] < delays[i-1] || delays[i] > usernameDelayMax {
				t.Fatalf("delay not monotonic/capped at %d: %v", i, delays[i])
			}
		}
		if delays[len(delays)-1] != usernameDelayMax {
			t.Fatalf("delay never reached cap: %v", delays[len(delays)-1])
		}
	})
}

// Many sources in parallel can't multiply the username-wide rate: their delays queue up one
// slot after another, and once the queue is longer than usernameQueueMax they're turned away.
func TestLoginProtectionUsernameBackoffSerializesParallelSources(t *testing.T) {
	eachStore(t, LoginProtectionConfig{Window: time.Hour, MaxPerIP: 100000, MaxPerUsername: 2}, func(t *testing.T, e *limiterEnv) {
		allowed, rejected := 0, 0
		var last time.Duration
		for i := 0; i < 60; i++ {
			d := e.allow(fmt.Sprintf("10.2.%d.%d", i/250, i%250), "jack")
			if !d.Allowed {
				if d.Reason != "username_backoff" || d.RetryAfter <= 0 {
					t.Fatalf("attempt %d: unexpected rejection %#v", i, d)
				}
				rejected++
				continue
			}
			allowed++
			if d.Delay < last {
				t.Fatalf("attempt %d: delay %v shorter than previous %v (not serialized)", i, d.Delay, last)
			}
			last = d.Delay
			if d.Delay > usernameQueueMax+usernameDelayMax {
				t.Fatalf("attempt %d: delay %v exceeds the queue bound", i, d.Delay)
			}
		}
		if rejected == 0 || allowed > 20 {
			t.Fatalf("parallel attempts not bounded: allowed=%d rejected=%d", allowed, rejected)
		}
		// Rejected attempts don't extend the queue: once it drains, a login gets through again.
		e.now = e.now.Add(time.Minute)
		if d := e.allow("192.0.2.1", "jack"); !d.Allowed || d.Delay > usernameDelayMax {
			t.Fatalf("after the queue drained: %#v", d)
		}
	})
}

func TestLoginProtectionWaitUsesInjectedSleep(t *testing.T) {
	protection := NewLoginProtection(LoginProtectionConfig{}, newMemoryLimiterStore(), nil)
	var slept time.Duration
	protection.sleep = func(_ context.Context, d time.Duration) { slept += d }
	protection.Wait(context.Background(), 0)
	protection.Wait(context.Background(), time.Second)
	if slept != time.Second {
		t.Fatalf("slept %v", slept)
	}
}

func TestLoginClientKeyNormalization(t *testing.T) {
	same := [][2]string{
		{"2001:db8:1:2::1", "2001:db8:1:2:ffff:ffff:ffff:ffff"},
		{"::ffff:192.0.2.1", "192.0.2.1"},
		{" 2001:DB8:1:2::5 ", "2001:db8:1:2::6"},
	}
	for _, p := range same {
		if loginClientKey(p[0]) != loginClientKey(p[1]) {
			t.Fatalf("%q and %q should share a key (%q vs %q)", p[0], p[1], loginClientKey(p[0]), loginClientKey(p[1]))
		}
	}
	different := [][2]string{
		{"2001:db8:1:2::1", "2001:db8:1:3::1"},
		{"192.0.2.1", "192.0.2.2"},
		{"::ffff:192.0.2.1", "::ffff:192.0.2.2"},
	}
	for _, p := range different {
		if loginClientKey(p[0]) == loginClientKey(p[1]) {
			t.Fatalf("%q and %q should not share a key", p[0], p[1])
		}
	}
	if loginClientKey("") != "unknown" || loginClientKey("not-an-ip") != "not-an-ip" {
		t.Fatal("unparseable addresses should fall back to the normalized string")
	}
}

func TestLoginProtectionIPv6SameSlash64SharesIPLimit(t *testing.T) {
	eachStore(t, LoginProtectionConfig{Window: time.Minute, MaxPerIP: 2, MaxPerUsername: 100}, func(t *testing.T, e *limiterEnv) {
		if !e.allow("2001:db8:1:2::1", "a").Allowed || !e.allow("2001:db8:1:2::2", "b").Allowed {
			t.Fatal("first attempts blocked")
		}
		if e.allow("2001:db8:1:2::3", "c").Allowed {
			t.Fatal("rotating inside a /64 escaped the IP limit")
		}
		if !e.allow("2001:db8:1:3::1", "c").Allowed {
			t.Fatal("different /64 was blocked")
		}
	})
}

func TestLoginProtectionLimitsIPAcrossUsernames(t *testing.T) {
	eachStore(t, LoginProtectionConfig{Window: time.Minute, MaxPerIP: 2, MaxPerUsername: 100}, func(t *testing.T, e *limiterEnv) {
		if !e.allow("192.0.2.1", "alice").Allowed {
			t.Fatal("first attempt blocked")
		}
		if !e.allow("192.0.2.1", "bob").Allowed {
			t.Fatal("second attempt blocked")
		}
		if e.allow("192.0.2.1", "carol").Allowed {
			t.Fatal("IP limit did not block third attempt")
		}
	})
}

func TestLoginProtectionSuccessResetsPairLimit(t *testing.T) {
	eachStore(t, LoginProtectionConfig{Window: time.Minute, MaxPerIP: 100, MaxPerUsername: 1}, func(t *testing.T, e *limiterEnv) {
		if !e.allow("192.0.2.1", "alice").Allowed {
			t.Fatal("first attempt blocked")
		}
		e.success("192.0.2.1", "Alice")
		if !e.allow("192.0.2.1", "alice").Allowed {
			t.Fatal("successful login did not reset the pair limit")
		}
	})
}

// A successful login doesn't hand a distributed attack a fresh, undelayed budget, but the
// source that signed in skips the username-wide queue from then on.
func TestLoginProtectionTrustedSourceSkipsUsernameQueue(t *testing.T) {
	eachStore(t, LoginProtectionConfig{Window: time.Hour, MaxPerIP: 100000, MaxPerUsername: 2}, func(t *testing.T, e *limiterEnv) {
		if !e.allow("198.51.100.7", "jack").Allowed {
			t.Fatal("owner's first login blocked")
		}
		e.success("198.51.100.7", "jack")

		saturate := func(username string, block int) {
			t.Helper()
			for i := 0; i < 60; i++ {
				if d := e.allow(fmt.Sprintf("10.%d.%d.%d", block, i/250, i%250), username); !d.Allowed && d.Reason == "username_backoff" {
					return
				}
			}
			t.Fatalf("%s's queue never saturated", username)
		}
		saturate("jack", 4)
		// A new attacker source still queues behind it: success did not reset the backoff.
		if d := e.allow("10.5.0.1", "jack"); d.Allowed && d.Delay == 0 {
			t.Fatalf("success reset the username-wide backoff: %#v", d)
		}
		// The owner's usual source goes straight through.
		if d := e.allow("198.51.100.7", "jack"); !d.Allowed || d.Delay != 0 {
			t.Fatalf("trusted source delayed or blocked: %#v", d)
		}
		// Trust is per username: the owner's source gets no pass on another account.
		saturate("bob", 6)
		if d := e.allow("198.51.100.7", "bob"); d.Allowed && d.Delay == 0 {
			t.Fatalf("trust leaked to another username: %#v", d)
		}
	})
}

func TestLoginProtectionBlocksCredentialSprayForOneDay(t *testing.T) {
	config := LoginProtectionConfig{
		Window:                  time.Minute,
		MaxPerIP:                100,
		MaxPerUsername:          100,
		SprayWindow:             10 * time.Minute,
		MaxDistinctUsernames:    3,
		CredentialSprayBlockFor: 24 * time.Hour,
	}
	eachStore(t, config, func(t *testing.T, e *limiterEnv) {
		for _, username := range []string{"alice", "bob"} {
			if !e.allow("192.0.2.1", username).Allowed {
				t.Fatalf("%s was blocked before spray threshold", username)
			}
			if !e.failure("192.0.2.1", username).Allowed {
				t.Fatalf("%s triggered spray block too early", username)
			}
		}
		if !e.failure("192.0.2.1", "Alice").Allowed {
			t.Fatal("a repeated username counted as a new one")
		}
		if !e.allow("192.0.2.1", "carol").Allowed {
			t.Fatal("triggering attempt was blocked before credential verification")
		}
		decision := e.failure("192.0.2.1", "carol")
		if decision.Allowed || decision.Reason != "credential_spray" || decision.RetryAfter != 24*time.Hour || !decision.LogRejection {
			t.Fatalf("unexpected spray decision: %#v", decision)
		}
		decision = e.allow("192.0.2.1", "dave")
		if decision.Allowed || decision.Reason != "credential_spray" {
			t.Fatalf("credential spray block was not enforced: %#v", decision)
		}

		e.now = e.now.Add(24 * time.Hour)
		if decision = e.allow("192.0.2.1", "dave"); !decision.Allowed {
			t.Fatalf("IP remained blocked after one day: %#v", decision)
		}
	})
}

func TestLoginProtectionCleanupKeepsLiveState(t *testing.T) {
	config := LoginProtectionConfig{Window: time.Hour, MaxPerIP: 30, MaxPerUsername: 1000, SprayWindow: time.Hour, MaxDistinctUsernames: 5}
	eachStore(t, config, func(t *testing.T, e *limiterEnv) {
		e.allow("192.0.2.50", "old")
		e.now = e.now.Add(2 * time.Hour)
		attacker := "2001:db8:1::1"
		for i := 0; i < 29; i++ {
			e.allow(attacker, fmt.Sprintf("victim%d", i%4))
		}
		for i := 0; i < 4; i++ {
			e.failure(attacker, fmt.Sprintf("victim%d", i))
		}
		if err := e.p.store.cleanup(e.ctx); err != nil {
			t.Fatal(err)
		}
		// Left: the attacker's IP counter, its 4 pair counters, the 4 username counters and its
		// spray window. The old attempt's rows and any empty ones are gone.
		if n := e.rowCount(); n != 10 {
			t.Fatalf("cleanup left %d rows, want 10", n)
		}
		// The 30th attempt counts on the existing IP counter rather than a fresh one.
		if !e.allow(attacker, "victim0").Allowed {
			t.Fatal("30th attempt blocked")
		}
		if e.allow(attacker, "victim1").Allowed {
			t.Fatal("per-IP limit reset by cleanup")
		}
		if d := e.failure(attacker, "victim4"); d.Allowed {
			t.Fatal("spray window lost its usernames")
		}
	})
}

func TestLoginAttemptLogContainsAuditFieldsOnly(t *testing.T) {
	var output bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&output, nil))
	protection := NewLoginProtection(LoginProtectionConfig{}, newMemoryLimiterStore(), logger)
	protection.LogAttempt(context.Background(), "invalid_credentials", "192.0.2.1", "alice", true)
	logged := output.String()
	for _, value := range []string{"auth.login", "invalid_credentials", "192.0.2.1", "alice"} {
		if !strings.Contains(logged, value) {
			t.Fatalf("missing %q in log %s", value, logged)
		}
	}
	for _, forbidden := range []string{"password", "token", "cookie"} {
		if strings.Contains(strings.ToLower(logged), forbidden) {
			t.Fatalf("credential field %q appeared in log %s", forbidden, logged)
		}
	}
}

func TestLoginAttemptLogOmitsUnknownUsername(t *testing.T) {
	var output bytes.Buffer
	protection := NewLoginProtection(LoginProtectionConfig{}, newMemoryLimiterStore(), slog.New(slog.NewJSONHandler(&output, nil)))
	protection.LogAttempt(context.Background(), "invalid_credentials", "192.0.2.1", "hunter2-typed-as-username", false)
	logged := output.String()
	if strings.Contains(logged, "hunter2") || !strings.Contains(logged, `"username":"unknown"`) {
		t.Fatalf("unknown username leaked or not masked: %s", logged)
	}
}
