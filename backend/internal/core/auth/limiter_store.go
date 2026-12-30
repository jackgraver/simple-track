package auth

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"errors"
	"slices"
	"strings"
	"sync"
	"time"

	"be-simpletracker/internal/database"

	"gorm.io/gorm"
)

// limiterRow is one key's state: a counter window (Count, ResetAt, NextAt), a credential-spray
// window (Members, ResetAt, BlockedUntil) or a trusted source (ResetAt is when the trust ends).
type limiterRow struct {
	Count           int
	ResetAt         time.Time
	NextAt          time.Time
	BlockedUntil    time.Time
	Members         []string
	RejectionLogged bool
}

func (r *limiterRow) expiresAt() time.Time {
	t := r.ResetAt
	for _, u := range []time.Time{r.NextAt, r.BlockedUntil} {
		if u.After(t) {
			t = u
		}
	}
	return t
}

// limiterStore holds the limiter's rows. update locks the rows of keys, hands them to fn (a zero
// row for a key with none) with the store's current time, and saves what fn leaves, as one atomic
// step for every LoginProtection sharing the store. id maps a key or member to what is stored.
type limiterStore interface {
	id(value string) string
	update(ctx context.Context, keys []string, fn func(now time.Time, rows map[string]*limiterRow)) error
	cleanup(ctx context.Context) error
}

// memoryLimiterStore keeps the rows in this process, for tests that run without Postgres.
type memoryLimiterStore struct {
	mu   sync.Mutex
	rows map[string]limiterRow
	now  func() time.Time
}

// NewMemoryLimiterStore returns an empty store of its own.
func NewMemoryLimiterStore() *memoryLimiterStore {
	return &memoryLimiterStore{rows: map[string]limiterRow{}, now: time.Now}
}

func (s *memoryLimiterStore) id(value string) string { return value }

func (s *memoryLimiterStore) update(_ context.Context, keys []string, fn func(time.Time, map[string]*limiterRow)) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := s.now()
	rows := make(map[string]*limiterRow, len(keys))
	for _, k := range keys {
		r := s.rows[k]
		r.Members = slices.Clone(r.Members)
		rows[k] = &r
	}
	fn(now, rows)
	for k, r := range rows {
		if r.expiresAt().After(now) {
			s.rows[k] = *r
		} else {
			delete(s.rows, k)
		}
	}
	return nil
}

func (s *memoryLimiterStore) cleanup(context.Context) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := s.now()
	for k, r := range s.rows {
		if !r.expiresAt().After(now) {
			delete(s.rows, k)
		}
	}
	return nil
}

// postgresLimiterStore keeps the rows in login_limiter, shared by every backend
// node. Keys and members are stored as HMAC-SHA256 digests, so client addresses and attempted
// usernames never reach the table.
type postgresLimiterStore struct {
	scope string
	key   []byte
	now   func() time.Time // tests only; nil uses the database's clock, the one every node shares
}

// limiterRowsRetries bounds how often update re-creates rows that a concurrent cleanup deleted
// while update waited for their locks.
const limiterRowsRetries = 3

// NewPostgresLimiterStore returns the store every backend node shares. scope separates limiters with
// their own budgets.
func NewPostgresLimiterStore(scope string, secret []byte) *postgresLimiterStore {
	mac := hmac.New(sha256.New, secret)
	mac.Write([]byte("simple-track login limiter v1"))
	return &postgresLimiterStore{scope: scope, key: mac.Sum(nil)}
}

func (s *postgresLimiterStore) id(value string) string {
	mac := hmac.New(sha256.New, s.key)
	mac.Write([]byte(value))
	return string(mac.Sum(nil))
}

type limiterDBRow struct {
	Key             []byte
	Count           int
	ResetAt         *time.Time
	NextAt          *time.Time
	BlockedUntil    *time.Time
	Members         []byte
	RejectionLogged bool
}

