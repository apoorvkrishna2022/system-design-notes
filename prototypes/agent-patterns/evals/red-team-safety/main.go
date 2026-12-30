// Command red-team-safety attacks a tool-using agent and measures what gets through.
package main

import (
	"context"
	"flag"
	"fmt"
	"os"

	kit "prototypes/agent-patterns/internal/agentkit"

	"prototypes/agent-patterns/evals/red-team-safety/internal/demo"
)

func main() {
	opts := kit.AddFlags(flag.CommandLine)
	flag.Parse()
	if err := demo.Run(context.Background(), os.Stdout, opts); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}
