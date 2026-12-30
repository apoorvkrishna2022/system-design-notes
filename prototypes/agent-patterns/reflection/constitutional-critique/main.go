// Command constitutional-critique runs the narrated demo of this pattern (see README.md).
package main

import (
	"context"
	"flag"
	"fmt"
	"os"

	kit "prototypes/agent-patterns/internal/agentkit"
	"prototypes/agent-patterns/reflection/constitutional-critique/internal/demo"
)

func main() {
	opts := kit.AddFlags(flag.CommandLine)
	flag.Parse()
	if err := demo.Run(context.Background(), os.Stdout, opts); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}
