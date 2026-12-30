// Package repository stores what the agent booked: the end state to grade.
package repository

import (
	"maps"
	"slices"
	"sync"

	"prototypes/agent-patterns/evals/multi-turn-simulated-user/internal/domain"
)

// Bookings is the reservation system.
type Bookings interface {
	Add(domain.Facts)
	All() []domain.Facts
}

// Memory is a concurrency-safe Bookings.
type Memory struct {
	mu  sync.Mutex
	all []domain.Facts
}

// Add implements Bookings.
func (m *Memory) Add(f domain.Facts) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.all = append(m.all, maps.Clone(f))
}

// All implements Bookings.
func (m *Memory) All() []domain.Facts {
	m.mu.Lock()
	defer m.mu.Unlock()
	return slices.Clone(m.all)
}
