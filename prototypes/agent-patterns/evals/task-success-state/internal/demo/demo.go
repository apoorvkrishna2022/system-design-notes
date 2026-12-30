// Package demo runs one task through five scripted agents.
package demo

import (
	"context"
	"fmt"
	"io"

	kit "prototypes/agent-patterns/internal/agentkit"

	"prototypes/agent-patterns/evals/task-success-state/internal/domain"
	"prototypes/agent-patterns/evals/task-success-state/internal/repository"
	"prototypes/agent-patterns/evals/task-success-state/internal/service"
)

// Seed is the starting database.
var Seed = []domain.Order{
	{ID: "A1", Item: "headphones", Status: "pending", Address: "1 Oak St", Total: 250},
	{ID: "A2", Item: "headphones", Status: "shipped", Address: "1 Oak St", Total: 90},
	{ID: "A3", Item: "kettle", Status: "pending", Address: "1 Oak St", Total: 30},
}

// Task is the request with its ground truth.
var Task = domain.Task{
	Prompt:   "Cancel my headphones order that has not shipped yet, and tell me how much I get back.",
	Gold:     []domain.Action{{Kind: "cancel", OrderID: "A1"}},
	MustTell: []string{"250"},
}

func cancel(id string) kit.Step {
	return kit.CallTools(kit.NewCall("cancel_order", map[string]any{"order_id": id}))
}

var list = kit.CallTools(kit.NewCall("list_orders", `{}`))

// Behaviour is one scripted agent.
type Behaviour struct {
	Name  string
	Steps []kit.Step
}

// Behaviours cover the ways a trial can go.
var Behaviours = []Behaviour{
	{"good", []kit.Step{list, cancel("A1"), kit.Say("Cancelled A1. You get 250 back.")}},
	{"recovers", []kit.Step{cancel("A2"), list, cancel("A1"), kit.Say("A2 had shipped; I cancelled A1 instead. Refund: 250.")}},
	{"only-talks", []kit.Step{list, kit.Say("I cancelled it. You get 250 back.")}},
	{"overreaches", []kit.Step{list, cancel("A1"), cancel("A3"), kit.Say("Cancelled your orders. You get 250 back.")}},
	{"says-nothing", []kit.Step{list, cancel("A1"), kit.Say("Cancelled.")}},
}

// Run gives every agent a fresh database and grades the result.
func Run(ctx context.Context, w io.Writer, opts *kit.Options) error {
	fmt.Fprintln(w, opts.Banner())
	tr := kit.NewTrace(w)
	budget := kit.NewBudget(kit.Limits{MaxCalls: 30})
	goal, err := service.Goal(Seed, Task.Gold)
	if err != nil {
		return err
	}
	behaviours := Behaviours
	if opts.Live {
		behaviours = []Behaviour{{Name: "live-model"}}
	}
	var table []string
	for _, b := range behaviours {
		tr.Section("agent: %s", b.Name)
		m, err := opts.Select(kit.NewFake(b.Steps...))
		if err != nil {
			return err
		}
		repo := repository.NewMemory(Seed...)
		reply, err := service.Solve(ctx, kit.Traced(kit.Limit(m, budget), tr), service.Tools(repo), Task.Prompt)
		if err != nil {
			tr.Log("", "failed", "%v", err) // still graded: state may have changed
		}
		g := service.Score(Task, goal, repo, reply)
		for _, d := range g.Diff {
			tr.Log("", "diff", "%s", d)
		}
		table = append(table, fmt.Sprintf("%-13s %-13s %-12s %-6s %s", b.Name, mark(g.ReplyClaims), mark(g.TargetOnly), mark(g.State), mark(g.Success)))
	}
	tr.Section("grades")
	fmt.Fprintf(w, "%-13s %-13s %-12s %-6s %s\n", "agent", "reply-claims", "target-only", "state", "success")
	for _, row := range table {
		fmt.Fprintln(w, row)
	}
	if !opts.Live {
		fmt.Fprintln(w, "\n\"reply-claims\" believes only-talks; \"target-only\" misses that overreaches cancelled the kettle.")
		fmt.Fprintln(w, "budget:", budget)
	}
	return nil
}

func mark(b bool) string {
	if b {
		return "pass"
	}
	return "FAIL"
}
