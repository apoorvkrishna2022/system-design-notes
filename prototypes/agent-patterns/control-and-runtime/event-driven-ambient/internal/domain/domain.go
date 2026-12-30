// Package domain holds events and inbox items. It imports no other layer.
package domain

// Event is something that happened; nobody typed a prompt.
type Event struct {
	ID      string // delivery is at-least-once, so IDs repeat
	From    string
	Subject string
}

// Kind is how much the agent wants from its human.
type Kind string

// The three ways an ambient agent reaches a person.
const (
	Notify   Kind = "notify"   // you should know
	Question Kind = "question" // I cannot decide
	Review   Kind = "review"   // I drafted this, approve it
)

// Item is one entry in the agent inbox.
type Item struct {
	EventID string
	Kind    Kind
	Text    string
}
