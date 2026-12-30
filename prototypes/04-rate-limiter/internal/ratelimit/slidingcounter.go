package ratelimit

import (
	"math"
	"time"

	"prototypes/04-rate-limiter/internal/domain"
)

// slidingCounter approximates the sliding log with two numbers: this window's
// count and the previous window's. It assumes the previous window's requests
// were evenly spread, so the part still inside the sliding window is
//
//	estimate = previous * (1 - elapsedFraction) + current
//
// Cloudflare's blog post on rate limiting describes this estimate.
type slidingCounter struct {
	limit      int
	window     time.Duration
	start      time.Time
	prev, curr int
}

func (s *slidingCounter) roll(now time.Time) {
	w := now.Truncate(s.window)
	if !w.After(s.start) {
		return
	}
	s.prev = 0
	if w.Sub(s.start) == s.window {
		s.prev = s.curr
	}
	s.start, s.curr = w, 0
}

func (s *slidingCounter) estimate(now time.Time) float64 {
	frac := float64(now.Sub(s.start)) / float64(s.window)
	return float64(s.prev)*(1-min(1, max(0, frac))) + float64(s.curr)
}

func (s *slidingCounter) Allow(now time.Time) domain.Decision {
	s.roll(now)
	est := s.estimate(now)
	d := domain.Decision{Limit: s.limit, Reset: s.start.Add(s.window).Sub(now) + s.window}
	if est+1 <= float64(s.limit)+1e-9 {
		s.curr++
		est++
		d.Allowed = true
	} else {
		d.RetryAfter = s.retryAfter(now)
	}
	d.Remaining = max(0, int(math.Floor(float64(s.limit)-est+1e-9)))
	return d
}

// retryAfter solves prev*(1-f) + curr + 1 <= limit for the window fraction f.
func (s *slidingCounter) retryAfter(now time.Time) time.Duration {
	room := float64(s.limit - s.curr - 1)
	if room >= 0 && s.prev > 0 {
		f := 1 - room/float64(s.prev)
		return max(0, s.start.Add(time.Duration(f*float64(s.window))).Sub(now))
	}
	// This window alone is too full. In the next one today's count becomes
	// "previous" and has to decay until one more request fits.
	wait := s.start.Add(s.window).Sub(now)
	if s.curr > 0 {
		wait += time.Duration(float64(s.window) * max(0, 1-float64(s.limit-1)/float64(s.curr)))
	}
	return wait
}

func (s *slidingCounter) Size() int { return 3 } // start, previous, current
