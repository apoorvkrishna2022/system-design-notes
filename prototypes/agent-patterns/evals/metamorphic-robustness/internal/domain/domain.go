// Package domain holds the types of metamorphic testing.
package domain

// Urgency is the classifier's answer; higher is more urgent.
type Urgency int

// The allowed answers.
const (
	Invalid Urgency = iota
	Low
	High
)

func (u Urgency) String() string { return [...]string{"invalid", "low", "high"}[u] }

// Ticket is a seed input with its expected answer.
type Ticket struct {
	Text string
	Want Urgency
}

// Relation says how the answer may change when the input is transformed. No
// label is needed: only the two answers are compared.
type Relation struct {
	Name      string
	Transform func(string) string
	Holds     func(before, after Urgency) bool
}
