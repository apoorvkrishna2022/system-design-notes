// Package repository stores the answer pairs to compare.
package repository

import (
	"slices"

	"prototypes/agent-patterns/evals/pairwise-comparison/internal/domain"
)

// Pairs supplies the comparisons. In production: two experiment runs over the
// same dataset, joined on the example ID.
type Pairs interface {
	All() []domain.Pair
}

type memory []domain.Pair

// NewMemory returns an in-memory repository.
func NewMemory(p []domain.Pair) Pairs { return memory(slices.Clone(p)) }

func (m memory) All() []domain.Pair { return slices.Clone(m) }
