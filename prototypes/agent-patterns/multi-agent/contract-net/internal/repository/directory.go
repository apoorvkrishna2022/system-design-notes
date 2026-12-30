// Package repository keeps contractors and their track records.
package repository

import (
	"slices"
	"sync"

	"prototypes/agent-patterns/multi-agent/contract-net/internal/domain"
)

// Directory lists contractors and records outcomes.
type Directory interface {
	All() []domain.Contractor
	Record(name string, passed bool)
}

type memory struct {
	mu   sync.Mutex
	list []domain.Contractor
}

// NewMemory registers the contractors.
func NewMemory(c ...domain.Contractor) Directory { return &memory{list: slices.Clone(c)} }

func (m *memory) All() []domain.Contractor {
	m.mu.Lock()
	defer m.mu.Unlock()
	return slices.Clone(m.list)
}

func (m *memory) Record(name string, passed bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for i := range m.list {
		if m.list[i].Name == name {
			m.list[i].Won++
			if passed {
				m.list[i].Passed++
			}
		}
	}
}
