// Command react is a runnable prototype of the react reasoning pattern.
package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"time"

	kit "prototypes/agent-patterns/internal/agentkit"
	"prototypes/agent-patterns/reasoning/react/internal/demo"
)

func main() {
	opts := kit.AddFlags(flag.CommandLine)
	flag.Parse()
	fmt.Println(opts.Banner())

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Minute)
	defer cancel()
	if err := demo.Run(ctx, os.Stdout, opts); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}
