// Package repository stores the reference and candidate answers.
package repository

import (
	"prototypes/agent-patterns/evals/text-overlap/internal/domain"
)

// Cases is the gold data the eval reads. In production this is a versioned
// dataset store; here it is in memory so runs are deterministic.
type Cases interface {
	Reference() string
	Candidates() []domain.Case
}

// Memory is the in-process implementation.
type Memory struct{}

// NewMemory returns the fixture repository.
func NewMemory() Memory { return Memory{} }

// Reference is the gold answer.
func (Memory) Reference() string { return "the refund was not approved because the receipt is missing" }

// Candidates are hand-written stand-ins for model outputs.
func (m Memory) Candidates() []domain.Case {
	return []domain.Case{
		{Name: "near copy, meaning flipped", Text: "the refund was approved because the receipt is missing", Truth: "WRONG"},
		{Name: "correct paraphrase", Text: "we rejected your reimbursement since no proof of purchase was attached", Truth: "RIGHT"},
		{Name: "verbatim", Text: m.Reference(), Truth: "RIGHT"},
		{Name: "truncated", Text: "the refund was not", Truth: "INCOMPLETE"},
	}
}
