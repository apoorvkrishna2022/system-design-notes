// Package repository stores orders (the world the agent changes) and threads
// (what the agent did). Production equivalents are a database and a tracing
// backend that groups traces by session ID.
package repository

import (
	"errors"
	"slices"
	"sync"

	"prototypes/agent-patterns/evals/step-trace-thread/internal/domain"
)

// ErrNoOrder means the ID does not exist.
var ErrNoOrder = errors.New("no such order")

// Orders is the order database.
type Orders interface {
	Get(id string) (domain.Order, error)
	AddRefund(id string, cents int) error
}

// Threads records conversations.
type Threads interface {
	Append(id string, t domain.Trace)
	Get(id string) domain.Thread
}

type orders struct {
	mu sync.Mutex
	m  map[string]domain.Order
}

// NewOrders returns the demo's order database.
func NewOrders() Orders {
	return &orders{m: map[string]domain.Order{"A100": {ID: "A100", Total: 5000}}}
}

func (o *orders) Get(id string) (domain.Order, error) {
	o.mu.Lock()
	defer o.mu.Unlock()
	v, ok := o.m[id]
	if !ok {
		return v, ErrNoOrder
	}
	v.Refunds = slices.Clone(v.Refunds)
	return v, nil
}

// AddRefund refuses to refund more than was paid. Note what it does NOT refuse:
// two partial refunds that are each legal but were only asked for once.
func (o *orders) AddRefund(id string, cents int) error {
	o.mu.Lock()
	defer o.mu.Unlock()
	v, ok := o.m[id]
	if !ok {
		return ErrNoOrder
	}
	if cents <= 0 || cents > v.Total-v.Refunded() {
		return errors.New("refund amount out of range")
	}
	v.Refunds = append(v.Refunds, cents)
	o.m[id] = v
	return nil
}

type threads struct {
	mu sync.Mutex
	m  map[string][]domain.Trace
}

// NewThreads returns an empty conversation store.
func NewThreads() Threads { return &threads{m: map[string][]domain.Trace{}} }

func (s *threads) Append(id string, t domain.Trace) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.m[id] = append(s.m[id], t)
}

func (s *threads) Get(id string) domain.Thread {
	s.mu.Lock()
	defer s.mu.Unlock()
	return domain.Thread{ID: id, Traces: slices.Clone(s.m[id])}
}