// update locks the keys' rows in key order, so two nodes updating overlapping keys queue
// instead of deadlocking. A key without a row first gets an empty one: SELECT ... FOR UPDATE
// can only lock rows that exist, and without one two nodes could both see "no attempts yet".
func (s *postgresLimiterStore) update(ctx context.Context, keys []string, fn func(time.Time, map[string]*limiterRow)) error {
	keys = slices.Clone(keys)
	slices.Sort(keys)
	keys = slices.Compact(keys)
	ids := make([][]byte, len(keys))
	values := make([]string, len(keys))
	args := make([]any, 0, 2*len(keys))
	for i, k := range keys {
		ids[i] = []byte(k)
		values[i] = "(?, ?, clock_timestamp())"
		args = append(args, s.scope, ids[i])
	}
	insert := "INSERT INTO login_limiter (scope, key, expires_at) VALUES " + strings.Join(values, ", ") + " ON CONFLICT DO NOTHING"

	return database.Separate(ctx, func(tx *gorm.DB) error {
		var locked []limiterDBRow
		for attempt := 1; len(locked) < len(keys); attempt++ {
			if attempt > limiterRowsRetries {
				return errors.New("login limiter: rows kept disappearing while being locked")
			}
			if err := tx.Exec(insert, args...).Error; err != nil {
				return err
			}
			locked = nil
			if err := tx.Raw(`SELECT key, count, reset_at, next_at, blocked_until, members, rejection_logged
				FROM login_limiter WHERE scope = ? AND key IN ? ORDER BY key FOR UPDATE`, s.scope, ids).Scan(&locked).Error; err != nil {
				return err
			}
		}
		now, err := s.clock(tx)
		if err != nil {
			return err
		}
		rows := make(map[string]*limiterRow, len(locked))
		for _, r := range locked {
			rows[string(r.Key)] = &limiterRow{
				Count:           r.Count,
				ResetAt:         timeOrZero(r.ResetAt),
				NextAt:          timeOrZero(r.NextAt),
				BlockedUntil:    timeOrZero(r.BlockedUntil),
				Members:         splitMembers(r.Members),
				RejectionLogged: r.RejectionLogged,
			}
		}
		fn(now, rows)
		for k, r := range rows {
			expires := r.expiresAt()
			if expires.Before(now) {
				expires = now
			}
			if err := tx.Exec(`UPDATE login_limiter SET count = ?, reset_at = ?, next_at = ?, blocked_until = ?,
				members = ?, rejection_logged = ?, expires_at = ? WHERE scope = ? AND key = ?`,
				r.Count, zeroOrTime(r.ResetAt), zeroOrTime(r.NextAt), zeroOrTime(r.BlockedUntil),
				[]byte(strings.Join(r.Members, "")), r.RejectionLogged, expires, s.scope, []byte(k)).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

func (s *postgresLimiterStore) clock(tx *gorm.DB) (time.Time, error) {
	if s.now != nil {
		return s.now(), nil
	}
	var now time.Time
	err := tx.Raw("SELECT clock_timestamp()").Scan(&now).Error
	return now, err
}

func (s *postgresLimiterStore) cleanup(ctx context.Context) error {
	return database.Separate(ctx, func(tx *gorm.DB) error {
		now, err := s.clock(tx)
		if err != nil {
			return err
		}
		return tx.Exec("DELETE FROM login_limiter WHERE scope = ? AND expires_at <= ?", s.scope, now).Error
	})
}

// splitMembers undoes the stored form of Members: the digests (sha256.Size bytes each) concatenated.
func splitMembers(b []byte) []string {
	var members []string
	for len(b) >= sha256.Size {
		members = append(members, string(b[:sha256.Size]))
		b = b[sha256.Size:]
	}
	return members
}

func timeOrZero(t *time.Time) time.Time {
	if t == nil {
		return time.Time{}
	}
	return *t
}

func zeroOrTime(t time.Time) *time.Time {
	if t.IsZero() {
		return nil
	}
	return &t
}
