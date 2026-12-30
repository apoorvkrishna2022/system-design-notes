package broker

import (
	"errors"
	"math/rand/v2"
	"testing"
	"time"

	"prototypes/26-payment-system/internal/sim"
)

func TestRetryThenDeadLetter(t *testing.T) {
	s := &sim.Sim{}
	b := New(s, t.Logf)
	calls, ok := 0, 0
	b.Subscribe("x", "bad", func(string) error { calls++; return errors.New("boom") })
	b.Subscribe("x", "good", func(string) error { ok++; return nil })
	b.Publish("x", "m")
	s.Drain()
	if calls != MaxAttempts || ok != 1 || len(b.DLQ) != 1 {
		t.Fatal(calls, ok, b.DLQ)
	}
}

func TestBackoffBounds(t *testing.T) {
	rng := rand.New(rand.NewPCG(1, 1))
	for attempt := 1; attempt < 40; attempt++ {
		if d := Backoff(attempt, rng); d < 500*time.Millisecond || d > time.Minute {
			t.Fatal(attempt, d)
		}
	}
}
