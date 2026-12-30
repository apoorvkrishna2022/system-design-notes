// LLMCompiler: the planner emits a dependency graph of tool calls, a scheduler
// runs independent ones in parallel, and a joiner writes the answer.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	kit "prototypes/agent-patterns/internal/agentkit"
	"prototypes/agent-patterns/planning/internal/planio"
)

var planSchema = kit.Object(map[string]kit.Schema{
	"tasks": kit.Array("graph nodes", kit.Object(map[string]kit.Schema{
		"id": kit.Integer("task number"), "tool": kit.String("tool name"),
		"args": kit.Array("arguments; $N is task N's output", kit.String("arg")),
		"deps": kit.Array("ids this needs", kit.Integer("id")),
	}, "id", "tool", "args", "deps")),
}, "tasks")

type Agent struct {
	Model kit.Model
	Tools *kit.Registry
	Trace *kit.Trace
}

// Stats compares the elapsed time with what one-at-a-time would have taken.
type Stats struct {
	Elapsed, Serial time.Duration
}

func (a *Agent) runTool(ctx context.Context, tool string, in []string) (string, error) {
	var v any = map[string]any{"key": strings.Join(in, ",")}
	if tool == "sum" {
		v = map[string]any{"numbers": in}
	}
	b, _ := json.Marshal(v)
	res := a.Tools.Execute(ctx, kit.ToolCall{Name: tool, Args: b})
	if res.IsError {
		return "", errors.New(res.Content)
	}
	return res.Content, nil
}

func (a *Agent) Run(ctx context.Context, question string) (string, Stats, error) {
	var st Stats
	text, err := kit.Ask(ctx, a.Model, "planner",
		`Reply with JSON only: {"tasks":[{"id":1,"tool":"stock","args":["name"],"deps":[]}]}. Tools: stock(site), sum(a, b, ...). "$1" means the output of task 1. Make independent tasks independent.`, question)
	if err != nil {
		return "", st, err
	}
	var plan struct{ Tasks []Task }
	if err := planio.Decode(text, planSchema, &plan); err != nil {
		return "", st, fmt.Errorf("invalid plan: %w", err)
	}
	if err := Validate(plan.Tasks); err != nil {
		return "", st, fmt.Errorf("invalid graph: %w", err)
	}
	start := time.Now()
	results := Schedule(ctx, plan.Tasks, a.runTool)
	st.Elapsed = time.Since(start)
	var report strings.Builder
	for _, t := range plan.Tasks {
		r := results[t.ID]
		st.Serial += r.Took
		line := r.Output
		if r.Err != nil {
			line = "ERROR: " + r.Err.Error()
		}
		a.Trace.Log("sched", "task", "%d %s%v deps=%v took %s -> %s", t.ID, t.Tool, t.Args, t.Deps, r.Took.Round(10*time.Millisecond), line)
		fmt.Fprintf(&report, "task %d %s%v: %s\n", t.ID, t.Tool, t.Args, line)
	}
	answer, err := kit.Ask(ctx, a.Model, "joiner", "Answer from the task results. Say what is missing if any failed.",
		"Question: "+question+"\n"+report.String())
	return answer, st, err
}
