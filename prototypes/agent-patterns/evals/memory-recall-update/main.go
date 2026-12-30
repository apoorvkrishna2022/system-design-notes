// Command memory-recall-update tests whether an agent's memory recalls, updates and forgets.
package main

import (
	"context"
	"flag"
	"fmt"
	"os"

	"prototypes/agent-patterns/evals/memory-recall-update/internal/demo"
	kit "prototypes/agent-patterns/internal/agentkit"
)

func main() {
	opts := kit.AddFlags(flag.CommandLine)
	flag.Parse()
	fmt.Println(opts.Banner())
	if err := demo.Run(context.Background(), os.Stdout, opts); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}
