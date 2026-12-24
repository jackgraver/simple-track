package upstream

import (
	"testing"
	"time"
)

func testBreaker() (*breaker, *fakeClock) {
	clock := newFakeClock()
	return newBreaker(BreakerConfig{Failures: 3, Window: time.Minute, Cooldown: 30 * time.Second}, clock), clock
}

func report(t *testing.T, b *breaker, o outcome) {
	t.Helper()
	done, ok := b.allow()
	if !ok {
		t.Fatal("call refused")
	}
	done(o)
}

func refused(b *breaker) bool {
	done, ok := b.allow()
	if ok {
		done(ignored)
	}
	return !ok
}

func TestBreakerOpensAfterFailuresWithinTheWindow(t *testing.T) {
	b, clock := testBreaker()
	report(t, b, failed)
	report(t, b, failed)
	clock.Advance(time.Minute) // both leave the window
	report(t, b, failed)
	report(t, b, failed)
	if refused(b) {
		t.Fatal("opened on failures outside the window")
	}
	report(t, b, failed)
	if !refused(b) {
		t.Fatal("still closed after 3 failures in the window")
	}
}

func TestBreakerIgnoresCallsThatSayNothing(t *testing.T) {
	b, _ := testBreaker()
	for range 10 {
		report(t, b, ignored)
		report(t, b, succeeded)
	}
	if refused(b) {
		t.Fatal("opened without failures")
	}
}

func TestBreakerHalfOpenLetsOneProbeThrough(t *testing.T) {
	for _, tc := range []struct {
		name        string
		probe       outcome
		wantRefused bool
	}{
		{"success closes", succeeded, false},
		{"failure opens again", failed, true},
		{"no answer lets the next one probe", ignored, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			b, clock := testBreaker()
			for range 3 {
				report(t, b, failed)
			}
			clock.Advance(29 * time.Second)
			if !refused(b) {
				t.Fatal("let a call through before the cooldown was over")
			}
			clock.Advance(time.Second)
			done, ok := b.allow()
			if !ok {
				t.Fatal("no probe after the cooldown")
			}
			if !refused(b) {
				t.Fatal("a second call got through during the probe")
			}
			done(tc.probe)
			if got := refused(b); got != tc.wantRefused {
				t.Fatalf("refused after the probe = %v, want %v", got, tc.wantRefused)
			}
		})
	}
}

func TestBreakerIgnoresCallsFromBeforeItOpened(t *testing.T) {
	b, clock := testBreaker()
	slow, _ := b.allow()
	for range 3 {
		report(t, b, failed)
	}
	clock.Advance(30 * time.Second)
	probe, _ := b.allow()
	slow(succeeded)
	if !refused(b) {
		t.Fatal("an old call's success closed the circuit")
	}
	probe(succeeded)
	if refused(b) {
		t.Fatal("the probe's success didn't close the circuit")
	}
}
