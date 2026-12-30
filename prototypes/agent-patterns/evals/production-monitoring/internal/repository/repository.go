// Package repository stores traces and the human review queue.
package repository

import (
	"slices"
	"sync"

	"prototypes/agent-patterns/evals/production-monitoring/internal/domain"
)

// Traces stands for a trace store (an observability backend).
type Traces interface {
	Add(domain.Trace)
	Recent() []domain.Trace
}

// Ring keeps the newest traces in fixed memory: the oldest is overwritten.
type Ring struct {
	mu   sync.Mutex
	buf  []domain.Trace
	next int
	full bool
}

// NewRing holds up to size traces.
func NewRing(size int) *Ring { return &Ring{buf: make([]domain.Trace, max(size, 1))} }

// Add stores a trace.
func (r *Ring) Add(t domain.Trace) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.buf[r.next] = t
	r.next = (r.next + 1) % len(r.buf)
	r.full = r.full || r.next == 0
}

// Recent returns traces oldest first.
func (r *Ring) Recent() []domain.Trace {
	r.mu.Lock()
	defer r.mu.Unlock()
	if !r.full {
		return slices.Clone(r.buf[:r.next])
	}
	return append(slices.Clone(r.buf[r.next:]), r.buf[:r.next]...)
}

// Queue holds traces a person should look at. Confirmed failures become new
// golden examples.
type Queue struct {
	mu    sync.Mutex
	items []domain.Trace
}

// Push adds a trace.
func (q *Queue) Push(t domain.Trace) {
	q.mu.Lock()
	defer q.mu.Unlock()
	q.items = append(q.items, t)
}

// All returns the queued traces.
func (q *Queue) All() []domain.Trace {
	q.mu.Lock()
	defer q.mu.Unlock()
	return slices.Clone(q.items)
}
