// Package repository stores the thought graph (a DAG). A graph database or a
// workflow engine's state store would play this role in production.
package repository

import (
	"errors"
	"slices"

	"prototypes/agent-patterns/reasoning/graph-of-thoughts/internal/domain"
)

// Graph is what the controller needs.
type Graph interface {
	Add(domain.Thought) (domain.Thought, error) // assigns the ID
	Lineage(id int) []domain.Thought            // the thought and all ancestors, by ID
}

// Memory stores ID i at index i-1. Parents must already exist, so the graph
// cannot contain a cycle.
type Memory struct{ all []domain.Thought }

// NewMemory returns an empty graph.
func NewMemory() *Memory { return &Memory{} }

// Add appends a vertex with its incoming edges.
func (m *Memory) Add(t domain.Thought) (domain.Thought, error) {
	for _, p := range t.Parents {
		if p < 1 || p > len(m.all) {
			return t, errors.New("unknown parent")
		}
	}
	t.ID = len(m.all) + 1
	t.Items, t.Parents = slices.Clone(t.Items), slices.Clone(t.Parents)
	m.all = append(m.all, t)
	return t, nil
}

// Lineage walks the edges backwards, visiting each ancestor once.
func (m *Memory) Lineage(id int) []domain.Thought {
	seen := map[int]bool{}
	var walk func(int)
	walk = func(i int) {
		if i < 1 || i > len(m.all) || seen[i] {
			return
		}
		seen[i] = true
		for _, p := range m.all[i-1].Parents {
			walk(p)
		}
	}
	walk(id)
	var out []domain.Thought
	for _, t := range m.all {
		if seen[t.ID] {
			out = append(out, t)
		}
	}
	return out
}
