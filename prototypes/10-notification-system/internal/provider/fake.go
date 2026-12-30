// Package provider fakes the third parties (APNs, FCM, an SMS gateway, an email
// service). They fail the ways real ones do:
//
//   - transient error (overloaded, rate limited): worth retrying;
//   - permanent error (the token or address is dead): retrying is pointless;
//   - lost reply: the message WAS accepted but we never heard back. We must
//     retry, so the only defence against a double message is to send the same
//     idempotency key and hope the receiver uses it.
package provider

import (
	"math/rand/v2"
	"sync"
	"time"

	"prototypes/10-notification-system/internal/domain"
)

// Fake is one pretend provider.
type Fake struct {
	mu        sync.Mutex
	rng       *rand.Rand
	failRate  float64 // chance of a transient error
	lostRate  float64 // chance of accepting and then "timing out"
	latency   time.Duration
	down      bool
	dead      map[string]bool // destinations that answer "unregistered"
	delivered map[string]int  // delivery id -> times the user actually got it
	calls     int
	collapsed int // duplicates suppressed thanks to the idempotency key
	// idempotent says whether the provider deduplicates on our key. Do not
	// assume real providers do; check each one's documentation.
	idempotent bool
}

// Stats is what the provider saw.
type Stats struct{ Calls, Unique, Duplicates, Collapsed int }

// New returns a provider with the given failure probabilities.
func New(failRate, lostRate float64, seed uint64) *Fake {
	return &Fake{
		failRate: failRate, lostRate: lostRate, latency: time.Millisecond,
		rng: rand.New(rand.NewPCG(seed, 1)), dead: map[string]bool{}, delivered: map[string]int{},
	}
}

// Set creates one provider per channel.
func Set(failRate, lostRate float64) map[domain.Channel]*Fake {
	m := map[domain.Channel]*Fake{}
	for i, ch := range domain.AllChannels {
		m[ch] = New(failRate, lostRate, uint64(i)+7)
	}
	return m
}

// Send pretends to deliver d.
func (p *Fake) Send(d domain.Delivery) error {
	p.mu.Lock()
	latency := p.latency
	p.mu.Unlock()
	time.Sleep(latency) // the network round trip, outside the lock

	p.mu.Lock()
	defer p.mu.Unlock()
	p.calls++
	switch {
	case p.down:
		return domain.ErrUnavailable
	case p.rng.Float64() < p.failRate:
		if p.rng.Float64() < 0.2 {
			return &domain.ThrottledError{RetryAfter: 30 * time.Millisecond}
		}
		return domain.ErrUnavailable
	case p.dead[d.To]:
		return domain.ErrUnregistered
	}
	if p.idempotent && p.delivered[d.ID] > 0 {
		p.collapsed++
	} else {
		p.delivered[d.ID]++
	}
	if p.rng.Float64() < p.lostRate {
		return domain.ErrLostReply
	}
	return nil
}

func (p *Fake) set(change func()) {
	p.mu.Lock()
	defer p.mu.Unlock()
	change()
}

// SetDown simulates an outage.
func (p *Fake) SetDown(down bool) { p.set(func() { p.down = down }) }

// SetLatency makes every call slower.
func (p *Fake) SetLatency(d time.Duration) { p.set(func() { p.latency = d }) }

// SetIdempotent turns on duplicate suppression by delivery id.
func (p *Fake) SetIdempotent(on bool) { p.set(func() { p.idempotent = on }) }

// Kill makes one destination answer "unregistered" from now on.
func (p *Fake) Kill(dest string) { p.set(func() { p.dead[dest] = true }) }

// Stats returns the counters.
func (p *Fake) Stats() Stats {
	p.mu.Lock()
	defer p.mu.Unlock()
	s := Stats{Calls: p.calls, Collapsed: p.collapsed}
	for _, n := range p.delivered {
		s.Unique++
		s.Duplicates += n - 1
	}
	return s
}
