package auth

import (
	"context"
	"fmt"
	"log/slog"
	"net/netip"
	"slices"
	"strings"
	"sync/atomic"
	"time"

	"be-simpletracker/internal/clock"
	"be-simpletracker/internal/env"
)

// A source (IPv4 address or IPv6 /64) that signed in to a username is trusted for that
// username for trustedSourceFor: it skips the username-wide backoff queue, so a distributed
// attack on the username can't keep its owner out from their usual networks. It still has
// the per-IP and per-(ip, username) limits.
const trustedSourceFor = 30 * 24 * time.Hour

// Username-wide pressure (all sources combined) doesn't hard-block a username for a window.
// Once a username has seen 2*MaxPerUsername attempts in a window, each further attempt gets a
// step of usernameDelayBase * 2^(excess-1), capped at usernameDelayMax, and the steps are
// serialized: an attempt waits until the previous one's slot has passed, so many sources in
// parallel still get at most one password check per step for that username. When the queue
// is already more than usernameQueueMax long, the attempt is rejected (429 with Retry-After)
// instead of queued. A single source never gets there: its (ip, username) counter blocks it
// after MaxPerUsername attempts, below the 2*MaxPerUsername threshold.
const (
	usernameDelayBase = 250 * time.Millisecond
	usernameDelayMax  = 5 * time.Second
	usernameQueueMax  = 2 * usernameDelayMax // worst wait stays well under the server's write timeout
)

const limiterCleanupEvery = time.Minute

type LoginProtectionConfig struct {
	Window                  time.Duration
	MaxPerIP                int
	MaxPerUsername          int
	SprayWindow             time.Duration
	MaxDistinctUsernames    int
	CredentialSprayBlockFor time.Duration
}

func LoginProtectionConfigFromEnv() LoginProtectionConfig {
	return LoginProtectionConfig{
		Window:                  time.Duration(env.IntOr("LOGIN_RATE_LIMIT_WINDOW_SEC", 15*60)) * time.Second,
		MaxPerIP:                env.IntOr("LOGIN_RATE_LIMIT_MAX_IP", 30),
		MaxPerUsername:          env.IntOr("LOGIN_RATE_LIMIT_MAX_USERNAME", 5),
		SprayWindow:             time.Duration(env.IntOr("LOGIN_SPRAY_WINDOW_SEC", 10*60)) * time.Second,
		MaxDistinctUsernames:    env.IntOr("LOGIN_SPRAY_MAX_USERNAMES", 5),
		CredentialSprayBlockFor: time.Duration(env.IntOr("LOGIN_SPRAY_BLOCK_SEC", 24*60*60)) * time.Second,
	}
}

type LoginDecision struct {
	Allowed      bool
	RetryAfter   time.Duration
	LogRejection bool
	Reason       string
	// Delay is how long the caller should wait before checking credentials (username-wide
	// backoff). Only set on allowed decisions.
	Delay time.Duration
}

// LoginProtection decides whether a sign-in attempt may check a password. Its state lives in a
// limiterStore; in production that is Postgres, so every backend node enforces the same limits.
type LoginProtection struct {
	config      LoginProtectionConfig
	store       limiterStore
	logger      *slog.Logger
	sleep       func(ctx context.Context, d time.Duration)
	lastCleanup atomic.Int64 // unix nanoseconds, this node's clock
}

func NewLoginProtection(config LoginProtectionConfig, store limiterStore, logger *slog.Logger) *LoginProtection {
	if config.Window <= 0 {
		config.Window = 15 * time.Minute
	}
	if config.MaxPerIP <= 0 {
		config.MaxPerIP = 30
	}
	if config.MaxPerUsername <= 0 {
		config.MaxPerUsername = 5
	}
	if config.SprayWindow <= 0 {
		config.SprayWindow = 10 * time.Minute
	}
	if config.MaxDistinctUsernames <= 0 {
		config.MaxDistinctUsernames = 5
	}
	if config.CredentialSprayBlockFor <= 0 {
		config.CredentialSprayBlockFor = 24 * time.Hour
	}
	if logger == nil {
		logger = slog.Default()
	}
	return &LoginProtection{
		config: config,
		store:  store,
		logger: logger,
		sleep: func(ctx context.Context, d time.Duration) {
			t := time.NewTimer(d)
			defer t.Stop()
			select {
			case <-t.C:
			case <-ctx.Done():
			}
		},
	}
}

// Wait pauses for a decision's Delay (no-op when zero). Injectable via p.sleep for tests.
func (p *LoginProtection) Wait(ctx context.Context, d time.Duration) {
	if d > 0 {
		p.sleep(ctx, d)
	}
}

