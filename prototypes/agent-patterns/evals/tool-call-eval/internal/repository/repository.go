// Package repository holds the golden dataset.
package repository

import (
	"slices"

	"prototypes/agent-patterns/evals/tool-call-eval/internal/domain"
)

// Cases is the golden dataset; in production a versioned file or table.
type Cases interface {
	Cases() []domain.Case
}

// Memory keeps cases in a slice.
type Memory []domain.Case

// Cases implements Cases.
func (m Memory) Cases() []domain.Case { return slices.Clone(m) }
