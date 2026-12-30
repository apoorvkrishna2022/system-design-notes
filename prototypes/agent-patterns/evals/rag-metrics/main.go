// Command rag-metrics scores a small retrieval-augmented answering pipeline
// with context precision, context recall and faithfulness.
package main

import (
	"context"
	"flag"
	"fmt"
	"os"

	kit "prototypes/agent-patterns/internal/agentkit"

	"prototypes/agent-patterns/evals/rag-metrics/internal/demo"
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
