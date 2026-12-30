// Command tool-call-eval grades the tool calls a model asks for, comparing two
// naive graders with a structured one.
package main

import (
	"context"
	"flag"
	"fmt"
	"os"

	kit "prototypes/agent-patterns/internal/agentkit"

	"prototypes/agent-patterns/evals/tool-call-eval/internal/demo"
)

func main() {
	opts := kit.AddFlags(flag.CommandLine)
	flag.Parse()
	model, err := opts.Select(demo.Script())
	if err == nil {
		err = demo.Run(context.Background(), os.Stdout, model, opts.Banner())
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}
