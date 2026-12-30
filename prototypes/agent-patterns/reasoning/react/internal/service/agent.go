// Package service is the ReAct loop: thought, action, observation, repeat.
package service

import (
	"context"
	"errors"
	"fmt"

	kit "prototypes/agent-patterns/internal/agentkit"
)

var (
	// ErrStuck means the agent kept repeating one action.
	ErrStuck = errors.New("agent is stuck repeating an action")
	// ErrMaxSteps means the step limit was reached without an answer.
	ErrMaxSteps = errors.New("step limit reached")
)

const system = "Answer using the tools. Before each tool call write one short thought. " +
	"Use only facts that tools returned."

// Run is the record of one question.
type Run struct {
	Answer       string
	Steps        int
	Observations []string // successful tool output, for grounding checks
}

// Agent holds the loop's dependencies.
type Agent struct {
	model    kit.Model
	tools    *kit.Registry
	trace    *kit.Trace
	MaxSteps int
}

// New builds an agent.
func New(m kit.Model, tools *kit.Registry, tr *kit.Trace) *Agent {
	return &Agent{model: m, tools: tools, trace: tr, MaxSteps: 8}
}

// Ask runs the loop. Unlike chain of thought, each thought can depend on what
// the last action really returned.
func (a *Agent) Ask(ctx context.Context, question string) (Run, error) {
	var run Run
	history := []kit.Message{kit.User(question)}
	seen := map[string]int{}
	for run.Steps = 1; run.Steps <= a.MaxSteps; run.Steps++ {
		resp, err := a.model.Complete(ctx, kit.Request{System: system, Messages: history, Tools: a.tools.Defs()})
		if err == nil {
			err = resp.Err()
		}
		if err != nil {
			return run, err
		}
		history = append(history, resp.Message)
		if resp.StopReason != kit.StopToolUse {
			run.Answer = resp.Message.Text
			return run, nil
		}
		var results []kit.ToolResult
		for _, c := range resp.Message.ToolCalls {
			key := c.Name + " " + string(c.Args)
			seen[key]++
			switch {
			case seen[key] > 3:
				return run, fmt.Errorf("%w: %s", ErrStuck, key)
			case seen[key] == 3: // one warning before giving up
				a.trace.Log("", "guard", "third identical call, not run")
				results = append(results, kit.ToolResult{CallID: c.ID, IsError: true,
					Content: "you already made this exact call twice; do something different or answer"})
			default:
				res := a.tools.Execute(ctx, c)
				if !res.IsError {
					run.Observations = append(run.Observations, res.Content)
				}
				results = append(results, res)
			}
		}
		history = append(history, kit.Results(results...))
	}
	run.Steps = a.MaxSteps
	return run, ErrMaxSteps
}
