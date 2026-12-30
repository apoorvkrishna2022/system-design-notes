// Command tool-use shows the basic function-calling loop and how it survives
// bad tool calls.
package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"os"

	kit "prototypes/agent-patterns/internal/agentkit"
)

func main() {
	opts := kit.AddFlags(flag.CommandLine)
	flag.Parse()
	if err := run(context.Background(), os.Stdout, opts); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

// quoteLast answers with the newest tool result, so the script never states a
// number that the program did not compute.
func quoteLast(req kit.Request) (*kit.Response, error) {
	results := req.Messages[len(req.Messages)-1].ToolResults
	return kit.Say("Here is what the tool returned: " + results[len(results)-1].Content)(req)
}

type scenario struct {
	title, question string
	fake            *kit.Fake
}

func scenarios() []scenario {
	call := func(name string, args any) kit.Step { return kit.CallTools(kit.NewCall(name, args)) }
	stuck := call("lookup_product", map[string]any{"name": "blender"})
	return []scenario{
		{"happy path", "What do 2 kettles cost?", kit.NewFake(
			call("order_total", map[string]any{"name": "kettle", "quantity": 2}), quoteLast)},
		{"bad calls, then self-correction", "What do 2 kettles cost?", kit.NewFake(
			call("delete_catalog", map[string]any{}),                                 // not on the allow-list
			call("order_total", map[string]any{"name": "kettle", "quantity": "two"}), // wrong type
			call("order_total", map[string]any{"name": "kettle", "quantity": 200}),   // right type, bad value
			call("order_total", map[string]any{"name": "kettle", "quantity": 2}), quoteLast)},
		{"stuck in a loop", "Is the blender in stock?", kit.NewFake().Default(stuck)},
	}
}

func run(ctx context.Context, w io.Writer, opts *kit.Options) error {
	fmt.Fprintln(w, opts.Banner())
	trace := kit.NewTrace(w)
	for _, s := range scenarios() {
		model, err := opts.Select(s.fake)
		if err != nil {
			return err
		}
		budget := kit.NewBudget(kit.Limits{MaxCalls: 8})
		trace.Section("%s", s.title)
		answer, err := runAgent(ctx, kit.Traced(kit.Limit(model, budget), trace), shopTools(), s.question)
		if err != nil {
			fmt.Fprintln(w, "stopped:", err)
		} else {
			fmt.Fprintln(w, "answer: ", answer)
		}
		fmt.Fprintln(w, "spent:  ", budget)
	}
	return nil
}
