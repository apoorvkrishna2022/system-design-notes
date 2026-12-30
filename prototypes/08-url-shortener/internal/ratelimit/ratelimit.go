package ratelimit

// Token bucket rate limiter, one bucket per client IP (chapter 8, "Rate
// Limiter"; chapter 4 covers the alternatives).
//
// A bucket holds up to `burst` tokens and refills at `rate` per second. Each
// request spends one. Short bursts pass, sustained abuse does not. Refill is
// computed lazily from elapsed time, so no background timer is needed.

import (
	"sync"
	"time"
)

type bucket struct {
	tokens float64
	last   time.Time
}

type Limiter struct {
	mu          sync.Mutex
	rate, burst float64
	buckets     map[string]*bucket // production: Redis, shared by all web servers
	now         func() time.Time
}

func New(rate, burst float64, now func() time.Time) *Limiter {
	return &Limiter{rate: rate, burst: burst, buckets: map[string]*bucket{}, now: now}
}

// Allow spends a token if one is available. Otherwise it reports how long the
// client should wait (sent as Retry-After).
func (l *Limiter) Allow(key string) (bool, time.Duration) {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := l.now()
	b := l.buckets[key]
	if b == nil {
		b = &bucket{tokens: l.burst, last: now}
		l.buckets[key] = b
	}
	b.tokens = min(l.burst, b.tokens+now.Sub(b.last).Seconds()*l.rate)
	b.last = now
	if b.tokens < 1 {
		return false, time.Duration((1 - b.tokens) / l.rate * float64(time.Second))
	}
	b.tokens--
	return true, 0
}
