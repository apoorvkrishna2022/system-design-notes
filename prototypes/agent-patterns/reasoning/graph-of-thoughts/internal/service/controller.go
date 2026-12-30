// Package service runs a fixed graph of operations for sorting: split, sort
// each part (keep the best of k), merge parts pairwise, refine what is wrong.
package service

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"

	kit "prototypes/agent-patterns/internal/agentkit"
	"prototypes/agent-patterns/reasoning/graph-of-thoughts/internal/domain"
	"prototypes/agent-patterns/reasoning/graph-of-thoughts/internal/repository"
)

const (
	maxInput   = 64
	maxRefines = 2
)

// Controller executes the graph of operations.
type Controller struct {
	model     kit.Model
	graph     repository.Graph
	trace     *kit.Trace
	ChunkSize int
	Branches  int // candidates generated per sort
}

// New builds a controller.
func New(m kit.Model, g repository.Graph, tr *kit.Trace) *Controller {
	return &Controller{model: m, graph: g, trace: tr, ChunkSize: 4, Branches: 2}
}

func format(items []int) string {
	return strings.Trim(fmt.Sprint(items), "[]")
}

// parse reads numbers; anything else is ignored and will show up as missing.
func parse(text string) []int {
	var out []int
	for _, f := range strings.Fields(strings.ReplaceAll(text, ",", " ")) {
		if n, err := strconv.Atoi(f); err == nil && len(out) < 2*maxInput {
			out = append(out, n)
		}
	}
	return out
}

// thought makes one model call and adds the scored result to the graph.
func (c *Controller) thought(ctx context.Context, op, prompt string, want []int, parents ...int) (domain.Thought, error) {
	text, err := kit.Ask(ctx, c.model, op, "Reply with the numbers only, separated by spaces.", prompt)
	if err != nil {
		return domain.Thought{}, err
	}
	items := parse(text)
	t, err := c.graph.Add(domain.Thought{Op: op, Items: items, Parents: parents, Errors: domain.Score(want, items)})
	if err == nil {
		c.trace.Log("", op, "thought %d from %v: [%s] errors=%d", t.ID, t.Parents, format(t.Items), t.Errors)
	}
	return t, err
}

// refine asks for a correction while errors remain, keeping only improvements.
func (c *Controller) refine(ctx context.Context, t domain.Thought, want []int) (domain.Thought, error) {
	for i := 0; i < maxRefines && t.Errors > 0; i++ {
		prompt := fmt.Sprintf("Sort exactly these numbers: %s\nThis attempt is wrong: %s", format(want), format(t.Items))
		next, err := c.thought(ctx, "refine", prompt, want, t.ID)
		if err != nil {
			return t, err
		}
		if next.Errors < t.Errors {
			t = next
		}
	}
	return t, nil
}

// Sort runs split -> sort -> merge -> refine and returns the final thought.
// want is carried along so that each vertex is scored against its own inputs.
func (c *Controller) Sort(ctx context.Context, input []int) (domain.Thought, error) {
	if len(input) == 0 || len(input) > maxInput || c.ChunkSize < 1 || c.Branches < 1 {
		return domain.Thought{}, errors.New("bad input size or settings")
	}
	root, err := c.graph.Add(domain.Thought{Op: "input", Items: input})
	if err != nil {
		return root, err
	}
	type part struct {
		best domain.Thought
		want []int
	}
	var parts []part
	for chunk := range slices.Chunk(input, c.ChunkSize) {
		var best domain.Thought
		for i := range c.Branches {
			t, err := c.thought(ctx, "sort", "Sort: "+format(chunk), chunk, root.ID)
			if err != nil {
				return t, err
			}
			if i == 0 || t.Errors < best.Errors {
				best = t
			}
			if best.Errors == 0 {
				break // good enough, save the remaining calls
			}
		}
		if best, err = c.refine(ctx, best, chunk); err != nil {
			return best, err
		}
		parts = append(parts, part{best, chunk})
	}
	for len(parts) > 1 {
		var next []part
		for pair := range slices.Chunk(parts, 2) {
			if len(pair) == 1 {
				next = append(next, pair[0])
				continue
			}
			a, b := pair[0], pair[1]
			want := slices.Concat(a.want, b.want)
			prompt := fmt.Sprintf("Merge the sorted lists: [%s] [%s]", format(a.best.Items), format(b.best.Items))
			t, err := c.thought(ctx, "merge", prompt, want, a.best.ID, b.best.ID)
			if err != nil {
				return t, err
			}
			if t, err = c.refine(ctx, t, want); err != nil {
				return t, err
			}
			next = append(next, part{t, want})
		}
		parts = next
	}
	return parts[0].best, nil
}
