// Package repository stores the corpus and the golden cases. In production
// these are a vector/search index and a versioned dataset.
package repository

import (
	"slices"

	"prototypes/agent-patterns/evals/rag-metrics/internal/domain"
)

// Chunks is the document store a retriever searches.
type Chunks interface {
	All() []domain.Chunk
}

// Cases is the golden dataset.
type Cases interface {
	Cases() []domain.Case
}

// Memory implements both interfaces.
type Memory struct {
	chunks []domain.Chunk
	cases  []domain.Case
}

// NewMemory copies its input so callers cannot mutate the dataset later.
func NewMemory(chunks []domain.Chunk, cases []domain.Case) *Memory {
	return &Memory{chunks: slices.Clone(chunks), cases: slices.Clone(cases)}
}

// All returns every chunk.
func (m *Memory) All() []domain.Chunk { return slices.Clone(m.chunks) }

// Cases returns every golden case.
func (m *Memory) Cases() []domain.Case { return slices.Clone(m.cases) }
