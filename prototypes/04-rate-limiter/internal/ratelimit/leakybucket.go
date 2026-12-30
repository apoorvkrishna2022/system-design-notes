package ratelimit

import (
	"time"

	"prototypes/04-rate-limiter/internal/domain"
)

// leakyBucket is a FIFO queue drained at a fixed rate. Requests are not only
// limited but SHAPED: the backend sees one every `interval`, whatever the
// arrival pattern. The price is latency, and a full queue of old requests can
// starve fresh ones.
//
// We store each queued request's departure time in a ring buffer: a fixed array
// where the head chases the tail, so nothing is ever shifted or reallocated.
type leakyBucket struct {
	queue      []time.Time
	head, size int
	interval   time.Duration
	lastDepart time.Time
}

func newLeakyBucket(s domain.Spec) *leakyBucket {
	return &leakyBucket{queue: make([]time.Time, s.Burst), interval: s.Window / time.Duration(s.Limit)}
}

func (b *leakyBucket) Allow(now time.Time) domain.Decision {
	// Drop requests that have already left the queue.
	for b.size > 0 && !b.queue[b.head].After(now) {
		b.head = (b.head + 1) % len(b.queue)
		b.size--
	}
	d := domain.Decision{Limit: len(b.queue)}
	if b.size == len(b.queue) {
		d.RetryAfter = b.queue[b.head].Sub(now)
		d.Reset = b.lastDepart.Sub(now)
		return d
	}
	depart := now
	if next := b.lastDepart.Add(b.interval); !b.lastDepart.IsZero() && next.After(now) {
		depart = next
	}
	b.lastDepart = depart
	b.queue[(b.head+b.size)%len(b.queue)] = depart
	b.size++
	d.Allowed, d.Delay = true, depart.Sub(now)
	d.Remaining = len(b.queue) - b.size
	d.Reset = d.Delay
	return d
}

func (b *leakyBucket) Size() int { return b.size + 1 }
