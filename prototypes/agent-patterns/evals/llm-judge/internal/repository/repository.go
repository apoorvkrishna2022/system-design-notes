// Package repository stores the cases to grade.
package repository

import (
	"slices"

	"prototypes/agent-patterns/evals/llm-judge/internal/domain"
)

// Cases is the source of replies to grade. In production this is a dataset
// table or a sample of logged traces.
type Cases interface {
	All() []domain.Case
}

type memory []domain.Case

// NewMemory returns an in-memory repository.
func NewMemory(cases ...domain.Case) Cases { return memory(slices.Clone(cases)) }

func (m memory) All() []domain.Case { return slices.Clone(m) }
