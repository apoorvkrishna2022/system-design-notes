// Package repository is the blackboard itself.
package repository

import (
	"fmt"
	"slices"
	"sync"

	"prototypes/agent-patterns/multi-agent/blackboard/internal/domain"
)

// Board is the shared state. Entries are written once: a fact that others have
// already built on cannot silently change underneath them.
type Board interface {
	Post(domain.Entry) error
	Get(key string) (domain.Entry, bool)
	Entries() []domain.Entry
}

type memory struct {
	mu      sync.Mutex
	entries []domain.Entry
}

// NewMemory returns an empty board.
func NewMemory() Board { return &memory{} }

func (b *memory) Post(e domain.Entry) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	if slices.ContainsFunc(b.entries, func(x domain.Entry) bool { return x.Key == e.Key }) {
		return fmt.Errorf("key %q is already posted", e.Key)
	}
	b.entries = append(b.entries, e)
	return nil
}

func (b *memory) Get(key string) (domain.Entry, bool) {
	for _, e := range b.Entries() {
		if e.Key == key {
			return e, true
		}
	}
	return domain.Entry{}, false
}

func (b *memory) Entries() []domain.Entry {
	b.mu.Lock()
	defer b.mu.Unlock()
	return slices.Clone(b.entries)
}
