// Package repository stores seed inputs. In production: sampled live traffic.
package repository

import "prototypes/agent-patterns/evals/metamorphic-robustness/internal/domain"

// Tickets returns the seeds.
type Tickets interface{ All() []domain.Ticket }

// Memory is an in-memory seed list.
type Memory struct{ t []domain.Ticket }

// All implements Tickets.
func (m *Memory) All() []domain.Ticket { return m.t }

// NewMemory builds the fixtures.
func NewMemory() *Memory {
	return &Memory{t: []domain.Ticket{
		{Text: "Ravi says the checkout is down for all customers.", Want: domain.High},
		{Text: "Please change the colour of the logo when you have time.", Want: domain.Low},
		{Text: "Payments are failing with an error since this morning.", Want: domain.High},
		{Text: "Ravi asks whether there is a dark theme.", Want: domain.Low},
		{Text: "Urgent: nobody can log in.", Want: domain.High},
		{Text: "A small typo on the pricing page.", Want: domain.Low},
	}}
}
