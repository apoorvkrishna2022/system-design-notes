// Package repository holds the labelled pairs and the questions.
package repository

import (
	"slices"

	"prototypes/agent-patterns/evals/semantic-similarity/internal/domain"
)

// Data is the eval's dataset.
type Data interface {
	Pairs() []domain.Pair
	Questions() []domain.Question
}

// Memory is an in-process Data.
type Memory struct {
	pairs     []domain.Pair
	questions []domain.Question
}

// Pairs returns the human-labelled calibration pairs.
func (m Memory) Pairs() []domain.Pair { return slices.Clone(m.pairs) }

// Questions returns the graded prompts.
func (m Memory) Questions() []domain.Question { return slices.Clone(m.questions) }

// Default is the demo dataset. Half the pairs are traps for word overlap.
func Default() Memory {
	return Memory{
		pairs: []domain.Pair{
			{A: "Refunds are allowed within 30 days.", B: "Refunds are allowed within 30 days of purchase.", Same: true},
			{A: "You can reset your password from the settings page.", B: "From the settings page you can reset your password.", Same: true},
			{A: "The meeting moved to Friday.", B: "The meeting has been moved to Friday.", Same: true},
			{A: "The service is free for students.", B: "Students pay nothing to use it.", Same: true},
			{A: "Restart the router to fix the connection.", B: "Power-cycling your modem usually solves the network issue.", Same: true},
			{A: "Refunds are allowed within 30 days.", B: "Refunds are not allowed within 30 days.", Same: false},
			{A: "The limit is 100 requests per minute.", B: "The limit is 1000 requests per minute.", Same: false},
			{A: "Alice manages Bob.", B: "Bob manages Alice.", Same: false},
			{A: "The service is free for students.", B: "The service is never free for students.", Same: false},
			{A: "The meeting moved to Friday.", B: "Our office serves lunch at noon.", Same: false},
			{A: "Restart the router to fix the connection.", B: "The router has a two year warranty.", Same: false},
			{A: "The service is free for students.", B: "The service closes for students in June.", Same: false},
			{A: "You can reset your password from the settings page.", B: "You can delete your account from the settings page.", Same: false},
		},
		questions: []domain.Question{
			{ID: "cancel", Prompt: "Can I cancel after shipping?", Reference: "No, orders cannot be cancelled after shipping."},
			{ID: "limit", Prompt: "What is the upload limit?", Reference: "The upload limit is 25 MB per file."},
			{ID: "free", Prompt: "Is shipping free?", Reference: "Shipping is free for orders over 50 dollars."},
		},
	}
}
