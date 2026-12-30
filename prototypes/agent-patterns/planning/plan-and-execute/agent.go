// Plan-and-execute: one planner call writes the whole step list, an executor
// works through it one step at a time with a small tool loop, and a final call
// writes the answer from the step results.
package main

import (
	"context"
	"errors"
	"fmt"
	"strings"

	kit "prototypes/agent-patterns/internal/agentkit"
	"prototypes/agent-patterns/planning/internal/planio"
)

// Step is one item of the plan. The planner names the tool so that the program
// can reject an impossible plan before spending anything on it.
type Step struct {
	Goal string `json:"goal"`
	Tool string `json:"tool"`
}

type Plan struct {
	Steps []Step `json:"steps"`
}

var planSchema = kit.Object(map[string]kit.Schema{
	"steps": kit.Array("ordered steps", kit.Object(map[string]kit.Schema{
		"goal": kit.String("what this step must find out"),
		"tool": kit.String("tool this step needs"),
	}, "goal", "tool")),
}, "steps")

const (
	maxSteps     = 6 // longest plan accepted
	maxPlanTries = 2 // the planner may correct an invalid plan once
	maxTurns     = 3 // model calls per executed step
)

// Agent holds what the control flow needs.
type Agent struct {
	Model kit.Model
	Tools *kit.Registry
	Trace *kit.Trace
}

// check validates the plan as a whole, before any step runs.
func (a *Agent) check(p Plan) error {
	if len(p.Steps) == 0 || len(p.Steps) > maxSteps {
		return fmt.Errorf("plan needs 1 to %d steps, got %d", maxSteps, len(p.Steps))
	}
	known := map[string]bool{}
	for _, d := range a.Tools.Defs() {
		known[d.Name] = true
	}
	for i, s := range p.Steps {
		if !known[s.Tool] {
			return fmt.Errorf("step %d uses unknown tool %q", i+1, s.Tool)
		}
	}
	return nil
}

func (a *Agent) plan(ctx context.Context, task string) (Plan, error) {
	var names []string
	for _, d := range a.Tools.Defs() {
		names = append(names, d.Name+": "+d.Description)
	}
	system := `Plan the task. Reply with JSON only: {"steps":[{"goal":"...","tool":"..."}]}. Tools: ` + strings.Join(names, "; ")
	history := []kit.Message{kit.User(task)}
	var last error
	for range maxPlanTries {
		resp, err := a.Model.Complete(ctx, kit.Request{Agent: "planner", System: system, Messages: history})
		if err == nil {
			err = resp.Err()
		}
		if err != nil {
			return Plan{}, err
		}
		var p Plan
		if last = planio.Decode(resp.Message.Text, planSchema, &p); last == nil {
			last = a.check(p)
		}
		if last == nil {
			return p, nil
		}
		a.Trace.Log("", "reject", "%v", last)
		history = append(history, resp.Message, kit.User("Invalid plan: "+last.Error()+". Send a corrected plan."))
	}
	return Plan{}, fmt.Errorf("planner gave no valid plan: %w", last)
}

// execute runs one step. It sees the task, the results so far and only the tool
// the step asked for (least privilege).
func (a *Agent) execute(ctx context.Context, task string, s Step, done []string) (string, error) {
	tools := a.Tools.Subset(s.Tool)
	history := []kit.Message{kit.User(fmt.Sprintf("Task: %s\nResults so far: %s\nDo only this step: %s",
		task, strings.Join(done, " | "), s.Goal))}
	for range maxTurns {
		resp, err := a.Model.Complete(ctx, kit.Request{Agent: "executor", System: "Carry out one step using the tool, then report what you found.", Messages: history, Tools: tools.Defs()})
		if err == nil {
			err = resp.Err()
		}
		if err != nil {
			return "", err
		}
		history = append(history, resp.Message)
		if resp.StopReason != kit.StopToolUse {
			return resp.Message.Text, nil
		}
		history = append(history, kit.Results(tools.ExecuteAll(ctx, resp.Message.ToolCalls)...))
	}
	return "", errors.New("step did not finish within its turn limit")
}

// Run is the whole pattern.
func (a *Agent) Run(ctx context.Context, task string) (string, error) {
	p, err := a.plan(ctx, task)
	if err != nil {
		return "", err
	}
	for i, s := range p.Steps {
		a.Trace.Log("", "plan", "%d. %s (%s)", i+1, s.Goal, s.Tool)
	}
	var done []string
	for i, s := range p.Steps {
		a.Trace.Section("step %d: %s", i+1, s.Goal)
		out, err := a.execute(ctx, task, s, done)
		if err != nil {
			return "", fmt.Errorf("step %d: %w", i+1, err)
		}
		done = append(done, fmt.Sprintf("%s => %s", s.Goal, out))
	}
	return kit.Ask(ctx, a.Model, "answer", "Answer the task from the step results only.",
		"Task: "+task+"\n"+strings.Join(done, "\n"))
}
