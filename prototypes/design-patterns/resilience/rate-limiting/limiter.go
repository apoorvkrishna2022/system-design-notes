package main

import (
	"sync"
	"time"
)

type Limiter interface{ Allow(client string) bool }

type window struct {
	start      time.Time
	count, old int
}

// FixedWindow counts requests per clock window. Simple, but a client can send
// a full quota just before and again just after a boundary.
type FixedWindow struct {
	mu    sync.Mutex
	limit int
	size  time.Duration
	m     map[string]*window
}

func NewFixedWindow(limit int, size time.Duration) *FixedWindow {
	return &FixedWindow{limit: limit, size: size, m: map[string]*window{}}
}

func (f *FixedWindow) Allow(c string) bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	start := time.Now().Truncate(f.size)
	w := f.m[c]
	if w == nil || !w.start.Equal(start) {
		w = &window{start: start}
		f.m[c] = w
	}
	if w.count >= f.limit {
		return false
	}
	w.count++
	return true
}

type bucket struct {
	tokens float64
	last   time.Time
}

// TokenBucket allows bursts up to Burst, then Rate requests per second.
// Tokens are refilled lazily from elapsed time: no background goroutine.
type TokenBucket struct {
	mu          sync.Mutex
	rate, burst float64
	m           map[string]*bucket
}

func NewTokenBucket(ratePerSec float64, burst int) *TokenBucket {
	return &TokenBucket{rate: ratePerSec, burst: float64(burst), m: map[string]*bucket{}}
}

func (t *TokenBucket) Allow(c string) bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	now := time.Now()
	b := t.m[c]
	if b == nil {
		b = &bucket{tokens: t.burst, last: now}
		t.m[c] = b
	}
	b.tokens = min(t.burst, b.tokens+now.Sub(b.last).Seconds()*t.rate)
	b.last = now
	if b.tokens < 1 {
		return false
	}
	b.tokens--
	return true
}
