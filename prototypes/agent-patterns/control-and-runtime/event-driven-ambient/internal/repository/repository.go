// Package repository holds the agent's inbox and its memory of handled events.
package repository

import (
	"slices"
	"sync"

	"prototypes/agent-patterns/control-and-runtime/event-driven-ambient/internal/domain"
)

// Inbox is where items wait for the person.
type Inbox interface {
	Add(domain.Item)
	List() []domain.Item
}

// Processed remembers event IDs so a redelivery is not acted on twice.
type Processed interface {
	// Claim reports true only the first time it sees id.
	Claim(id string) bool
}

// Memory implements both. Production: a table with a unique key on event ID.
type Memory struct {
	mu    sync.Mutex
	items []domain.Item
	seen  map[string]bool
}

// NewMemory is empty.
func NewMemory() *Memory { return &Memory{seen: map[string]bool{}} }

// Add implements Inbox.
func (m *Memory) Add(i domain.Item) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.items = append(m.items, i)
}

// List implements Inbox.
func (m *Memory) List() []domain.Item {
	m.mu.Lock()
	defer m.mu.Unlock()
	return slices.Clone(m.items)
}

// Claim implements Processed.
func (m *Memory) Claim(id string) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.seen[id] {
		return false
	}
	m.seen[id] = true
	return true
}
