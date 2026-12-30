// Package ratelimit implements a token bucket: tokens refill continuously at
// rate per second up to burst, and each request spends one. It allows short
// bursts while capping the long-run rate.
package ratelimit

import (
	"sync"
	"time"
)

// Bucket is safe for concurrent use.
type Bucket struct {
	mu                  sync.Mutex
	tokens, burst, rate float64
	last                time.Time
}

// New returns a full bucket.
func New(burst, rate float64, now time.Time) *Bucket {
	return &Bucket{tokens: burst, burst: burst, rate: rate, last: now}
}

// Allow reports whether a request at time now may proceed.
func (b *Bucket) Allow(now time.Time) bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.tokens = min(b.burst, b.tokens+max(0, now.Sub(b.last).Seconds())*b.rate)
	b.last = now
	if b.tokens < 1 {
		return false
	}
	b.tokens--
	return true
}
