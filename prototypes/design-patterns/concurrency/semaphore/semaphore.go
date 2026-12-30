package main

import (
	"context"
	"fmt"
	"sync"
)

// Semaphore hands out up to size permits. A request may take several at once
// (a "weight"), e.g. a big report costs 3 of the 10 database slots.
// Waiters are served in FIFO order so a heavy request cannot be starved by a
// stream of light ones.
type Semaphore struct {
	mu      sync.Mutex
	size    int
	used    int
	waiters []*waiter
}

type waiter struct {
	n     int
	ready chan struct{} // closed when the permits have been granted
}

func NewSemaphore(size int) *Semaphore { return &Semaphore{size: size} }

func (s *Semaphore) Acquire(ctx context.Context, n int) error {
	s.mu.Lock()
	if n <= 0 || n > s.size {
		s.mu.Unlock()
		return fmt.Errorf("invalid weight %d for size %d", n, s.size)
	}
	if len(s.waiters) == 0 && s.used+n <= s.size {
		s.used += n
		s.mu.Unlock()
		return nil
	}
	w := &waiter{n: n, ready: make(chan struct{})}
	s.waiters = append(s.waiters, w)
	s.mu.Unlock()

	select {
	case <-w.ready:
		return nil
	case <-ctx.Done():
		s.mu.Lock()
		defer s.mu.Unlock()
		select {
		case <-w.ready: // granted while we were giving up: hand it back
			s.used -= n
		default:
			for i, x := range s.waiters {
				if x == w {
					s.waiters = append(s.waiters[:i], s.waiters[i+1:]...)
					break
				}
			}
		}
		s.grant() // leaving may unblock whoever queued behind us
		return ctx.Err()
	}
}

func (s *Semaphore) TryAcquire(n int) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.waiters) == 0 && n > 0 && s.used+n <= s.size {
		s.used += n
		return true
	}
	return false
}

func (s *Semaphore) Release(n int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if n <= 0 || n > s.used {
		panic("semaphore: released more than held")
	}
	s.used -= n
	s.grant()
}

// grant wakes waiters from the front while they fit. Caller holds mu.
func (s *Semaphore) grant() {
	for len(s.waiters) > 0 && s.used+s.waiters[0].n <= s.size {
		w := s.waiters[0]
		s.waiters = s.waiters[1:]
		s.used += w.n
		close(w.ready)
	}
}
