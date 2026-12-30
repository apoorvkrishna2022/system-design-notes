// Package service runs stages in a fixed order with a code gate after each one.
package service

import (
	"context"
	"errors"
	"fmt"

	kit "prototypes/agent-patterns/internal/agentkit"
	"prototypes/agent-patterns/multi-agent/internal/agent"
	"prototypes/agent-patterns/multi-agent/sequential-pipeline/internal/repository"
)

// ErrGate means a stage could not produce acceptable output.
var ErrGate = errors.New("gate failed")

// Stage is one agent plus the check its output must pass. The order is decided
// by the programmer, not by a model.
type Stage struct {
	Agent agent.Agent
	Gate  func(input, output string) error
}

// Pipeline feeds each stage the previous stage's output.
type Pipeline struct {
	Model     kit.Model
	Stages    []Stage
	Artifacts repository.Artifacts
	Retries   int // extra attempts per stage
}

// Run returns the last stage's output.
func (p Pipeline) Run(ctx context.Context, run, input string) (string, error) {
	for _, s := range p.Stages {
		if done, ok := p.Artifacts.Get(run, s.Agent.Name); ok {
			input = done
			continue
		}
		out, err := p.stage(ctx, s, input)
		if err != nil {
			return "", err
		}
		p.Artifacts.Put(run, s.Agent.Name, out)
		input = out
	}
	return input, nil
}

func (p Pipeline) stage(ctx context.Context, s Stage, input string) (string, error) {
	prompt, last := input, error(nil)
	for range p.Retries + 1 {
		out, err := agent.Run(ctx, p.Model, s.Agent, prompt)
		if err != nil {
			return "", err
		}
		if last = s.Gate(input, out); last == nil {
			return out, nil
		}
		// Retry with the reason: a blind retry tends to repeat the mistake.
		prompt = fmt.Sprintf("%s\n\nYour previous output was rejected: %v", input, last)
	}
	return "", fmt.Errorf("%w at stage %s: %v", ErrGate, s.Agent.Name, last)
}
