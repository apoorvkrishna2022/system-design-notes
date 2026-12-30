// Package repository keeps every position ever taken. The history matters: a
// correct answer abandoned in round 2 can still be recovered.
package repository

import (
	"slices"
	"sync"

	"prototypes/agent-patterns/multi-agent/debate/internal/domain"
)

// Rounds stores positions.
type Rounds interface {
	Add(...domain.Position)
	Round(n int) []domain.Position
	All() []domain.Position
}

type memory struct {
	mu  sync.Mutex
	all []domain.Position
}

// NewMemory returns an empty store.
func NewMemory() Rounds { return &memory{} }

func (m *memory) Add(p ...domain.Position) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.all = append(m.all, p...)
}

func (m *memory) All() []domain.Position {
	m.mu.Lock()
	defer m.mu.Unlock()
	return slices.Clone(m.all)
}

func (m *memory) Round(n int) []domain.Position {
	return slices.DeleteFunc(m.All(), func(p domain.Position) bool { return p.Round != n })
}
