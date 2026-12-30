// Command golden-regression-gate is an eval-pattern prototype; see README.md.
package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"

	"prototypes/agent-patterns/evals/golden-regression-gate/internal/demo"
	kit "prototypes/agent-patterns/internal/agentkit"
)

func main() {
	opts := kit.AddFlags(flag.CommandLine)
	flag.Parse()
	model, err := opts.Select(demo.Script())
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(opts.Banner())
	if err := demo.Run(context.Background(), os.Stdout, model); err != nil {
		log.Fatal(err)
	}
}
