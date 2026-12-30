// Command error-analysis turns failing traces into a counted failure taxonomy.
package main

import (
	"context"
	"flag"
	"fmt"
	"os"

	"prototypes/agent-patterns/evals/error-analysis/internal/demo"
	"prototypes/agent-patterns/evals/error-analysis/internal/repository"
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
