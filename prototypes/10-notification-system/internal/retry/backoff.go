// Package retry: retry with exponential backoff and jitter.
package retry

import (
	"math/rand/v2"
	"time"
)

// Policy says how often and how patiently to retry.
type Policy struct {
	MaxAttempts int
	Base        time.Duration // delay ceiling after the first failure
	Max         time.Duration // the ceiling never grows past this
}

// Delay returns how long to wait after the given failed attempt (1, 2, ...).
//
// The ceiling doubles each time (Base, 2*Base, 4*Base ...) so a struggling
// provider gets more and more room. The actual wait is random between half the
// ceiling and the ceiling ("jitter"): without it, a thousand messages that
// failed together would all retry together and knock the provider over again.
// If the provider told us how long to wait (Retry-After), that is the minimum.
func (p Policy) Delay(attempt int, retryAfter time.Duration) time.Duration {
	ceiling := p.Base
	for i := 1; i < attempt && ceiling < p.Max; i++ {
		ceiling *= 2
	}
	ceiling = min(ceiling, p.Max)
	d := ceiling/2 + rand.N(ceiling/2+1)
	return max(d, retryAfter)
}
