// Replanning: execute a plan step by step and, when reality disagrees with it,
// ask the planner for a new plan for the REMAINING work. The program, not the
// model, owns the record of what has already happened.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	kit "prototypes/agent-patterns/internal/agentkit"
	"prototypes/agent-patterns/planning/internal/planio"
)

// Action is one step: a tool and its arguments, run without a model call.
type Action struct {
	Tool      string `json:"tool"`
	Warehouse string `json:"warehouse"`
	Qty       int    `json:"qty"`
}

func (a Action) String() string { return fmt.Sprintf("%s(%s, %d)", a.Tool, a.Warehouse, a.Qty) }

type Plan struct {
	Steps  []Action `json:"steps"`
	GiveUp string   `json:"give_up,omitempty"`
}

var planSchema = kit.Object(map[string]kit.Schema{
	"steps": kit.Array("remaining steps", kit.Object(map[string]kit.Schema{
		"tool": kit.String("reserve"), "warehouse": kit.String("warehouse"), "qty": kit.Integer("units"),
	}, "tool", "warehouse", "qty")),
	"give_up": kit.String("why the goal cannot be met"),
}, "steps")

const (
	maxReplans = 3
	maxSteps   = 6
)

var (
	ErrNoProgress = errors.New("replanner repeated a step that already failed")
	ErrGiveUp     = errors.New("planner gave up")
)

type Agent struct {
	Model kit.Model
	Tools *kit.Registry
	Trace *kit.Trace
}

// Outcome is built from tool results only.
type Outcome struct {
	Done    []string
	Replans int
}

func (a *Agent) ask(ctx context.Context, goal string, log []string) (Plan, error) {
	text, err := kit.Ask(ctx, a.Model, "planner",
		`Plan warehouse reservations with tool "reserve". Reply with JSON only: {"steps":[{"tool":"reserve","warehouse":"...","qty":1}]}. Plan only what is still missing. If impossible: {"steps":[],"give_up":"reason"}.`,
		"Goal: "+goal+"\nWhat happened so far:\n"+strings.Join(log, "\n"))
	if err != nil {
		return Plan{}, err
	}
	var p Plan
	if err := planio.Decode(text, planSchema, &p); err != nil {
		return Plan{}, fmt.Errorf("invalid plan: %w", err)
	}
	if len(p.Steps) > maxSteps {
		return Plan{}, fmt.Errorf("plan has %d steps, limit %d", len(p.Steps), maxSteps)
	}
	return p, nil
}

// Run keeps going until the plan is exhausted without a failure.
func (a *Agent) Run(ctx context.Context, goal string) (Outcome, error) {
	var out Outcome
	var log []string
	failed := map[Action]bool{}
	plan, err := a.ask(ctx, goal, []string{"(nothing yet)"})
	for {
		if err != nil {
			return out, err
		}
		if plan.GiveUp != "" {
			return out, fmt.Errorf("%w: %s", ErrGiveUp, plan.GiveUp)
		}
		broke := false
		for _, step := range plan.Steps {
			// Loop guard: retrying an identical failed action cannot help here.
			if failed[step] {
				return out, fmt.Errorf("%w: %s", ErrNoProgress, step)
			}
			args, _ := json.Marshal(map[string]any{"warehouse": step.Warehouse, "qty": step.Qty})
			a.Trace.Log("", "run", "%s", step)
			res := a.Tools.Execute(ctx, kit.ToolCall{Name: step.Tool, Args: args})
			a.Trace.Log("", "observe", "%s", res.Content)
			log = append(log, step.String()+" -> "+res.Content)
			if res.IsError {
				failed[step] = true
				broke = true
				break // the rest of the plan assumed this step worked
			}
			out.Done = append(out.Done, res.Content)
		}
		if !broke {
			return out, nil
		}
		if out.Replans == maxReplans {
			return out, fmt.Errorf("still failing after %d replans", maxReplans)
		}
		out.Replans++
		a.Trace.Section("replan %d", out.Replans)
		plan, err = a.ask(ctx, goal, log)
	}
}
