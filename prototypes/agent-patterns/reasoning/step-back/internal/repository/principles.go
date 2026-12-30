// Package repository stores the principles the model can step back to. In
// production this is a textbook or policy corpus behind retrieval.
package repository

import (
	"errors"
	"strings"

	"prototypes/agent-patterns/reasoning/step-back/internal/domain"
)

// ErrUnknown means no principle has that name.
var ErrUnknown = errors.New("unknown principle")

// Principles is what the service needs.
type Principles interface {
	Get(name string) (domain.Principle, error)
	Names() []string
}

// Memory keeps principles in a slice, so names list in a stable order.
type Memory []domain.Principle

// Get finds a principle by name.
func (m Memory) Get(name string) (domain.Principle, error) {
	for _, p := range m {
		if p.Name == strings.ToLower(strings.TrimSpace(name)) {
			return p, nil
		}
	}
	return domain.Principle{}, ErrUnknown
}

// Names lists all principles.
func (m Memory) Names() []string {
	var out []string
	for _, p := range m {
		out = append(out, p.Name)
	}
	return out
}

// Default holds three gas laws.
func Default() Memory {
	return Memory{
		{Name: "boyle", Relation: "P is proportional to 1/V", Powers: map[string]int{"V": -1}, Holds: []string{"T", "n"}},
		{Name: "gay-lussac", Relation: "P is proportional to T", Powers: map[string]int{"T": 1}, Holds: []string{"V", "n"}},
		{Name: "ideal-gas", Relation: "P = nRT/V", Powers: map[string]int{"n": 1, "T": 1, "V": -1}},
	}
}
