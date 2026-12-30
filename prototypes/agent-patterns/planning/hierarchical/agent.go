// Hierarchical task decomposition, "as needed": try to do a task directly, and
// split it into subtasks only when that fails. Each subtask is handled the same
// way, so the result is a tree whose depth follows the difficulty.
package main

import (
	"context"
	"errors"
	"fmt"
	"strings"

	kit "prototypes/agent-patterns/internal/agentkit"
	"prototypes/agent-patterns/planning/internal/planio"
)

// Node is one task in the tree.
type Node struct {
	Task     string
	Result   string
	Err      string
	Children []*Node
}

const (
	maxDepth    = 3
	maxChildren = 4
	maxNodes    = 12
)

var attemptSchema = kit.Object(map[string]kit.Schema{
	"ok": kit.Boolean("did you complete it"), "result": kit.String("result or reason"),
}, "ok", "result")

var splitSchema = kit.Object(map[string]kit.Schema{
	"subtasks": kit.Array("smaller tasks", kit.String("task")),
}, "subtasks")

type Agent struct {
	Model kit.Model
	Trace *kit.Trace
	nodes int
}

func (a *Agent) ask(ctx context.Context, agent, system, prompt string, s kit.Schema, v any) error {
	text, err := kit.Ask(ctx, a.Model, agent, system, prompt)
	if err != nil {
		return err
	}
	return planio.Decode(text, s, v)
}

// Solve returns the tree even on failure, so the caller can see how far it got.
func (a *Agent) Solve(ctx context.Context, task string) (*Node, error) {
	a.nodes = 0
	return a.solve(ctx, task, 0, map[string]bool{})
}

func (a *Agent) solve(ctx context.Context, task string, depth int, ancestors map[string]bool) (*Node, error) {
	n := &Node{Task: task}
	fail := func(err error) (*Node, error) { n.Err = err.Error(); return n, err }
	if a.nodes++; a.nodes > maxNodes {
		return fail(fmt.Errorf("tree exceeds %d nodes", maxNodes))
	}
	a.Trace.Log("", "task", "%s%s", strings.Repeat("  ", depth), task)

	var try struct {
		OK     bool
		Result string
	}
	if err := a.ask(ctx, "executor", `Do the task if you can do it in one go. Reply JSON {"ok":bool,"result":"..."}.`,
		task, attemptSchema, &try); err != nil {
		return fail(err)
	}
	if try.OK {
		n.Result = try.Result
		return n, nil
	}
	if depth == maxDepth {
		return fail(fmt.Errorf("%q still too hard at depth %d: %s", task, depth, try.Result))
	}

	var split struct{ Subtasks []string }
	if err := a.ask(ctx, "planner", `Split the task into 2-4 strictly smaller tasks. Reply JSON {"subtasks":["..."]}.`,
		task+"\nDirect attempt failed: "+try.Result, splitSchema, &split); err != nil {
		return fail(err)
	}
	if len(split.Subtasks) < 1 || len(split.Subtasks) > maxChildren {
		return fail(fmt.Errorf("split produced %d subtasks, allowed 1..%d", len(split.Subtasks), maxChildren))
	}
	ancestors[key(task)] = true
	defer delete(ancestors, key(task))
	var parts []string
	for _, sub := range split.Subtasks {
		// A "subtask" that restates a task above it would recurse for ever.
		if ancestors[key(sub)] {
			return fail(errors.New("decomposition repeats an ancestor task: " + sub))
		}
		child, err := a.solve(ctx, sub, depth+1, ancestors)
		n.Children = append(n.Children, child)
		if err != nil {
			return fail(err)
		}
		parts = append(parts, sub+": "+child.Result)
	}
	out, err := kit.Ask(ctx, a.Model, "composer", "Combine the subtask results into the result of the parent task.",
		"Parent: "+task+"\n"+strings.Join(parts, "\n"))
	if err != nil {
		return fail(err)
	}
	n.Result = out
	return n, nil
}

func key(s string) string { return strings.Join(strings.Fields(strings.ToLower(s)), " ") }

// Print writes the tree.
func Print(sb *strings.Builder, n *Node, depth int) {
	status := n.Result
	if n.Err != "" {
		status = "FAILED: " + n.Err
	}
	fmt.Fprintf(sb, "%s- %s => %s\n", strings.Repeat("  ", depth), n.Task, strings.ReplaceAll(status, "\n", "; "))
	for _, c := range n.Children {
		Print(sb, c, depth+1)
	}
}
