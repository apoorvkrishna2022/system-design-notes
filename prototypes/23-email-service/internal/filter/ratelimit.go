package filter

import (
	"sync"
	"time"
)

// Token bucket per sender: tokens drip in at rate per second up to burst, and
// each recipient costs one. Short bursts are fine, sustained floods are not.
type RateLimiter struct {
	mu          sync.Mutex
	rate, burst float64
	buckets     map[string]*bucket
}

type bucket struct {
	tokens float64
	last   time.Time
}

func NewRateLimiter(rate, burst float64) *RateLimiter {
	return &RateLimiter{rate: rate, burst: burst, buckets: map[string]*bucket{}}
}

func (l *RateLimiter) Allow(user string, cost int) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := time.Now()
	b := l.buckets[user]
	if b == nil {
		b = &bucket{l.burst, now}
		l.buckets[user] = b
	}
	b.tokens = min(l.burst, b.tokens+now.Sub(b.last).Seconds()*l.rate)
	b.last = now
	if b.tokens < float64(cost) {
		return false
	}
	b.tokens -= float64(cost)
	return true
}
