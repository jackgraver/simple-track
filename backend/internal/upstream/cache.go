package upstream

import (
	"container/list"
	"context"
	"errors"
	"strconv"
	"sync"
	"time"

	"golang.org/x/sync/singleflight"
)

type CacheConfig struct {
	// Max is how many entries are kept; the least recently used goes first.
	Max int
	TTL time.Duration
	// StaleFor is how long after its TTL an entry may still answer while the provider is failing.
	StaleFor time.Duration
	// FetchTimeout bounds a fetch, which outlives the caller that started it.
	FetchTimeout time.Duration
	Clock        Clock // nil means the real clock
}

// Cache is a TTL + LRU cache in front of a fetch, for parsed results rather than HTTP responses.
// Callers share the values: treat them as read-only.
type Cache[V any] struct {
	cfg    CacheConfig
	flight singleflight.Group

	mu      sync.Mutex
	order   *list.List // most recently used first; values are *cacheEntry[V]
	entries map[string]*list.Element
	// generation makes Reset also discard fetches that are still running, and keeps later callers
	// from joining them.
	generation int
}

type cacheEntry[V any] struct {
	key       string
	value     V
	expiresAt time.Time
}

func NewCache[V any](cfg CacheConfig) *Cache[V] {
	if cfg.Clock == nil {
		cfg.Clock = realClock{}
	}
	return &Cache[V]{cfg: cfg, order: list.New(), entries: map[string]*list.Element{}}
}

// Do returns the cached value for key, or fetches and stores it. Concurrent calls for one key
// share one fetch. It isn't cancelled when a caller leaves (as-you-type searches often do), so the
// result is cached for the next one. If the fetch fails with ErrFailed, an expired entry is
// returned instead when there is one. Errors aren't cached.
func (c *Cache[V]) Do(ctx context.Context, key string, fetch func(context.Context) (V, error)) (V, error) {
	stale, fresh, found := c.get(key)
	if fresh {
		return stale, nil
	}
	generation := c.currentGeneration()
	ch := c.flight.DoChan(strconv.Itoa(generation)+"|"+key, func() (_ any, err error) {
		// It runs in its own goroutine, where a panic would take the server down.
		defer func() {
			if p := recover(); p != nil {
				err = Errorf(ErrFailed, "panic: %v", p)
			}
		}()
		fetchCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), c.cfg.FetchTimeout)
		defer cancel()
		v, err := fetch(fetchCtx)
		if err == nil {
			c.set(key, v, generation)
		}
		return v, err
	})
	select {
	case r := <-ch:
		if r.Err == nil {
			return r.Val.(V), nil
		}
		if found && errors.Is(r.Err, ErrFailed) {
			return stale, nil
		}
		var zero V
		return zero, r.Err
	case <-ctx.Done():
		if found && errors.Is(ctx.Err(), context.DeadlineExceeded) {
			return stale, nil
		}
		var zero V
		return zero, Errorf(ErrFailed, "waiting for the provider: %v", ctx.Err())
	}
}

// get returns the entry for key: fresh within its TTL, else stale. One past StaleFor is dropped.
func (c *Cache[V]) get(key string) (value V, fresh, found bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	el, ok := c.entries[key]
	if !ok {
		return value, false, false
	}
	e := el.Value.(*cacheEntry[V])
	now := c.cfg.Clock.Now()
	if !now.Before(e.expiresAt.Add(c.cfg.StaleFor)) {
		c.remove(el)
		return value, false, false
	}
	c.order.MoveToFront(el)
	return e.value, now.Before(e.expiresAt), true
}

func (c *Cache[V]) set(key string, value V, generation int) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if generation != c.generation {
		return
	}
	expiresAt := c.cfg.Clock.Now().Add(c.cfg.TTL)
	if el, ok := c.entries[key]; ok {
		e := el.Value.(*cacheEntry[V])
		e.value, e.expiresAt = value, expiresAt
		c.order.MoveToFront(el)
		return
	}
	c.entries[key] = c.order.PushFront(&cacheEntry[V]{key: key, value: value, expiresAt: expiresAt})
	if c.order.Len() > c.cfg.Max {
		c.remove(c.order.Back())
	}
}

func (c *Cache[V]) remove(el *list.Element) {
	c.order.Remove(el)
	delete(c.entries, el.Value.(*cacheEntry[V]).key)
}

func (c *Cache[V]) currentGeneration() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.generation
}

// Reset empties the cache.
func (c *Cache[V]) Reset() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.order.Init()
	clear(c.entries)
	c.generation++
}
