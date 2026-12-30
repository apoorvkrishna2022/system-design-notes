// Package domain holds the event history of a workflow. It imports no other
// layer.
package domain

import (
	"encoding/json"
	"errors"
)

// Event records one finished activity. The history of events IS the state: the
// workflow is rebuilt by running its code again and feeding these back.
type Event struct {
	Seq    int             `json:"seq"`
	Name   string          `json:"name"`
	Input  string          `json:"input"` // hash of the activity input
	Result json.RawMessage `json:"result"`
}

var (
	// ErrNondeterminism means replay asked for something other than what is in
	// the history, so the workflow code changed or is not deterministic.
	ErrNondeterminism = errors.New("replay does not match history")
	// ErrCrash is the simulated process death.
	ErrCrash = errors.New("process crashed")
)
