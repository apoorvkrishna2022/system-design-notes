package repository

import "sync"

// EventInbox remembers which webhook events were processed.
type EventInbox interface {
	Seen(id string) bool
	Mark(id string)
}

// MemoryInbox stands for a table with the event id as primary key.
type MemoryInbox struct {
	mu   sync.Mutex
	seen map[string]bool
}

var _ EventInbox = (*MemoryInbox)(nil)

// NewMemoryInbox returns an empty inbox.
func NewMemoryInbox() *MemoryInbox { return &MemoryInbox{seen: map[string]bool{}} }

// Seen reports whether id was marked.
func (m *MemoryInbox) Seen(id string) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.seen[id]
}

// Mark records id.
func (m *MemoryInbox) Mark(id string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.seen[id] = true
}
