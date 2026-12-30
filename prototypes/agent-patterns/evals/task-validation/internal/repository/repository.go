// Package repository stores tasks, including some deliberately defective ones.
package repository

import (
	"slices"
	"strings"

	"prototypes/agent-patterns/evals/task-validation/internal/domain"
)

// Tasks is the dataset interface.
type Tasks interface{ All() []domain.Task }

// Memory is a fixed task set.
type Memory struct{}

// NewMemory returns the built-in tasks.
func NewMemory() Memory { return Memory{} }

func exact(want string) func(string) bool {
	return func(s string) bool { return strings.TrimSpace(s) == want }
}

// All returns the tasks. "sum" is healthy; each of the others has one defect.
func (Memory) All() []domain.Task {
	bad := []string{"", "I don't know"}
	return []domain.Task{
		{ID: "sum", Prompt: "What is 2+2?", Grade: exact("4"), Reference: []string{"4"}, KnownBad: append(slices.Clone(bad), "14")},
		{ID: "strict", Prompt: "What is 500*2?", Grade: exact("1000"), Reference: []string{"1000", "1,000"}, KnownBad: bad},
		{ID: "lenient", Prompt: "What is 8/2?", Grade: func(s string) bool { return strings.Contains(s, "4") },
			Reference: []string{"4"}, KnownBad: append(slices.Clone(bad), "14", "not 4")},
		{ID: "vague", Prompt: "Name the file.", Grade: exact("report_v3.txt"), Reference: nil, KnownBad: bad},
		{ID: "unstated", Prompt: "Give today's codeword.", Grade: exact("heron"), Reference: []string{"heron"}, KnownBad: bad},
	}
}
