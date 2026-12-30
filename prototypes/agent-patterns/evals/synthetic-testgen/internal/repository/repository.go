// Package repository stores the dimensions, chosen by a person who knows where
// the product is likely to fail.
package repository

import "prototypes/agent-patterns/evals/synthetic-testgen/internal/domain"

// Dimensions returns the axes and the rule for impossible combinations.
type Dimensions interface {
	All() []domain.Dimension
	Valid(domain.Tuple) bool
}

// Memory is the in-memory implementation.
type Memory struct{}

// NewMemory builds it.
func NewMemory() Memory { return Memory{} }

// All implements Dimensions.
func (Memory) All() []domain.Dimension {
	return []domain.Dimension{
		{Name: "intent", Values: []string{"refund", "cancel", "invoice"}},
		{Name: "user", Values: []string{"new", "returning", "angry"}},
		{Name: "language", Values: []string{"english", "hinglish"}},
		{Name: "detail", Values: []string{"complete", "missing order id"}},
	}
}

// Valid rejects combinations that cannot happen: a new user has no invoice.
func (Memory) Valid(t domain.Tuple) bool { return !(t[0] == "invoice" && t[1] == "new") }
