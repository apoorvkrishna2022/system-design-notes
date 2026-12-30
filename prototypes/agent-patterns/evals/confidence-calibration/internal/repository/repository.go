// Package repository generates questions, split in two.
package repository

import (
	"fmt"
	"strconv"

	"prototypes/agent-patterns/evals/confidence-calibration/internal/domain"
)

// Questions gives a calibration split (to fit on) and a held-out test split.
type Questions interface {
	Calibration() []domain.Question
	Test() []domain.Question
}

// Memory generates multiplication questions.
type Memory struct{}

// NewMemory returns the generator.
func NewMemory() Memory { return Memory{} }

func make40(offset int) []domain.Question {
	qs := make([]domain.Question, 40)
	for i := range qs {
		a, b := offset+i, 7+i%9
		qs[i] = domain.Question{Prompt: fmt.Sprintf("%d*%d", a, b), Want: strconv.Itoa(a * b)}
	}
	return qs
}

// Calibration is the fitting split.
func (Memory) Calibration() []domain.Question { return make40(11) }

// Test is the held-out split.
func (Memory) Test() []domain.Question { return make40(111) }
