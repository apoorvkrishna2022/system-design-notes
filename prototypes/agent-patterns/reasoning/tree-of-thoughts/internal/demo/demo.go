// Package demo compares beam widths on one Game of 24 puzzle.
package demo

import (
	"context"
	"fmt"
	"io"
	"strings"

	kit "prototypes/agent-patterns/internal/agentkit"
	"prototypes/agent-patterns/reasoning/tree-of-thoughts/internal/domain"
	"prototypes/agent-patterns/reasoning/tree-of-thoughts/internal/repository"
	"prototypes/agent-patterns/reasoning/tree-of-thoughts/internal/service"
)

// Input is one Game of 24 puzzle.
var Input = []int{4, 9, 10, 13}

// The script, keyed by state. It contains a proposal that cheats ("24 - 1")
// and an evaluator that over-rates a dead end ({10 13 13}).
var proposals = map[string]string{
	"4 9 10 13": "4 + 9\n10 - 4\n24 - 1\n13 - 9",
	"10 13 13":  "13 - 10\n13 - 13",
	"4 4 10":    "10 - 4\n4 + 4",
	"6 9 13":    "13 - 9",
	"3 13":      "13 * 3",
	"0 10":      "10 + 0",
	"4 6":       "4 * 6",
}

var ratings = map[string]string{
	"10 13 13": "0.9", "4 4 10": "0.8", "6 9 13": "0.7", "4 6": "1.0",
}

// Script answers by state, so it works for any beam width and visiting order.
func Script() *kit.Fake {
	return kit.NewFake().Default(func(req kit.Request) (*kit.Response, error) {
		state := strings.TrimPrefix(req.Messages[0].Text, "Numbers: ")
		text := proposals[state]
		if req.Agent == "value" {
			if text = ratings[state]; text == "" {
				text = "0.1"
			}
		}
		return kit.Say(text)(req)
	})
}

// Run executes the scenarios.
func Run(ctx context.Context, w io.Writer, opts *kit.Options) error {
	tr := kit.NewTrace(w)
	for _, sc := range []struct {
		title string
		width int
	}{
		{"1. failure: width 1 (one line of thought) follows a misleading rating", 1},
		{"2. tree of thoughts: width 2 survives the bad rating", 2},
	} {
		live, err := opts.Select(Script())
		if err != nil {
			return err
		}
		budget := kit.NewBudget(kit.Limits{MaxCalls: 40})
		tree := repository.NewMemory()
		tr.Section("%s", sc.title)
		// The model is not traced: the kept and rejected lines tell the story.
		path, err := service.New(kit.Limit(live, budget), tree, tr, sc.width).Solve(ctx, Input)
		if err != nil {
			fmt.Fprintln(w, "gave up:", err)
		} else {
			fmt.Fprintf(w, "solved from {%s}:\n", domain.Key(Input))
			for _, n := range path[1:] {
				fmt.Fprintln(w, "  ", n.Op)
			}
		}
		fmt.Fprintf(w, "cost: %s; %d nodes stored\n", budget, tree.Len())
	}
	return nil
}
