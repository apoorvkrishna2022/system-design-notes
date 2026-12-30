// Package repository stores the search tree, so the winning path can be read
// back. A long-running agent would persist it to resume or audit a search.
package repository

import (
	"slices"

	"prototypes/agent-patterns/reasoning/tree-of-thoughts/internal/domain"
)

// Tree is what the search needs.
type Tree interface {
	Add(domain.Node) domain.Node // assigns the ID
	Path(id int) []domain.Node   // root first
	Len() int
}

// Memory stores node ID i at index i-1.
type Memory struct{ nodes []domain.Node }

// NewMemory returns an empty tree.
func NewMemory() *Memory { return &Memory{} }

// Add appends a node.
func (m *Memory) Add(n domain.Node) domain.Node {
	n.ID = len(m.nodes) + 1
	m.nodes = append(m.nodes, n)
	return n
}

// Path follows parent links.
func (m *Memory) Path(id int) []domain.Node {
	var out []domain.Node
	for id > 0 && id <= len(m.nodes) {
		out = append(out, m.nodes[id-1])
		id = m.nodes[id-1].Parent
	}
	slices.Reverse(out)
	return out
}

// Len is the number of nodes.
func (m *Memory) Len() int { return len(m.nodes) }
