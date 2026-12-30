// Package repository stores human-labelled examples and splits them.
package repository

import (
	"math/rand/v2"
	"slices"

	"prototypes/agent-patterns/evals/judge-calibration/internal/domain"
)

// Labelled is the golden set of human judgments.
type Labelled interface {
	Splits(seed uint64) domain.Splits
}

type memory []domain.Item

// NewMemory returns an in-memory repository.
func NewMemory(items []domain.Item) Labelled { return memory(slices.Clone(items)) }

// Splits is stratified: defects and good replies are each divided 20/40/40, so
// a rare class cannot land entirely in one split by chance.
func (m memory) Splits(seed uint64) domain.Splits {
	rng := rand.New(rand.NewPCG(seed, 0))
	var out domain.Splits
	for _, defect := range []bool{true, false} {
		var class []domain.Item
		for _, it := range m {
			if it.Defect == defect {
				class = append(class, it)
			}
		}
		rng.Shuffle(len(class), func(i, j int) { class[i], class[j] = class[j], class[i] })
		a, b := len(class)*2/10, len(class)*6/10
		out.Train = append(out.Train, class[:a]...)
		out.Dev = append(out.Dev, class[a:b]...)
		out.Test = append(out.Test, class[b:]...)
	}
	return out
}
