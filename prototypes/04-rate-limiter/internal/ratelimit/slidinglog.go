package ratelimit

import (
	"time"

	"prototypes/04-rate-limiter/internal/domain"
	"prototypes/04-rate-limiter/internal/skiplist"
)

// slidingLog remembers the timestamp of every accepted request and counts those
// inside the last window. Exact, but memory grows with the limit: a limit of
// 10,000 per hour means up to 10,000 timestamps per client.
//
// (Variant: rejected requests are not logged, so a client that keeps hammering
// is not locked out forever.)
type slidingLog struct {
	limit  int
	window time.Duration
	log    *skiplist.List // sorted set of timestamps: a Redis ZSET in production
}

func newSlidingLog(s domain.Spec) *slidingLog {
	return &slidingLog{limit: s.Limit, window: s.Window, log: skiplist.New()}
}

func (s *slidingLog) Allow(now time.Time) domain.Decision {
	// ZREMRANGEBYSCORE: forget what has slid out of (now-window, now].
	s.log.RemoveUpTo(now.Add(-s.window).UnixNano())
	d := domain.Decision{Limit: s.limit}
	if s.log.Len() < s.limit {
		s.log.Insert(now.UnixNano())
		d.Allowed = true
	} else if oldest, ok := s.log.Min(); ok {
		d.RetryAfter = time.Unix(0, oldest).Add(s.window).Sub(now)
	}
	d.Remaining = s.limit - s.log.Len()
	if newest, ok := s.log.Max(); ok {
		d.Reset = time.Unix(0, newest).Add(s.window).Sub(now)
	}
	return d
}

func (s *slidingLog) Size() int { return s.log.Len() }
