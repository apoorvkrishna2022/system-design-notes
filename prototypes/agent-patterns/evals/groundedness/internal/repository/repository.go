// Package repository stores the labelled cases. In production: a trace store.
package repository

import "prototypes/agent-patterns/evals/groundedness/internal/domain"

// Cases returns the answers to check.
type Cases interface{ All() []domain.Case }

// Memory is a fixed in-memory case list.
type Memory struct{ cases []domain.Case }

// All implements Cases.
func (m *Memory) All() []domain.Case { return m.cases }

// NewMemory builds the fixtures.
func NewMemory() *Memory {
	return &Memory{cases: []domain.Case{{
		Source: "The Basic plan costs 10 dollars per month. Refunds are available within 14 days of purchase. " +
			"The Basic plan does not include phone support. Data is stored in Frankfurt.",
		Claims: []domain.Claim{
			{Text: "The Basic plan costs 10 dollars per month.", Supported: true},
			{Text: "Refunds are available within 30 days of purchase.", Supported: false},
			{Text: "The Basic plan does include phone support.", Supported: false},
			{Text: "Customer data is kept in Frankfurt.", Supported: true},
			{Text: "Data is encrypted with customer keys.", Supported: false},
		},
	}}}
}
