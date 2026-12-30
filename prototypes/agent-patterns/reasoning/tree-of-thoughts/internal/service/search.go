// Package service is the Tree of Thoughts search: propose several next
// thoughts, evaluate each, keep the best few, repeat (breadth-first).
package service

import (
	"cmp"
	"context"
	"errors"
	"slices"
	"strconv"
	"strings"

	kit "prototypes/agent-patterns/internal/agentkit"
	"prototypes/agent-patterns/reasoning/tree-of-thoughts/internal/domain"
	"prototypes/agent-patterns/reasoning/tree-of-thoughts/internal/repository"
)

// ErrNoSolution means the beam ran out without reaching the goal.
var ErrNoSolution = errors.New("no solution within this beam")

const maxProposals = 5

// Search holds the dependencies and the beam width.
type Search struct {
	model kit.Model
	tree  repository.Tree
	trace *kit.Trace
	Width int
}

// New builds a search.
func New(m kit.Model, tree repository.Tree, tr *kit.Trace, width int) *Search {
	return &Search{model: m, tree: tree, trace: tr, Width: max(width, 1)}
}

// Solve explores level by level. Every level removes one number, so the depth
// is bounded by the input size.
func (s *Search) Solve(ctx context.Context, numbers []int) ([]domain.Node, error) {
	if len(numbers) < 2 || len(numbers) > 4 {
		return nil, errors.New("need 2 to 4 numbers")
	}
	start := slices.Clone(numbers)
	slices.Sort(start)
	frontier := []domain.Node{s.tree.Add(domain.Node{Numbers: start})}
	seen := map[string]bool{}
	for len(frontier) > 0 {
		var next []domain.Node
		for _, node := range frontier {
			steps, err := s.propose(ctx, node.Numbers)
			if err != nil {
				return nil, err
			}
			for _, step := range steps {
				left, op, err := domain.Apply(node.Numbers, step)
				if err != nil {
					s.trace.Log("", "reject", "%q: %v", step, err)
					continue
				}
				if seen[domain.Key(left)] {
					continue
				}
				seen[domain.Key(left)] = true
				child := domain.Node{Parent: node.ID, Numbers: left, Op: op}
				if len(left) == 1 { // finished: code judges, no model call
					if left[0] == domain.Goal {
						return s.tree.Path(s.tree.Add(child).ID), nil
					}
					continue
				}
				if child.Value, err = s.evaluate(ctx, left); err != nil {
					return nil, err
				}
				next = append(next, s.tree.Add(child))
			}
		}
		slices.SortStableFunc(next, func(a, b domain.Node) int { return cmp.Compare(b.Value, a.Value) })
		frontier = next[:min(s.Width, len(next))]
		for _, n := range frontier {
			s.trace.Log("", "keep", "{%s} after %s (value %.1f)", domain.Key(n.Numbers), n.Op, n.Value)
		}
	}
	return nil, ErrNoSolution
}

func (s *Search) propose(ctx context.Context, numbers []int) ([]string, error) {
	text, err := kit.Ask(ctx, s.model, "propose",
		"Propose next steps for reaching 24, one \"a op b\" per line.", "Numbers: "+domain.Key(numbers))
	if err != nil {
		return nil, err
	}
	lines := strings.Split(strings.TrimSpace(text), "\n")
	return lines[:min(len(lines), maxProposals)], nil
}

// evaluate is the model judging a partial state. It is a heuristic and can be
// wrong, which is why more than one state is kept. Unreadable ratings score 0.
func (s *Search) evaluate(ctx context.Context, numbers []int) (float64, error) {
	text, err := kit.Ask(ctx, s.model, "value",
		"Can these numbers still make 24? Reply with a rating from 0 to 1.", "Numbers: "+domain.Key(numbers))
	if err != nil {
		return 0, err
	}
	v, err := strconv.ParseFloat(strings.TrimSpace(text), 64)
	if err != nil || !(v >= 0 && v <= 1) {
		return 0, nil
	}
	return v, nil
}
