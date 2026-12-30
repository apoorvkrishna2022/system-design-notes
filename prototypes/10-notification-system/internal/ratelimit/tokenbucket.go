// Package ratelimit: per-user rate limiting with a token bucket.
//
// Each user has a bucket holding up to `burst` tokens that refills at `rate`
// tokens per second. A notification costs one token. This allows a short burst
// but caps the long-run average, and needs only two numbers per user. Refill is
// computed lazily from elapsed time, so no background timer is needed.
package ratelimit

import (
	"sync"
	"time"
)

type bucket struct {
	tokens float64
	last   time.Time
}

// RateLimiter keeps one bucket per key.
type RateLimiter struct {
	mu      sync.Mutex
	rate    float64
	burst   float64
	now     func() time.Time
	buckets map[string]*bucket
}

func NewRateLimiter(ratePerSec float64, burst int, now func() time.Time) *RateLimiter {
	return &RateLimiter{rate: ratePerSec, burst: float64(burst), now: now, buckets: map[string]*bucket{}}
}

func (r *RateLimiter) Allow(user string) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	now := r.now()
	b := r.buckets[user]
	if b == nil {
		b = &bucket{tokens: r.burst, last: now}
		r.buckets[user] = b
	}
	b.tokens = min(r.burst, b.tokens+now.Sub(b.last).Seconds()*r.rate)
	b.last = now
	if b.tokens < 1 {
		return false
	}
	b.tokens--
	return true
}
