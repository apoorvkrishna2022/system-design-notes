// Package repository stores measurements.
package repository

import (
	"slices"
	"strconv"
	"sync"

	"prototypes/agent-patterns/evals/cost-latency-budgets/internal/domain"
)

// Samples is the measurement store. In production these are trace spans in a
// metrics backend.
type Samples interface {
	Add(domain.Sample)
	Of(config string) []domain.Sample
}

// Memory is a concurrency-safe Samples.
type Memory struct {
	mu   sync.Mutex
	rows []domain.Sample
}

// Add stores one measurement.
func (m *Memory) Add(s domain.Sample) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.rows = append(m.rows, s)
}

// Of returns one configuration's measurements.
func (m *Memory) Of(config string) []domain.Sample {
	m.mu.Lock()
	defer m.mu.Unlock()
	return slices.DeleteFunc(slices.Clone(m.rows), func(s domain.Sample) bool { return s.Config != config })
}

// Tasks are twenty small sums.
func Tasks() []domain.Task {
	var out []domain.Task
	for i := range 20 {
		a, b := 100+i*7, 40+i*3
		out = append(out, domain.Task{ID: "q" + strconv.Itoa(i+1), Prompt: "Add " + strconv.Itoa(a) + " and " + strconv.Itoa(b) + ". End with the number.", Want: strconv.Itoa(a + b)})
	}
	return out
}
