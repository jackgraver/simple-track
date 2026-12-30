package upstream

import (
	"sync"
	"time"
)

// BreakerConfig opens the circuit after Failures failures within Window, for Cooldown.
type BreakerConfig struct {
	Failures int
	Window   time.Duration
	Cooldown time.Duration
}

type breakerState int

const (
	closed breakerState = iota
	open
	halfOpen
)

type outcome int

const (
	succeeded outcome = iota
	failed
	// ignored says nothing about the provider's health (the caller went away, or our own limit).
	ignored
)

// breaker stops calling a provider that keeps failing, so requests fail at once instead of each
// waiting out the timeout. Closed: calls pass. Open: calls are refused until the cooldown is over.
// Half-open: one probe passes; it closes the circuit or opens it again.
type breaker struct {
	cfg   BreakerConfig
	clock Clock

	mu       sync.Mutex
	state    breakerState
	failures []time.Time // while closed, oldest first; never longer than cfg.Failures
	openedAt time.Time
	probing  bool
	// generation counts state changes. A call that started before one says nothing about now.
	generation int
}

func newBreaker(cfg BreakerConfig, clock Clock) *breaker {
	return &breaker{cfg: cfg, clock: clock}
}

// allow admits a call or refuses it. An admitted caller must call done exactly once.
func (b *breaker) allow() (done func(outcome), ok bool) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.state == open && b.clock.Now().Sub(b.openedAt) >= b.cfg.Cooldown {
		b.set(halfOpen)
	}
	if b.state == open || (b.state == halfOpen && b.probing) {
		return nil, false
	}
	b.probing = b.state == halfOpen
	generation := b.generation
	return func(o outcome) { b.record(generation, o) }, true
}

func (b *breaker) record(generation int, o outcome) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if generation != b.generation {
		return
	}
	if b.state == halfOpen {
		b.probing = false
		switch o {
		case succeeded:
			b.set(closed)
		case failed:
			b.set(open)
		}
		return
	}
	if o != failed {
		return
	}
	now := b.clock.Now()
	recent := b.failures[:0]
	for _, at := range b.failures {
		if now.Sub(at) < b.cfg.Window {
			recent = append(recent, at)
		}
	}
	b.failures = append(recent, now)
	if len(b.failures) >= b.cfg.Failures {
		b.set(open)
	}
}

func (b *breaker) set(s breakerState) {
	b.state = s
	b.generation++
	b.failures = nil
	b.probing = false
	if s == open {
		b.openedAt = b.clock.Now()
	}
}

func (b *breaker) reset() {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.set(closed)
}
