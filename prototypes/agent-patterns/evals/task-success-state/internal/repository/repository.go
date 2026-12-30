// Package repository holds the orders. Every trial gets a fresh copy, so one
// run can never contaminate the next (in production: a seeded test database or
// a transaction rolled back afterwards).
package repository

import (
	"slices"
	"strings"
	"sync"

	"prototypes/agent-patterns/evals/task-success-state/internal/domain"
)

// Orders is the environment's state.
type Orders interface {
	Get(id string) (domain.Order, error)
	Put(domain.Order) error
	List() []domain.Order // sorted by ID: a snapshot for grading
}

// Memory is an in-memory Orders.
type Memory struct {
	mu sync.RWMutex
	m  map[string]domain.Order
}

// NewMemory seeds a fresh store.
func NewMemory(seed ...domain.Order) *Memory {
	s := &Memory{m: map[string]domain.Order{}}
	for _, o := range seed {
		s.m[o.ID] = o
	}
	return s
}

// Get implements Orders.
func (s *Memory) Get(id string) (domain.Order, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	o, ok := s.m[id]
	if !ok {
		return o, domain.ErrNotFound
	}
	return o, nil
}

// Put updates an existing order.
func (s *Memory) Put(o domain.Order) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.m[o.ID]; !ok {
		return domain.ErrNotFound
	}
	s.m[o.ID] = o
	return nil
}

// List implements Orders.
func (s *Memory) List() []domain.Order {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]domain.Order, 0, len(s.m))
	for _, o := range s.m {
		out = append(out, o)
	}
	slices.SortFunc(out, func(a, b domain.Order) int { return strings.Compare(a.ID, b.ID) })
	return out
}
