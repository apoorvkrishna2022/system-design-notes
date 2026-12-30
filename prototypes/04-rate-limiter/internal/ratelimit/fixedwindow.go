package ratelimit

import (
	"time"

	"prototypes/04-rate-limiter/internal/domain"
)

// fixedWindow counts requests per clock-aligned window. One counter per client,
// but the counter resets all at once: a client can spend a full quota just
// before the boundary and another just after it (twice the limit in an instant).
type fixedWindow struct {
	limit, count int
	window       time.Duration
	start        time.Time
}

func (f *fixedWindow) Allow(now time.Time) domain.Decision {
	if w := now.Truncate(f.window); w.After(f.start) {
		f.start, f.count = w, 0
	}
	reset := f.start.Add(f.window).Sub(now)
	d := domain.Decision{Limit: f.limit, Reset: reset}
	if f.count < f.limit {
		f.count++
		d.Allowed = true
	} else {
		d.RetryAfter = reset
	}
	d.Remaining = f.limit - f.count
	return d
}

func (f *fixedWindow) Size() int { return 2 } // window start, count
