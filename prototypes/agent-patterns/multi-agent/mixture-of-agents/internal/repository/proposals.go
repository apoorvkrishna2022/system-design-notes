// Package repository stores proposals layer by layer.
package repository

import (
	"slices"
	"sync"

	"prototypes/agent-patterns/multi-agent/mixture-of-agents/internal/domain"
)

// Proposals keeps every layer for inspection.
type Proposals interface {
	Add(domain.Proposal)
	Layer(n int) []domain.Proposal
}

type memory struct {
	mu  sync.Mutex
	all []domain.Proposal
}

// NewMemory returns an empty store.
func NewMemory() Proposals { return &memory{} }

func (m *memory) Add(p domain.Proposal) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.all = append(m.all, p)
}

func (m *memory) Layer(n int) []domain.Proposal {
	m.mu.Lock()
	defer m.mu.Unlock()
	return slices.DeleteFunc(slices.Clone(m.all), func(p domain.Proposal) bool { return p.Layer != n })
}
