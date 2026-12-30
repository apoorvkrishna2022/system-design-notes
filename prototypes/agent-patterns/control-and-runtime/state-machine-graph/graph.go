package main

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
)

// End is the pseudo node that finishes a run.
const End = "END"

// Node does one piece of work on the shared state.
type Node[S any] func(ctx context.Context, s *S) error

// Edge picks the next node from the state. Targets lists everything it may
// return, so the graph can be checked before it runs and drawn.
type Edge[S any] struct {
	Targets []string
	Next    func(s *S) string
}

// To is an unconditional edge.
func To[S any](target string) Edge[S] {
	return Edge[S]{[]string{target}, func(*S) string { return target }}
}

// Graph is a state machine: the model works inside nodes, but the code decides
// which transitions exist.
type Graph[S any] struct {
	Start string
	Nodes map[string]Node[S]
	Edges map[string]Edge[S]
}

// ErrStepLimit stops a cycle that never exits.
var ErrStepLimit = errors.New("step limit reached")

// Check finds wiring mistakes before any model call is paid for.
func (g *Graph[S]) Check() error {
	if g.Nodes[g.Start] == nil {
		return fmt.Errorf("start node %q does not exist", g.Start)
	}
	reached := map[string]bool{g.Start: true}
	queue := []string{g.Start}
	canEnd := false
	for len(queue) > 0 {
		name := queue[0]
		queue = queue[1:]
		e, ok := g.Edges[name]
		if !ok || e.Next == nil {
			return fmt.Errorf("node %q has no outgoing edge", name)
		}
		for _, t := range e.Targets {
			if t == End {
				canEnd = true
				continue
			}
			if g.Nodes[t] == nil {
				return fmt.Errorf("edge %s -> %s: no such node", name, t)
			}
			if !reached[t] {
				reached[t] = true
				queue = append(queue, t)
			}
		}
	}
	for _, name := range slices.Sorted(maps.Keys(g.Nodes)) {
		if !reached[name] {
			return fmt.Errorf("node %q is unreachable", name)
		}
	}
	if !canEnd {
		return errors.New("no path to END")
	}
	return nil
}

// Run walks the graph and returns the path taken.
func (g *Graph[S]) Run(ctx context.Context, s *S, maxSteps int) ([]string, error) {
	if err := g.Check(); err != nil {
		return nil, err
	}
	var path []string
	for at := g.Start; at != End; {
		if err := ctx.Err(); err != nil {
			return path, err
		}
		if len(path) >= maxSteps {
			return path, fmt.Errorf("%w (%d)", ErrStepLimit, maxSteps)
		}
		path = append(path, at)
		if err := g.Nodes[at](ctx, s); err != nil {
			return path, fmt.Errorf("node %s: %w", at, err)
		}
		e := g.Edges[at]
		next := e.Next(s)
		if !slices.Contains(e.Targets, next) {
			return path, fmt.Errorf("edge from %s returned undeclared target %q", at, next)
		}
		at = next
	}
	return path, nil
}

// Mermaid renders the topology.
func (g *Graph[S]) Mermaid() string {
	var b strings.Builder
	b.WriteString("flowchart TD\n")
	for _, n := range slices.Sorted(maps.Keys(g.Edges)) {
		for _, t := range g.Edges[n].Targets {
			fmt.Fprintf(&b, "  %s --> %s\n", n, t)
		}
	}
	return b.String()
}
