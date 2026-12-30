// Package mobile is the client side of location updates: buffer GPS fixes,
// upload them in batches, and back off exponentially when the server fails.
package mobile

import (
	"math/rand/v2"

	"prototypes/18-maps-navigation/internal/domain"
)

const (
	BatchEvery = 15   // seconds between uploads
	maxBuffer  = 3600 // one hour of fixes; older ones are discarded
	maxBackoff = 60
)

// Batcher is driven by a clock in seconds, so it can be simulated instantly.
type Batcher struct {
	Upload   func([]domain.Sample) error
	buf      []domain.Sample
	nextSend int64
	backoff  int64
	Requests int // upload attempts
	Failures int
}

// Add records a fix and uploads if it is time.
func (b *Batcher) Add(s domain.Sample) {
	if b.nextSend == 0 {
		b.nextSend = s.TS + BatchEvery
	}
	b.buf = append(b.buf, s)
	if len(b.buf) > maxBuffer {
		b.buf = b.buf[1:]
	}
	if s.TS >= b.nextSend {
		b.Flush(s.TS)
	}
}

// Flush sends the buffer. On failure the fixes are kept and the wait doubles
// (1, 2, 4... seconds), plus a random offset ("jitter") so that thousands of
// phones that failed together do not all retry in the same instant.
func (b *Batcher) Flush(now int64) {
	if len(b.buf) == 0 {
		return
	}
	b.Requests++
	if err := b.Upload(b.buf); err != nil {
		b.Failures++
		b.backoff = min(max(1, b.backoff*2), maxBackoff)
		b.nextSend = now + b.backoff + rand.Int64N(b.backoff/2+1)
		return
	}
	b.buf, b.backoff, b.nextSend = b.buf[:0], 0, now+BatchEvery
}

// Pending is the number of fixes not yet acknowledged.
func (b *Batcher) Pending() int { return len(b.buf) }
