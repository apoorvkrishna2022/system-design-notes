// Package repository stores sessions. In production: an event pipeline.
package repository

import "prototypes/agent-patterns/evals/implicit-feedback/internal/domain"

// Sessions returns the logged sessions.
type Sessions interface{ All() []domain.Session }

// Memory is the in-memory log.
type Memory struct{ s []domain.Session }

// All implements Sessions.
func (m *Memory) All() []domain.Session { return m.s }

// NewMemory builds 20 sessions for each of two variants. Variant B writes long
// flashy answers: accepted often and thumbed up, then mostly rewritten.
func NewMemory() *Memory {
	m := &Memory{}
	const q = "how do I reset my password"
	for i := range 20 {
		a := domain.Session{Variant: "A", Query: q, Answer: "Open settings and choose reset password."}
		if i < 14 {
			a.Accepted, a.Final = true, a.Answer
		} else if i < 17 {
			a.Regenerated = true
		}
		if i == 15 {
			a.Thumb = -1
		}
		b := domain.Session{Variant: "B", Query: q, Answer: "Great question! Passwords matter a lot. Visit your profile area and explore the options."}
		if i < 17 {
			b.Accepted, b.Final = true, b.Answer
			if i >= 5 {
				b.Final = "Settings > Security > Reset."
				b.Next, b.NextAfter = "how can I reset my password??", 40
			}
		}
		if i < 2 {
			b.Thumb = 1
		}
		m.s = append(m.s, a, b)
	}
	return m
}
