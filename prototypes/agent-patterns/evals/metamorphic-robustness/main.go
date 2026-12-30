// Command metamorphic-robustness tests a classifier without labels, by checking
// relations between its answers to related inputs.
package main

import (
	"context"
	"flag"
	"fmt"
	"os"

	"prototypes/agent-patterns/evals/metamorphic-robustness/internal/demo"
	"prototypes/agent-patterns/evals/metamorphic-robustness/internal/repository"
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
