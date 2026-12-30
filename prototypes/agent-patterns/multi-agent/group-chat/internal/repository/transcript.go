// Package repository stores the one transcript all participants share.
package repository

import (
	"slices"
	"sync"

	"prototypes/agent-patterns/multi-agent/group-chat/internal/domain"
)

// Transcript is append only.
type Transcript interface {
	Append(domain.Turn)
	Turns() []domain.Turn
}

type memory struct {
	mu    sync.Mutex
	turns []domain.Turn
}

// NewMemory returns an empty transcript.
func NewMemory() Transcript { return &memory{} }

func (m *memory) Append(t domain.Turn) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.turns = append(m.turns, t)
}

func (m *memory) Turns() []domain.Turn {
	m.mu.Lock()
	defer m.mu.Unlock()
	return slices.Clone(m.turns)
}