// loginKeys are the store keys one attempt touches, and the member a spray window records.
type loginKeys struct {
	ip, pair, username, spray, trusted, member string
}

func (p *LoginProtection) keys(clientIP, username string) loginKeys {
	ip := loginClientKey(clientIP)
	user := normalizeLoginKey(username)
	id := p.store.id
	return loginKeys{
		ip:       id("ip:" + ip),
		pair:     id("pair:" + ip + "|" + user),
		username: id("username:" + user),
		spray:    id("spray:" + ip),
		trusted:  id("trusted:" + ip + "|" + user),
		member:   id("member:" + user),
	}
}

// Allow decides an attempt and counts it. An error means the limiter's state couldn't be read
// or saved; the caller must not check the password then.
func (p *LoginProtection) Allow(ctx context.Context, clientIP, username string) (LoginDecision, error) {
	k := p.keys(clientIP, username)
	var d LoginDecision
	err := p.store.update(ctx, []string{k.ip, k.pair, k.username, k.spray, k.trusted}, func(now time.Time, rows map[string]*limiterRow) {
		d = p.allow(now, rows[k.ip], rows[k.pair], rows[k.username], rows[k.spray], rows[k.trusted])
	})
	if err != nil {
		return LoginDecision{}, fmt.Errorf("login limiter: %w", err)
	}
	p.maybeCleanup(ctx)
	return d, nil
}

func (p *LoginProtection) allow(now time.Time, ip, pair, user, spray, trusted *limiterRow) LoginDecision {
	if now.Before(spray.BlockedUntil) {
		logRejection := !spray.RejectionLogged
		spray.RejectionLogged = true
		return LoginDecision{
			Allowed:      false,
			RetryAfter:   spray.BlockedUntil.Sub(now),
			LogRejection: logRejection,
			Reason:       "credential_spray",
		}
	}

	// Strict limits: per source IP, and per (source IP, username). The username-wide counter
	// is deliberately not a block, so one source can't lock a username for everyone.
	ipBlocked, ipRetry, ipLog := isBlocked(ip, p.config.MaxPerIP, now)
	pairBlocked, pairRetry, pairLog := isBlocked(pair, p.config.MaxPerUsername, now)
	if ipBlocked || pairBlocked {
		return LoginDecision{
			Allowed:      false,
			RetryAfter:   max(ipRetry, pairRetry),
			LogRejection: ipLog || pairLog,
			Reason:       "rate_limit",
		}
	}

	// Username-wide backoff: reserve the next slot, or reject if the queue is too long. A
	// trusted source skips the queue (its attempt is still counted).
	isTrusted := now.Before(trusted.ResetAt)
	attempt := 1
	start := now
	if now.Before(user.ResetAt) && !isTrusted {
		attempt = user.Count + 1
		if user.NextAt.After(start) {
			start = user.NextAt
		}
		if p.usernameStep(attempt) > 0 && start.Sub(now) > usernameQueueMax {
			logRejection := !user.RejectionLogged
			user.RejectionLogged = true
			return LoginDecision{
				Allowed:      false,
				RetryAfter:   start.Sub(now),
				LogRejection: logRejection,
				Reason:       "username_backoff",
			}
		}
	}

	p.increment(ip, now)
	p.increment(pair, now)
	p.increment(user, now)
	step := p.usernameStep(attempt)
	if step == 0 || isTrusted {
		return LoginDecision{Allowed: true}
	}
	user.NextAt = start.Add(step)
	return LoginDecision{Allowed: true, Delay: user.NextAt.Sub(now)}
}

// usernameStep is the backoff step for the attempt-th attempt on a username in a window.
func (p *LoginProtection) usernameStep(attempt int) time.Duration {
	excess := attempt - 2*p.config.MaxPerUsername
	if excess <= 0 {
		return 0
	}
	d := usernameDelayMax
	if excess-1 < 16 {
		if v := usernameDelayBase << uint(excess-1); v < d {
			d = v
		}
	}
	return d
}

// RecordFailure adds a wrong password to its source's credential-spray window, and blocks the
// source once it has tried MaxDistinctUsernames usernames in that window.
func (p *LoginProtection) RecordFailure(ctx context.Context, clientIP, username string) (LoginDecision, error) {
	k := p.keys(clientIP, username)
	var d LoginDecision
	err := p.store.update(ctx, []string{k.spray}, func(now time.Time, rows map[string]*limiterRow) {
		d = p.recordFailure(now, rows[k.spray], k.member)
	})
	if err != nil {
		return LoginDecision{}, fmt.Errorf("login limiter: %w", err)
	}
	return d, nil
}

