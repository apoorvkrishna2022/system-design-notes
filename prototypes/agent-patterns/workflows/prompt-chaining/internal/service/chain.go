// Package service is the prompt-chaining pattern: a FIXED sequence of model
// calls, where code (not the model) decides what runs next and checks each
// output with a "gate" before paying for the following step.
package service

import (
	"context"
	"errors"
	"fmt"

	kit "prototypes/agent-patterns/internal/agentkit"
)

// Step is one link of the chain.
type Step struct {
	Name   string
	System string
	// Prompt builds this step's input from the original input and the previous
	// step's output. Each step sees only what it needs: that is what makes each
	// call an easier task than one big prompt.
	Prompt func(input, previous string) string
	// Gate is a programmatic check of the output. Nil accepts anything.
	Gate func(output string) error
}

// Result records one accepted step.
type Result struct {
	Step     string
	Attempts int
	Output   string
}

// ErrGate means a step could not pass its gate, so the chain stopped.
var ErrGate = errors.New("gate failed")

// Chain runs steps in order.
type Chain struct {
	Model       kit.Model
	Trace       *kit.Trace
	Steps       []Step
	MaxAttempts int // per step, default 2
}

// Run returns the accepted results so far, even on failure, so a caller can see
// how far the chain got.
func (c Chain) Run(ctx context.Context, input string) ([]Result, error) {
	max := c.MaxAttempts
	if max <= 0 {
		max = 2
	}
	var done []Result
	previous := ""
	for _, s := range c.Steps {
		prompt := s.Prompt(input, previous)
		var gateErr error
		for attempt := 1; ; attempt++ {
			ask := prompt
			if gateErr != nil { // tell the model exactly what the gate rejected
				ask += "\n\nYour previous answer was rejected: " + gateErr.Error() + ". Fix that."
			}
			out, err := kit.Ask(ctx, c.Model, s.Name, s.System, ask)
			if err != nil {
				return done, fmt.Errorf("step %s: %w", s.Name, err)
			}
			if s.Gate != nil {
				gateErr = s.Gate(out)
			}
			if gateErr == nil {
				c.Trace.Log(s.Name, "gate", "passed on attempt %d", attempt)
				done = append(done, Result{s.Name, attempt, out})
				previous = out
				break
			}
			c.Trace.Log(s.Name, "gate", "REJECTED: %v", gateErr)
			if attempt >= max {
				return done, fmt.Errorf("%w: step %s after %d attempts: %v", ErrGate, s.Name, attempt, gateErr)
			}
		}
	}
	return done, nil
}
