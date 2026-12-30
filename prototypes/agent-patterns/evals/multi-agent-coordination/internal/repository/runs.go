// Package repository stores the event log. The evaluator only ever reads the
// log, so it can score any run after the fact. In production this is a tracing
// backend.
package repository

import (
	"slices"
	"sync"

	"prototypes/agent-patterns/evals/multi-agent-coordination/internal/domain"
)

// Runs is the store of execution logs.
type Runs interface {
	Append(run string, e domain.Event)
	Finish(run string, turnsOut bool, tokens int)
	Get(run string) domain.Run
}

type memRuns struct {
	mu   sync.Mutex
	runs map[string]*domain.Run
}

// NewRuns returns an in-memory store.
func NewRuns() Runs { return &memRuns{runs: map[string]*domain.Run{}} }

func (m *memRuns) run(name string) *domain.Run {
	if m.runs[name] == nil {
		m.runs[name] = &domain.Run{Name: name}
	}
	return m.runs[name]
}

func (m *memRuns) Append(name string, e domain.Event) {
	m.mu.Lock()
	defer m.mu.Unlock()
	r := m.run(name)
	r.Events = append(r.Events, e)
}

func (m *memRuns) Finish(name string, turnsOut bool, tokens int) {
	m.mu.Lock()
	defer m.mu.Unlock()
	r := m.run(name)
	r.TurnsOut, r.Tokens = turnsOut, tokens
}

func (m *memRuns) Get(name string) domain.Run {
	m.mu.Lock()
	defer m.mu.Unlock()
	r := *m.run(name)
	r.Events = slices.Clone(r.Events)
	return r
}
