// Package balancer is a hand-written round-robin load balancer.
package balancer

import (
	"errors"
	"sync"

	"prototypes/01-03-scaled-webapp/internal/domain"
)

// Backend is anything that can be balanced over.
type Backend interface {
	Healthy() bool // the health-check endpoint
}

// LB skips backends that fail their health check and retries once elsewhere if
// a connection is refused.
type LB[B Backend] struct {
	mu       sync.Mutex
	backends []B
	next     int
}

func New[B Backend](b ...B) *LB[B] { return &LB[B]{backends: b} }

func (l *LB[B]) pick() (b B, ok bool) {
	l.mu.Lock()
	defer l.mu.Unlock()
	for range l.backends {
		b = l.backends[l.next%len(l.backends)]
		l.next++
		if b.Healthy() {
			return b, true
		}
	}
	return b, false
}

// Do runs call against a backend.
func (l *LB[B]) Do(call func(B) error) error {
	for try := 0; try < 2; try++ {
		b, ok := l.pick()
		if !ok {
			break
		}
		// Retry only when the request never reached the app; retrying after
		// that could publish a post twice.
		if err := call(b); !errors.Is(err, domain.ErrUnavailable) {
			return err
		}
	}
	return domain.ErrUnavailable
}
