package ratelimit

import (
	"time"

	"prototypes/04-rate-limiter/internal/domain"
)

// tokenBucket holds up to `capacity` tokens and gains `perSec` tokens a second.
// A request spends one. Saved-up tokens allow bursts, while the refill rate
// caps the long-term average. Stripe describes using this algorithm.
//
// No timer adds tokens: on each request we work out how many would have been
// added since the last one ("lazy refill"), so idle clients cost nothing.
type tokenBucket struct {
	capacity, perSec, tokens float64
	last                     time.Time
}

func newTokenBucket(s domain.Spec) *tokenBucket {
	return &tokenBucket{capacity: float64(s.Burst), tokens: float64(s.Burst),
		perSec: float64(s.Limit) / s.Window.Seconds()}
}

func (b *tokenBucket) Allow(now time.Time) domain.Decision {
	if now.After(b.last) {
		if !b.last.IsZero() {
			b.tokens = min(b.capacity, b.tokens+now.Sub(b.last).Seconds()*b.perSec)
		}
		b.last = now
	}
	d := domain.Decision{Limit: int(b.capacity)}
	if b.tokens >= 1-1e-9 { // tolerance for floating point rounding
		b.tokens--
		d.Allowed = true
	} else {
		d.RetryAfter = seconds((1 - b.tokens) / b.perSec)
	}
	d.Remaining = max(0, int(b.tokens+1e-9))
	d.Reset = seconds((b.capacity - b.tokens) / b.perSec)
	return d
}

func (b *tokenBucket) Size() int { return 2 } // tokens, last refill

func seconds(s float64) time.Duration { return time.Duration(s * float64(time.Second)) }