func (p *LoginProtection) recordFailure(now time.Time, spray *limiterRow, member string) LoginDecision {
	if !now.Before(spray.ResetAt) && !now.Before(spray.BlockedUntil) {
		*spray = limiterRow{ResetAt: now.Add(p.config.SprayWindow)}
	}
	if now.Before(spray.BlockedUntil) {
		return LoginDecision{
			Allowed:    false,
			RetryAfter: spray.BlockedUntil.Sub(now),
			Reason:     "credential_spray",
		}
	}
	if !slices.Contains(spray.Members, member) {
		spray.Members = append(spray.Members, member)
	}
	if len(spray.Members) >= p.config.MaxDistinctUsernames {
		spray.BlockedUntil = now.Add(p.config.CredentialSprayBlockFor)
		spray.RejectionLogged = true
		return LoginDecision{
			Allowed:      false,
			RetryAfter:   p.config.CredentialSprayBlockFor,
			LogRejection: true,
			Reason:       "credential_spray",
		}
	}
	return LoginDecision{Allowed: true}
}

// RecordSuccess resets only this source's state and trusts it for the username. The
// username-wide counter runs out with its window, so one successful login doesn't give a
// distributed attack a fresh, undelayed budget.
func (p *LoginProtection) RecordSuccess(ctx context.Context, clientIP, username string) error {
	k := p.keys(clientIP, username)
	err := p.store.update(ctx, []string{k.pair, k.spray, k.trusted}, func(now time.Time, rows map[string]*limiterRow) {
		*rows[k.pair] = limiterRow{}
		spray := rows[k.spray]
		spray.Members = slices.DeleteFunc(spray.Members, func(m string) bool { return m == k.member })
		rows[k.trusted].ResetAt = now.Add(trustedSourceFor)
	})
	if err != nil {
		return fmt.Errorf("login limiter: %w", err)
	}
	return nil
}

// Several nodes cleaning up at once is harmless.
func (p *LoginProtection) maybeCleanup(ctx context.Context) {
	now := clock.Now().UnixNano()
	last := p.lastCleanup.Load()
	if now-last < int64(limiterCleanupEvery) || !p.lastCleanup.CompareAndSwap(last, now) {
		return
	}
	if err := p.store.cleanup(ctx); err != nil {
		p.logger.Warn("login limiter cleanup failed", slog.String("event", "auth.login_limiter_cleanup"), slog.Any("err", err))
	}
}

// LogAttempt records a login attempt. knownUser says whether username exists in users; an
// unknown name (possibly a mistyped password) is logged as "unknown", never verbatim.
func (p *LoginProtection) LogAttempt(ctx context.Context, outcome, clientIP, username string, knownUser bool) {
	loggedName := "unknown"
	if knownUser {
		loggedName = strings.TrimSpace(username)
	}
	level := slog.LevelInfo
	if outcome == "invalid_credentials" || outcome == "rate_limited" || outcome == "credential_spray_blocked" {
		level = slog.LevelWarn
	}
	if outcome == "server_error" {
		level = slog.LevelError
	}
	p.logger.LogAttrs(
		ctx,
		level,
		"authentication login attempt",
		slog.String("event", "auth.login"),
		slog.String("outcome", outcome),
		slog.String("username", loggedName),
		slog.String("client_ip", strings.TrimSpace(clientIP)),
	)
}

func isBlocked(r *limiterRow, limit int, now time.Time) (bool, time.Duration, bool) {
	if !now.Before(r.ResetAt) || r.Count < limit {
		return false, 0, false
	}
	logRejection := !r.RejectionLogged
	r.RejectionLogged = true
	return true, r.ResetAt.Sub(now), logRejection
}

func (p *LoginProtection) increment(r *limiterRow, now time.Time) {
	if !now.Before(r.ResetAt) {
		*r = limiterRow{Count: 1, ResetAt: now.Add(p.config.Window)}
		return
	}
	r.Count++
}

func normalizeLoginKey(value string) string {
	value = strings.ToLower(strings.TrimSpace(value))
	if value == "" {
		return "unknown"
	}
	return value
}

// loginClientKey normalizes a client address: IPv4 (and IPv4-mapped IPv6) per address, IPv6
// by its /64 prefix, so rotating addresses inside one allocation shares a budget.
func loginClientKey(clientIP string) string {
	raw := strings.TrimSpace(clientIP)
	addr, err := netip.ParseAddr(raw)
	if err != nil {
		return normalizeLoginKey(raw)
	}
	addr = addr.WithZone("").Unmap()
	if addr.Is6() {
		prefix, err := addr.Prefix(64)
		if err != nil {
			return normalizeLoginKey(raw)
		}
		return prefix.String()
	}
	return addr.String()
}
