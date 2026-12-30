// Package ratelimit is a sliding-window-log limiter: keep the times of a user's
// recent posts and allow a new one only if fewer than `limit` of them fall in
// the last `window`. Exact, at the cost of remembering each timestamp.
package ratelimit

import (
	"sync"
	"time"
)

// Limiter limits events per key.
type Limiter struct {
	mu     sync.Mutex
	limit  int
	window time.Duration
	seen   map[string][]time.Time
}

// New allows limit events per window for each key.
func New(limit int, window time.Duration) *Limiter {
	return &Limiter{limit: limit, window: window, seen: map[string][]time.Time{}}
}

// Allow records the event if it is within the limit.
func (l *Limiter) Allow(key string, now time.Time) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	times := l.seen[key]
	for len(times) > 0 && now.Sub(times[0]) >= l.window {
		times = times[1:] // slide the window forward
	}
	ok := len(times) < l.limit
	if ok {
		times = append(times, now)
	}
	l.seen[key] = times
	return ok
}
