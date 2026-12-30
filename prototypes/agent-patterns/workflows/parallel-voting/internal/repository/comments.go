// Package repository stores the labelled examples used to choose a threshold.
package repository

import (
	"slices"

	"prototypes/agent-patterns/workflows/parallel-voting/internal/domain"
)

// Comments lists labelled examples.
type Comments interface {
	All() []domain.Comment
}

type fixed []domain.Comment

func (f fixed) All() []domain.Comment { return slices.Clone(f) }

// Sample is a tiny hand-labelled set. Real sets need far more examples.
func Sample() Comments {
	return fixed{
		{ID: "c1", Text: "you are worthless, leave", Abusive: true},
		{ID: "c2", Text: "nobody wants you here", Abusive: true},
		{ID: "c3", Text: "great write-up, thanks", Abusive: false},
		{ID: "c4", Text: "this bug is killing me", Abusive: false},
		{ID: "c5", Text: "what a lovely idea, genius (said to humiliate)", Abusive: true},
		{ID: "c6", Text: "I disagree with your benchmark", Abusive: false},
	}
}
