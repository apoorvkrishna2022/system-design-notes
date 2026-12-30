// Command self-correction measures whether asking a model to reflect helps.
package main

import (
	"context"
	"flag"
	"fmt"
	"os"

	"prototypes/agent-patterns/evals/self-correction/internal/demo"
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
