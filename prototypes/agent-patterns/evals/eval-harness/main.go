// Command eval-harness runs versioned prompts over a versioned dataset, stores
// each run and compares runs case by case.
package main

import (
	"context"
	"flag"
	"fmt"
	"os"

	"prototypes/agent-patterns/evals/eval-harness/internal/demo"
	"prototypes/agent-patterns/evals/eval-harness/internal/repository"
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

func run(opts *kit.Options) error {
	dir, err := os.MkdirTemp("", "eval-harness-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	return demo.Run(context.Background(), os.Stdout, opts, repository.NewFiles(dir))
}
