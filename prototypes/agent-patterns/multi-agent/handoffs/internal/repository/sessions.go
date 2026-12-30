// Package repository persists sessions between user turns, so the next message
// goes to the agent that was last in charge.
package repository

import (
	"slices"
	"sync"

	"prototypes/agent-patterns/multi-agent/handoffs/internal/domain"
)

// Sessions loads and saves conversations. Production: Redis or a database row.
type Sessions interface {
	Load(id string) (domain.Session, bool)
	Save(domain.Session)
}

type memory struct {
	mu sync.Mutex
	m  map[string]domain.Session
}

// NewMemory returns an in-memory store that copies on the way in and out.
func NewMemory() Sessions { return &memory{m: map[string]domain.Session{}} }

func clone(s domain.Session) domain.Session {
	s.History, s.Path = slices.Clone(s.History), slices.Clone(s.Path)
	return s
}

func (r *memory) Load(id string) (domain.Session, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	s, ok := r.m[id]
	return clone(s), ok
}

func (r *memory) Save(s domain.Session) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.m[s.ID] = clone(s)
}
