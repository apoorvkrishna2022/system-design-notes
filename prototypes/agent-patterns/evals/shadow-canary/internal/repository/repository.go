// Package repository provides traffic and records side effects.
package repository

import (
	"fmt"

	"prototypes/agent-patterns/evals/shadow-canary/internal/domain"
)

// Traffic yields requests. In production: a request mirror or load balancer.
type Traffic interface {
	Take(from, n int) []domain.Request
}

// Outbox records real-world side effects (emails sent).
type Outbox interface {
	Send(user string)
	Count() int
}

// Memory is both, in memory.
type Memory struct{ sent int }

// NewMemory builds it.
func NewMemory() *Memory { return &Memory{} }

// Take generates deterministic traffic; every 7th message is a complaint.
func (m *Memory) Take(from, n int) []domain.Request {
	out := make([]domain.Request, n)
	for i := range out {
		k := from + i
		text := "where is my order"
		if k%7 == 0 {
			text = "this is the third time, I am angry"
		}
		out[i] = domain.Request{User: fmt.Sprintf("user-%d", k), Text: text}
	}
	return out
}

// Send implements Outbox.
func (m *Memory) Send(string) { m.sent++ }

// Count implements Outbox.
func (m *Memory) Count() int { return m.sent }
