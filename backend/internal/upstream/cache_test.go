package upstream

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"
)

func testCache(max int) (*Cache[string], *fakeClock) {
	clock := newFakeClock()
	return NewCache[string](CacheConfig{Max: max, TTL: time.Minute, StaleFor: time.Hour, FetchTimeout: time.Minute, Clock: clock}), clock
}

func returns(v string, err error) func(context.Context) (string, error) {
	return func(context.Context) (string, error) { return v, err }
}

func check(t *testing.T, c *Cache[string], key string, fetch func(context.Context) (string, error), want string, wantErr error) {
	t.Helper()
	got, err := c.Do(context.Background(), key, fetch)
	if got != want || !errors.Is(err, wantErr) {
		t.Fatalf("Do(%s) = %q, %v; want %q, %v", key, got, err, want, wantErr)
	}
}

func TestCacheTTL(t *testing.T) {
	c, clock := testCache(10)
	check(t, c, "a", returns("one", nil), "one", nil)
	clock.Advance(time.Minute - 1)
	check(t, c, "a", returns("two", nil), "one", nil)
	clock.Advance(1)
	check(t, c, "a", returns("two", nil), "two", nil)
}

func TestCacheServesStaleOnlyWhenTheProviderFails(t *testing.T) {
	c, clock := testCache(10)
	check(t, c, "a", returns("one", nil), "one", nil)
	clock.Advance(time.Minute)
	check(t, c, "a", returns("", ErrOpen), "one", nil)
	check(t, c, "a", returns("", ErrNotFound), "", ErrNotFound)
	clock.Advance(time.Hour)
	check(t, c, "a", returns("", ErrOpen), "", ErrOpen)
}

func TestCacheDropsTheLeastRecentlyUsed(t *testing.T) {
	c, _ := testCache(2)
	check(t, c, "a", returns("a1", nil), "a1", nil)
	check(t, c, "b", returns("b1", nil), "b1", nil)
	check(t, c, "a", returns("a2", nil), "a1", nil) // a is now the newer one
	check(t, c, "c", returns("c1", nil), "c1", nil)
	check(t, c, "a", returns("a2", nil), "a1", nil)
	check(t, c, "b", returns("b2", nil), "b2", nil)
	if len(c.entries) != 2 || c.order.Len() != 2 {
		t.Fatalf("%d entries, %d in order, want 2", len(c.entries), c.order.Len())
	}
}

func TestCacheErrorsAndPanicsAreNotCached(t *testing.T) {
	c, _ := testCache(10)
	check(t, c, "a", returns("", ErrFailed), "", ErrFailed)
	check(t, c, "a", func(context.Context) (string, error) { panic("boom") }, "", ErrFailed)
	check(t, c, "a", returns("one", nil), "one", nil)
}

func TestCacheSharesOneFetch(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		c, _ := testCache(10)
		var fetches atomic.Int32
		release := make(chan struct{})
		var wg sync.WaitGroup
		for range 5 {
			wg.Go(func() {
				check(t, c, "a", func(context.Context) (string, error) {
					fetches.Add(1)
					<-release
					return "one", nil
				}, "one", nil)
			})
		}
		synctest.Wait()
		close(release)
		wg.Wait()
		if fetches.Load() != 1 {
			t.Fatalf("%d fetches, want 1", fetches.Load())
		}
	})
}

func TestCacheFetchOutlivesItsCaller(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		c, _ := testCache(10)
		ctx, cancel := context.WithCancel(context.Background())
		release := make(chan struct{})
		go func() {
			synctest.Wait()
			cancel()
		}()
		_, err := c.Do(ctx, "a", func(ctx context.Context) (string, error) {
			<-release
			return "one", ctx.Err()
		})
		if !errors.Is(err, ErrFailed) {
			t.Fatalf("cancelled caller got %v", err)
		}
		close(release)
		synctest.Wait()
		check(t, c, "a", returns("two", nil), "one", nil)
	})
}

func TestCacheResetDiscardsRunningFetches(t *testing.T) {
	c, _ := testCache(10)
	check(t, c, "a", func(context.Context) (string, error) {
		c.Reset()
		return "old", nil
	}, "old", nil)
	check(t, c, "a", returns("new", nil), "new", nil)
}

func TestCacheResetDetachesRunningFetches(t *testing.T) {
	c, _ := testCache(10)
	started, release, finished := make(chan struct{}), make(chan struct{}), make(chan struct{})
	go func() {
		defer close(finished)
		c.Do(context.Background(), "a", func(context.Context) (string, error) {
			close(started)
			<-release
			return "old", nil
		})
	}()
	<-started
	c.Reset()
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	got, err := c.Do(ctx, "a", returns("new", nil))
	close(release)
	<-finished
	if err != nil || got != "new" {
		t.Fatalf("got %q, %v; want a fetch of its own", got, err)
	}
}
