// Package repository stores eval cases.
package repository

import (
	"slices"

	"prototypes/agent-patterns/evals/assertions/internal/domain"
)

// Cases is where the service gets its dataset. In production this is a
// versioned file in git or an eval platform's dataset store.
type Cases interface {
	All() []domain.Case
}

// Memory is a fixed in-process dataset.
type Memory struct{ cases []domain.Case }

// NewMemory copies the cases.
func NewMemory(c ...domain.Case) *Memory { return &Memory{slices.Clone(c)} }

// All returns a copy so graders cannot edit the dataset.
func (m *Memory) All() []domain.Case { return slices.Clone(m.cases) }

// Default is the demo dataset.
func Default() *Memory {
	return NewMemory(
		domain.Case{ID: "capital", Prompt: "Capital of France? Answer with the city only.", Kind: domain.Exact, Want: "Paris"},
		domain.Case{ID: "consent", Prompt: "Can a closed account be reopened? Answer yes or no.", Kind: domain.Exact, Want: "no"},
		domain.Case{ID: "ticket", Prompt: "Reply with the new ticket id only, format TCK- plus 6 digits, for ticket 4821.", Kind: domain.Regex, Want: `TCK-\d{6}`},
		domain.Case{ID: "order", Prompt: `Extract as JSON {"order_id": string, "total": number}: "Order A-17 came to 12.50".`, Kind: domain.Schema},
		domain.Case{ID: "refund", Prompt: `Extract as JSON {"order_id": string, "total": number}: "Refund for order B-9, amount 40".`, Kind: domain.Schema},
	)
}
