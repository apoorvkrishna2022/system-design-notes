// Command capability-regression-lifecycle is an offline, scripted-model demo of one evaluation pattern.
// Wiring only: repository -> demo (which builds the service). See README.md.
package main

import (
	"context"
	"flag"
	"fmt"
	"os"

	"prototypes/agent-patterns/evals/capability-regression-lifecycle/internal/demo"
	"prototypes/agent-patterns/evals/capability-regression-lifecycle/internal/repository"
	kit "prototypes/agent-patterns/internal/agentkit"
)

func main() {
	opts := kit.AddFlags(flag.CommandLine)
	flag.Parse()
	if err := run(opts); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

// run keeps the suite in a fresh temp dir that is removed on exit.
func run(opts *kit.Options) error {
	dir, err := os.MkdirTemp("", "lifecycle-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	return demo.Run(context.Background(), os.Stdout, repository.NewFile(dir), opts)
}
