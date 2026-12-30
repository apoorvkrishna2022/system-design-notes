// Command synthetic-testgen builds a test set from dimensions of variation.
package main

import (
	"context"
	"flag"
	"fmt"
	"os"

	"prototypes/agent-patterns/evals/synthetic-testgen/internal/demo"
	"prototypes/agent-patterns/evals/synthetic-testgen/internal/repository"
	kit "prototypes/agent-patterns/internal/agentkit"
)

func main() {
	opts := kit.AddFlags(flag.CommandLine)
	flag.Parse()
	if err := demo.Run(context.Background(), os.Stdout, opts, repository.NewMemory()); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}
