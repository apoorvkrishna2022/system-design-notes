// Package repository stores experiment counts.
package repository

import (
	"sync"

	"prototypes/agent-patterns/evals/ab-testing/internal/domain"
)

// Exposures records which variant a user saw and whether it worked. A repeated
// user id must not count twice: the unit of analysis is the user.
type Exposures interface {
	Record(userID, variant string, success bool) bool
	Arm(variant string) domain.Arm
}

// Memory is a concurrency-safe Exposures.
type Memory struct {
	mu   sync.Mutex
	seen map[string]bool
	arms map[string]domain.Arm
}

// NewMemory returns an empty store.
func NewMemory() *Memory { return &Memory{seen: map[string]bool{}, arms: map[string]domain.Arm{}} }

// Record returns false for a user already counted.
func (m *Memory) Record(userID, variant string, success bool) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.seen[userID] {
		return false
	}
	m.seen[userID] = true
	a := m.arms[variant]
	a.Users++
	if success {
		a.Successes++
	}
	m.arms[variant] = a
	return true
}

// Arm returns one variant's counts.
func (m *Memory) Arm(variant string) domain.Arm {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.arms[variant]
}

// Tickets are the request types in the simulated traffic.
func Tickets() []domain.Ticket {
	return []domain.Ticket{
		{ID: "password", Text: "I forgot my password.", Need: "reset link"},
		{ID: "refund", Text: "I want my money back.", Need: "refund form"},
		{ID: "invoice", Text: "Where is my invoice?", Need: "billing page"},
		{ID: "delete", Text: "Delete my account.", Need: "settings"},
	}
}
