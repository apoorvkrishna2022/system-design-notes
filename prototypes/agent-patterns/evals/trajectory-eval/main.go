// Command trajectory-eval grades the path an agent took, not only its answer.
package main

import (
	"context"
	"flag"
	"fmt"
	"os"

	kit "prototypes/agent-patterns/internal/agentkit"

	"prototypes/agent-patterns/evals/trajectory-eval/internal/demo"
)

func main() {
	opts := kit.AddFlags(flag.CommandLine)
	flag.Parse()
	if err := demo.Run(context.Background(), os.Stdout, opts); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}
