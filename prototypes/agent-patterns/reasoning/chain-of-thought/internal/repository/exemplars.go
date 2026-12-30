// Package repository stores the few-shot exemplars. In production this is a
// prompt library or a vector store that picks exemplars similar to the question.
package repository

import "prototypes/agent-patterns/reasoning/chain-of-thought/internal/domain"

// Exemplars is what the service needs from storage.
type Exemplars interface {
	List(limit int) []domain.Exemplar
}

// Memory is the in-memory implementation.
type Memory struct{ items []domain.Exemplar }

// NewMemory copies the given exemplars.
func NewMemory(items ...domain.Exemplar) *Memory {
	return &Memory{items: append([]domain.Exemplar(nil), items...)}
}

// List returns at most limit exemplars.
func (m *Memory) List(limit int) []domain.Exemplar {
	n := min(max(limit, 0), len(m.items))
	return append([]domain.Exemplar(nil), m.items[:n]...)
}

// Default holds one worked example in the format the checker understands.
func Default() *Memory {
	return NewMemory(domain.Exemplar{
		Question: "A crate holds 6 jars. I have 4 crates and break 5 jars. How many are left?",
		Chain:    "Step: 4 * 6 = 24\nStep: 24 - 5 = 19\nAnswer: 19",
	})
}
