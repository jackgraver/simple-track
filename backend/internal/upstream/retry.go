package upstream

import (
	"math/rand/v2"
	"time"
)

// RetryPolicy is exponential backoff with full jitter: before retry n (from 0) the client waits a
// random time in [0, min(Cap, Base*2^n)). Spreading over the whole range keeps callers that failed
// together from retrying together.
type RetryPolicy struct {
	// Max is how many times a failed request is sent again; 0 means never.
	Max  int
	Base time.Duration
	Cap  time.Duration
}

func (p RetryPolicy) backoff(retry int, random func() float64) time.Duration {
	ceiling := p.Base
	for range retry {
		if ceiling >= p.Cap {
			break
		}
		ceiling *= 2
	}
	return time.Duration(random() * float64(min(ceiling, p.Cap)))
}

func defaultRandom() float64 { return rand.Float64() }
