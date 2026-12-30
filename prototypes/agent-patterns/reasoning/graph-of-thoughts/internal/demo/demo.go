// Package demo sorts a list in one shot and then as a graph of thoughts.
package demo

import (
	"context"
	"fmt"
	"io"

	kit "prototypes/agent-patterns/internal/agentkit"
	"prototypes/agent-patterns/reasoning/graph-of-thoughts/internal/domain"
	"prototypes/agent-patterns/reasoning/graph-of-thoughts/internal/repository"
	"prototypes/agent-patterns/reasoning/graph-of-thoughts/internal/service"
)

// Input is split into four chunks of four.
var Input = []int{7, 2, 9, 4, 1, 8, 3, 6, 5, 0, 9, 2, 4, 7, 1, 3}

// Script has three planted mistakes: a lost number in a chunk, a swap and a
// dropped number in merges.
func Script() *kit.Fake {
	return kit.NewFake().
		On("sort",
			kit.Say("2 4 7"), kit.Say("2 4 7 9"), // first candidate loses 9
			kit.Say("1 3 6 8"),
			kit.Say("0 2 5 9"),
			kit.Say("1 3 4 7")).
		On("merge",
			kit.Say("1 2 3 4 7 6 8 9"), // swapped
			kit.Say("0 1 2 3 4 5 7 9"),
			kit.Say("0 1 1 2 2 3 3 4 4 5 6 7 7 8 9")). // one 9 dropped
		On("refine",
			kit.Say("1 2 3 4 6 7 8 9"),
			kit.Say("0 1 1 2 2 3 3 4 4 5 6 7 7 8 9 9"))
}

// Run executes the scenarios.
func Run(ctx context.Context, w io.Writer, opts *kit.Options) error {
	tr := kit.NewTrace(w)
	tr.Section("1. failure: sort everything in one thought")
	one, err := opts.Select(kit.NewFake(kit.Say("0 1 1 2 2 3 4 4 5 6 7 7 8 9 9 9")))
	if err != nil {
		return err
	}
	text, err := kit.Ask(ctx, kit.Traced(one, tr), "direct", "Sort the numbers. Reply with numbers only.", fmt.Sprint(Input))
	if err != nil {
		return err
	}
	var got []int
	for _, c := range text {
		if c >= '0' && c <= '9' { // the demo input is single digits
			got = append(got, int(c-'0'))
		}
	}
	fmt.Fprintf(w, "errors=%d\n", domain.Score(Input, got))

	tr.Section("2. graph of thoughts: split, sort, merge, refine")
	live, err := opts.Select(Script())
	if err != nil {
		return err
	}
	budget := kit.NewBudget(kit.Limits{MaxCalls: 30})
	graph := repository.NewMemory()
	final, err := service.New(kit.Limit(live, budget), graph, tr).Sort(ctx, Input)
	if err != nil {
		fmt.Fprintln(w, "gave up:", err)
	} else {
		fmt.Fprintf(w, "result: %v errors=%d\n", final.Items, final.Errors)
		fmt.Fprintf(w, "lineage of the result: %d thoughts\n", len(graph.Lineage(final.ID)))
	}
	fmt.Fprintln(w, "cost:", budget)
	return nil
}
