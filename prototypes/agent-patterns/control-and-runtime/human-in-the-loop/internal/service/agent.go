// Package service is the agent loop with a pause in the middle.
package service

import (
	"context"
	"errors"
	"fmt"

	"prototypes/agent-patterns/control-and-runtime/human-in-the-loop/internal/domain"
	"prototypes/agent-patterns/control-and-runtime/human-in-the-loop/internal/repository"
	kit "prototypes/agent-patterns/internal/agentkit"
)

// Policy says whether a call may run by itself. It is code, not a prompt: the
// model cannot talk its way past it.
type Policy func(kit.ToolCall) (needsApproval bool)

// Agent runs tool calls until one needs a person.
type Agent struct {
	model  kit.Model
	tools  *kit.Registry
	policy Policy
	runs   repository.Runs
}

// New wires the agent to its store.
func New(model kit.Model, tools *kit.Registry, policy Policy, runs repository.Runs) *Agent {
	return &Agent{model, tools, policy, runs}
}

// Outcome is either a final Answer or a paused Run awaiting review.
type Outcome struct {
	Answer  string
	Waiting *domain.Run
}

// Start begins a run.
func (a *Agent) Start(ctx context.Context, id, task string) (Outcome, error) {
	return a.loop(ctx, &domain.Run{ID: id, History: []kit.Message{kit.User(task)}})
}

func (a *Agent) loop(ctx context.Context, run *domain.Run) (Outcome, error) {
	for {
		resp, err := a.model.Complete(ctx, kit.Request{
			System: "You handle refunds. Use the tools.", Messages: run.History, Tools: a.tools.Defs(),
		})
		if err == nil {
			err = resp.Err()
		}
		if err != nil {
			return Outcome{}, err
		}
		run.History = append(run.History, resp.Message)
		if resp.StopReason != kit.StopToolUse {
			return Outcome{Answer: resp.Message.Text}, nil
		}
		calls := resp.Message.ToolCalls
		// Keep the pause simple: a risky call must come alone, so no sibling
		// call is left half done while we wait.
		risky := false
		for _, c := range calls {
			risky = risky || a.policy(c)
		}
		switch {
		case risky && len(calls) == 1:
			run.Call, run.Digest, run.Status = calls[0], domain.Digest(calls[0]), domain.Pending
			if err := a.runs.Save(run); err != nil {
				return Outcome{}, err
			}
			return Outcome{Waiting: run}, nil
		case risky:
			results := make([]kit.ToolResult, len(calls))
			for i, c := range calls {
				results[i] = kit.ToolResult{CallID: c.ID, IsError: true,
					Content: "not run: a call that needs approval must be made on its own"}
			}
			run.History = append(run.History, kit.Results(results...))
		default:
			run.History = append(run.History, kit.Results(a.tools.ExecuteAll(ctx, calls)...))
		}
	}
}

// Decide records a reviewer's answer. Only a pending run can be decided.
func (a *Agent) Decide(id string, d domain.Decision) error {
	run, err := a.runs.Get(id)
	if err != nil {
		return err
	}
	if run.Status != domain.Pending {
		return fmt.Errorf("%w: status %s", domain.ErrState, run.Status)
	}
	run.Status, run.Reviewer, run.Note = domain.Rejected, d.Reviewer, d.Note
	if d.Approve {
		run.Status = domain.Approved
		if d.EditedArgs != nil {
			run.Call.Args = d.EditedArgs
			run.Digest = domain.Digest(run.Call) // the person approves the edit
		}
	}
	return a.runs.Save(&run)
}

// Resume continues a decided run. The status moves to Executed BEFORE the tool
// runs, so a second Resume cannot pay twice. The price: a crash in between
// leaves the action not done and needing a look (at most once). See
// ../durable-execution for the at-least-once alternative.
func (a *Agent) Resume(ctx context.Context, id string) (Outcome, error) {
	run, err := a.runs.Get(id)
	if err != nil {
		return Outcome{}, err
	}
	if run.Status != domain.Approved && run.Status != domain.Rejected {
		return Outcome{}, fmt.Errorf("%w: status %s", domain.ErrState, run.Status)
	}
	if run.Status == domain.Approved && domain.Digest(run.Call) != run.Digest {
		return Outcome{}, domain.ErrTampered
	}
	approved := run.Status == domain.Approved
	run.Status = domain.Executed
	if err := a.runs.Save(&run); err != nil {
		if errors.Is(err, domain.ErrConflict) {
			return Outcome{}, fmt.Errorf("%w: already resumed", domain.ErrState)
		}
		return Outcome{}, err
	}
	var result kit.ToolResult
	if approved {
		result = a.tools.Execute(ctx, run.Call)
		if run.Note != "" {
			result.Content += " (reviewer note: " + run.Note + ")"
		}
	} else {
		result = kit.ToolResult{CallID: run.Call.ID, IsError: true,
			Content: "rejected by " + run.Reviewer + ": " + run.Note}
	}
	run.History = append(run.History, kit.Results(result))
	return a.loop(ctx, &run)
}
