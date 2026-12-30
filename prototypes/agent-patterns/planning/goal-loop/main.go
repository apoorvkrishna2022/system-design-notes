package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"os"

	kit "prototypes/agent-patterns/internal/agentkit"
)

const (
	first  = `{"plan":[{"talk":"keynote","room":1,"slot":1},{"talk":"storage","room":2,"slot":1},{"talk":"queues","room":1,"slot":1}]}`
	second = `{"plan":[{"talk":"keynote","room":1,"slot":1},{"talk":"storage","room":1,"slot":2},{"talk":"queues","room":2,"slot":2},{"talk":"qa","room":1,"slot":2}]}`
	third  = `{"plan":[{"talk":"keynote","room":1,"slot":1},{"talk":"storage","room":1,"slot":2},{"talk":"queues","room":2,"slot":2},{"talk":"qa","room":1,"slot":3}]}`
)

func run(ctx context.Context, out io.Writer, opts *kit.Options) error {
	fmt.Fprintln(out, opts.Banner())
	stuck := kit.Say(first)
	for _, sc := range []struct {
		name string
		fake *kit.Fake
	}{
		{"feedback leads to a verified answer", kit.NewFake(kit.Say(first), kit.Say(second), kit.Say(third))},
		{"failure case: the model insists it is done", kit.NewFake(stuck, stuck)},
	} {
		model, err := opts.Select(sc.fake)
		if err != nil {
			return err
		}
		trace := kit.NewTrace(out)
		budget := kit.NewBudget(kit.Limits{MaxCalls: maxIterations})
		trace.Section("%s", sc.name)
		plan, n, err := Loop(ctx, kit.Traced(kit.Limit(model, budget), trace), trace)
		if err != nil {
			fmt.Fprintf(out, "stopped after %d iterations: %v\n", n, err)
		} else {
			fmt.Fprintf(out, "verified after %d iterations: %v\n", n, plan)
		}
		fmt.Fprintln(out, "spent:", budget)
		if opts.Live {
			break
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
