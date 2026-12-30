package repository

import (
	"maps"
	"sync"
)

// EventRepository is event tracking (an analytics pipeline in production):
// every state change is counted, answering "how many were sent, opened...".
type EventRepository interface {
	Record(event string)
	// RecordOnce counts an event at most once per notification (opens, clicks).
	RecordOnce(event, id string)
	Snapshot() map[string]int
}

// MemoryEvents is an in-memory EventRepository.
type MemoryEvents struct {
	mu     sync.Mutex
	counts map[string]int
	seen   map[string]bool
}

// NewMemoryEvents returns empty counters.
func NewMemoryEvents() *MemoryEvents {
	return &MemoryEvents{counts: map[string]int{}, seen: map[string]bool{}}
}

func (t *MemoryEvents) Record(event string) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.counts[event]++
}

func (t *MemoryEvents) RecordOnce(event, id string) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if !t.seen[event+"|"+id] {
		t.seen[event+"|"+id] = true
		t.counts[event]++
	}
}

func (t *MemoryEvents) Snapshot() map[string]int {
	t.mu.Lock()
	defer t.mu.Unlock()
	return maps.Clone(t.counts)
}
