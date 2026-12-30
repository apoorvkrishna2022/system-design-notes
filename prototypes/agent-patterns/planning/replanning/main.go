package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"os"

	kit "prototypes/agent-patterns/internal/agentkit"
)

const goal = "Reserve 50 units in total from warehouses north, south and east."

func levels() map[string]int { return map[string]int{"north": 30, "south": 5, "east": 40} }

// recovering is wrong about south's stock at first and adapts.
func recovering() *kit.Fake {
	return kit.NewFake(
		kit.Say(`{"steps":[{"tool":"reserve","warehouse":"north","qty":30},{"tool":"reserve","warehouse":"south","qty":20}]}`),
		kit.Say(`{"steps":[{"tool":"reserve","warehouse":"south","qty":5},{"tool":"reserve","warehouse":"east","qty":15}]}`),
	)
}

// stubborn keeps sending the plan that just failed.
func stubborn() *kit.Fake {
	same := kit.Say(`{"steps":[{"tool":"reserve","warehouse":"south","qty":20}]}`)
	return kit.NewFake(same, same)
}

func run(ctx context.Context, out io.Writer, opts *kit.Options) error {
	fmt.Fprintln(out, opts.Banner())
	for _, sc := range []struct {
		name string
		fake *kit.Fake
	}{{"recovers from a stale plan", recovering()}, {"failure case: replanner repeats itself", stubborn()}} {
		model, err := opts.Select(sc.fake)
		if err != nil {
			return err
		}
		trace := kit.NewTrace(out)
		budget := kit.NewBudget(kit.Limits{MaxCalls: maxReplans + 1})
		repo := newStock(levels())
		a := &Agent{Model: kit.Traced(kit.Limit(model, budget), trace), Tools: kit.NewRegistry(reserveTool(repo)), Trace: trace}
		trace.Section("%s", sc.name)
		res, err := a.Run(ctx, goal)
		if err != nil {
			fmt.Fprintf(out, "stopped: %v\n", err)
		}
		// Verify against the repository, not against what the model said.
		fmt.Fprintf(out, "reserved %d of 50 units, %d replans, %s\n", repo.Reserved(), res.Replans, budget)
		if opts.Live {
			break // the second scenario is a scripted behaviour
		}
	}
	return nil
}

func main() {
	opts := kit.AddFlags(flag.CommandLine)
	flag.Parse()
	if err := run(context.Background(), os.Stdout, opts); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}
