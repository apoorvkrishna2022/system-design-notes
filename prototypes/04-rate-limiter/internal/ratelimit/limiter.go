// Package ratelimit holds the five algorithms of chapter 4, one per file. Each
// limiter keeps the state of ONE client and receives the time as an argument,
// so tests and demos can replay traffic deterministically.
package ratelimit

import (
	"fmt"
	"time"

	"prototypes/04-rate-limiter/internal/domain"
)

// Limiter is not safe for concurrent use; the repository that owns it locks.
type Limiter interface {
	Allow(now time.Time) domain.Decision
	Size() int // how many numbers of state are being kept
}

// Algorithms lists the names accepted by New.
var Algorithms = []string{"token_bucket", "leaky_bucket", "fixed_window", "sliding_log", "sliding_counter"}

const maxSize = 1_000_000 // bounds the memory one rule can ask for

// New builds a limiter for a quota.
func New(s domain.Spec) (Limiter, error) {
	if s.Burst == 0 {
		s.Burst = s.Limit
	}
	if s.Limit <= 0 || s.Limit > maxSize || s.Burst <= 0 || s.Burst > maxSize || s.Window < time.Millisecond {
		return nil, fmt.Errorf("limit, burst or window out of range")
	}
	switch s.Algorithm {
	case "token_bucket":
		return newTokenBucket(s), nil
	case "leaky_bucket":
		return newLeakyBucket(s), nil
	case "fixed_window":
		return &fixedWindow{limit: s.Limit, window: s.Window}, nil
	case "sliding_log":
		return newSlidingLog(s), nil
	case "sliding_counter":
		return &slidingCounter{limit: s.Limit, window: s.Window}, nil
	}
	return nil, fmt.Errorf("unknown algorithm %q", s.Algorithm)
}
