// Package broker is a minimal message broker (stands for Kafka / SQS). Every
// subscriber of a topic gets its own copy of each message. A handler error puts
// the message on the retry path with exponential backoff; after too many
// attempts it lands in the dead-letter queue. Delivery is therefore
// at-least-once, and handlers must be idempotent.
package broker

import (
	"errors"
	"fmt"
	"math/rand/v2"
	"time"

	"prototypes/26-payment-system/internal/sim"
)

const (
	baseBackoff = time.Second
	maxBackoff  = time.Minute
	MaxAttempts = 5
)

// ErrTerminal marks a failure that retrying cannot fix.
var ErrTerminal = errors.New("terminal error")

// RetryAfter is an error carrying a server-specified delay (HTTP Retry-After).
type RetryAfter struct{ D time.Duration }

func (r RetryAfter) Error() string { return fmt.Sprintf("server asked to retry after %v", r.D) }

// Backoff doubles the ceiling on each attempt and picks a random delay in the
// upper half of it. The jitter spreads out clients that failed at the same
// moment so they do not retry in one synchronized wave.
func Backoff(attempt int, rng *rand.Rand) time.Duration {
	ceil := baseBackoff << (attempt - 1)
	if ceil > maxBackoff || ceil <= 0 {
		ceil = maxBackoff
	}
	return ceil/2 + time.Duration(rng.Int64N(int64(ceil/2)+1))
}

// DeadLetter is a message that gave up.
type DeadLetter struct {
	Topic, Subscriber, Msg, Reason string
	Attempts                       int
}

type subscriber struct {
	name    string
	handler func(msg string) error
}

// Broker delivers messages through the simulation scheduler.
type Broker struct {
	sim  *sim.Sim
	rng  *rand.Rand
	subs map[string][]subscriber
	DLQ  []DeadLetter
	Log  func(string, ...any)
}

// Subscribe registers a named consumer of a topic.
func (b *Broker) Subscribe(topic, name string, h func(string) error) {
	b.subs[topic] = append(b.subs[topic], subscriber{name, h})
}

// Publish queues msg for every subscriber.
func (b *Broker) Publish(topic, msg string) {
	for _, s := range b.subs[topic] {
		b.deliver(topic, s, msg, 1, 0)
	}
}

func (b *Broker) deliver(topic string, s subscriber, msg string, attempt int, delay time.Duration) {
	b.sim.After(delay, func() {
		err := s.handler(msg)
		if err == nil {
			return
		}
		if attempt >= MaxAttempts || errors.Is(err, ErrTerminal) {
			b.DLQ = append(b.DLQ, DeadLetter{topic, s.name, msg, err.Error(), attempt})
			b.Log("    [dlq] %s/%s %s after %d attempt(s): %v", topic, s.name, msg, attempt, err)
			return
		}
		d := Backoff(attempt, b.rng)
		var ra RetryAfter
		if errors.As(err, &ra) {
			d = max(d, ra.D)
		}
		b.Log("    [retry] %s/%s %s attempt %d failed (%v); again in %v",
			topic, s.name, msg, attempt, err, d.Round(10*time.Millisecond))
		b.deliver(topic, s, msg, attempt+1, d)
	})
}

// New returns a broker that schedules deliveries on s.
func New(s *sim.Sim, log func(string, ...any)) *Broker {
	return &Broker{sim: s, rng: rand.New(rand.NewPCG(1, 2)), subs: map[string][]subscriber{}, Log: log}
}
