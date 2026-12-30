// Package repository stores the labelled items the panel is measured on.
package repository

import (
	"slices"

	"prototypes/agent-patterns/evals/judge-ensemble/internal/domain"
)

// Items is the golden set.
type Items interface {
	All() []domain.Item
}

type memory []domain.Item

// NewMemory returns an in-memory repository.
func NewMemory(items []domain.Item) Items { return memory(slices.Clone(items)) }

func (m memory) All() []domain.Item { return slices.Clone(m) }
