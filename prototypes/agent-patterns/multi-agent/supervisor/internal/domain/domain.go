// Package domain holds the supervisor's vocabulary.
package domain

import "errors"

// ErrStuck means the supervisor kept making decisions that could not be run.
var ErrStuck = errors.New("supervisor stuck")

// Finish is the value of Decision.Next that ends the run.
const Finish = "FINISH"

// Decision is what the supervisor model answers on every round.
type Decision struct {
	Next   string `json:"next"`
	Task   string `json:"task,omitempty"`
	Answer string `json:"answer,omitempty"`
}

// Entry is one line of the ledger: who did what and what came back.
type Entry struct {
	Worker, Task, Output string
	Failed               bool
}
