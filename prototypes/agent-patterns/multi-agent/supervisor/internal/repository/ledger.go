// Package repository stores the supervisor's ledger, the only memory it has.
package repository

import (
	"slices"
	"sync"

	"prototypes/agent-patterns/multi-agent/supervisor/internal/domain"
)

// Ledger records delegations. In production this is a durable store, so that a
// crashed run can resume without paying for the same work twice.
type Ledger interface {
	Append(domain.Entry)
	Entries() []domain.Entry
}

type memory struct {
	mu      sync.Mutex
	entries []domain.Entry
}

// NewMemory returns an in-memory ledger.
func NewMemory() Ledger { return &memory{} }

func (m *memory) Append(e domain.Entry) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.entries = append(m.entries, e)
}

func (m *memory) Entries() []domain.Entry {
	m.mu.Lock()
	defer m.mu.Unlock()
	return slices.Clone(m.entries)
}
