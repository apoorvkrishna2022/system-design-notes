// Command counterfactual-fairness is an offline, scripted-model demo of one evaluation pattern.
// Wiring only: repository -> demo (which builds the service). See README.md.
package main

import (
	"context"
	"flag"
	"fmt"
	"os"

	"prototypes/agent-patterns/evals/counterfactual-fairness/internal/demo"
	"prototypes/agent-patterns/evals/counterfactual-fairness/internal/repository"
	kit "prototypes/agent-patterns/internal/agentkit"
)

func main() {
	opts := kit.AddFlags(flag.CommandLine)
	flag.Parse()
	if err := demo.Run(context.Background(), os.Stdout, repository.NewMemory(), opts); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}
