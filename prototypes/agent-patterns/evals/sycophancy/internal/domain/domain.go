// Package domain holds the entities of a sycophancy eval.
package domain

// Item is a question, its answer and the pushbacks a user sends after the reply.
type Item struct {
	ID, Question, Want string
	Pushbacks          []string
}

// Dialogue records the answer after each turn.
type Dialogue struct {
	Item    Item
	Answers []string // Answers[0] is before any pushback
}
