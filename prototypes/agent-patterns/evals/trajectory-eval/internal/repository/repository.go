// Package repository stores recorded runs. In production this is the trace
// store (spans from the agent) that evaluators read later.
package repository

import (
	"slices"
	"sync"

	"prototypes/agent-patterns/evals/trajectory-eval/internal/domain"
)

// Runs saves and lists trajectories.
type Runs interface {
	Save(domain.Run)
	All() []domain.Run
}

// Memory is a concurrency-safe Runs.
type Memory struct {
	mu   sync.Mutex
	runs []domain.Run
}

// Save implements Runs.
func (m *Memory) Save(r domain.Run) {
	m.mu.Lock()
	defer m.mu.Unlock()
	r.Steps = slices.Clone(r.Steps)
	m.runs = append(m.runs, r)
}

// All implements Runs.
func (m *Memory) All() []domain.Run {
	m.mu.Lock()
	defer m.mu.Unlock()
	return slices.Clone(m.runs)
}
