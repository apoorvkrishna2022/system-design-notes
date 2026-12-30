// Package repository stores the questions.
package repository

import (
	"fmt"
	"slices"
	"strconv"

	"prototypes/agent-patterns/evals/self-consistency/internal/domain"
)

// Questions is the dataset.
type Questions interface {
	All() []domain.Question
}

// Memory is an in-process Questions.
type Memory []domain.Question

// All returns a copy.
func (m Memory) All() []domain.Question { return slices.Clone(m) }

// Default builds the questions; numeric truths are computed from their inputs.
func Default() Memory {
	price, qty, off := 12, 7, 15
	km, kmh := 150, 60
	return Memory{
		{ID: "basket", Prompt: fmt.Sprintf("%d items at %d each, then %d off the bill. What is due?", qty, price, off), Truth: strconv.Itoa(qty*price - off)},
		{ID: "trip", Prompt: fmt.Sprintf("Minutes to drive %d km at %d km/h?", km, kmh), Truth: strconv.Itoa(km * 60 / kmh)},
		{ID: "founded", Prompt: "In what year was the (fictional) town of Vellmar founded?", Truth: ""},
		{ID: "trick", Prompt: "A bat and a ball cost 110 cents. The bat costs 100 cents more than the ball. Ball price in cents?", Truth: strconv.Itoa((110 - 100) / 2)},
	}
}
