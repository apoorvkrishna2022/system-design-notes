package main

import (
	"errors"
	"sync"
	"time"
)

var ErrOpen = errors.New("circuit open: failing fast")

type State int

const (
	Closed   State = iota // normal: calls flow, outcomes are recorded
	Open                  // tripped: calls rejected without touching the dependency
	HalfOpen              // cool-down over: a few probes decide what happens next
)

func (s State) String() string { return [...]string{"closed", "open", "half-open"}[s] }

// Breaker trips when at least Threshold of the last len(window) calls failed.
type Breaker struct {
	mu        sync.Mutex
	state     State
	window    []bool // ring buffer: true = failure
	pos, n    int
	failures  int
	openedAt  time.Time
	probes    int // half-open probes handed out
	successes int // half-open probes that succeeded
	// gen changes on every transition, so a slow call started in an earlier
	// state cannot influence the current one.
	gen uint64

	Threshold int
	Cooldown  time.Duration
	Probes    int
}

func New(window, threshold, probes int, cooldown time.Duration) *Breaker {
	return &Breaker{window: make([]bool, window), Threshold: threshold, Probes: probes, Cooldown: cooldown}
}

func (b *Breaker) State() State {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.state
}

// Do runs op if the circuit allows it.
func (b *Breaker) Do(op func() error) (err error) {
	gen, err := b.before()
	if err != nil {
		return err
	}
	failed := true // stays true if op panics
	defer func() { b.after(gen, failed) }()
	err = op()
	failed = err != nil
	return err
}

func (b *Breaker) before() (uint64, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.state == Open {
		if time.Since(b.openedAt) < b.Cooldown {
			return 0, ErrOpen
		}
		b.to(HalfOpen)
	}
	if b.state == HalfOpen {
		if b.probes >= b.Probes {
			return 0, ErrOpen // only a trickle reaches a recovering service
		}
		b.probes++
	}
	return b.gen, nil
}

func (b *Breaker) after(gen uint64, failed bool) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if gen != b.gen {
		return
	}
	if b.state == HalfOpen {
		if failed {
			b.to(Open)
		} else if b.successes++; b.successes == b.Probes {
			b.to(Closed)
		}
		return
	}
	if b.n == len(b.window) { // evict the oldest outcome
		if b.window[b.pos] {
			b.failures--
		}
	} else {
		b.n++
	}
	b.window[b.pos] = failed
	b.pos = (b.pos + 1) % len(b.window)
	if failed {
		b.failures++
	}
	if b.failures >= b.Threshold {
		b.to(Open)
	}
}

// to switches state and resets counters. Caller holds mu.
func (b *Breaker) to(s State) {
	b.state = s
	b.gen++
	b.pos, b.n, b.failures, b.probes, b.successes = 0, 0, 0, 0, 0
	clear(b.window)
	if s == Open {
		b.openedAt = time.Now()
	}
}
