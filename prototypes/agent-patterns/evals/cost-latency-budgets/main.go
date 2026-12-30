// Command cost-latency-budgets is an eval-pattern prototype; see README.md.
package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"time"

	"prototypes/agent-patterns/evals/cost-latency-budgets/internal/demo"
	kit "prototypes/agent-patterns/internal/agentkit"
)

func main() {
	opts := kit.AddFlags(flag.CommandLine)
	flag.Parse()
	clock := &demo.VirtualClock{}
	model, err := opts.Select(demo.Script(clock))
	if err != nil {
		log.Fatal(err)
	}
	now := clock.Now
	if opts.Live {
		now = time.Now
	}
	fmt.Println(opts.Banner())
	if err := demo.Run(context.Background(), os.Stdout, model, now); err != nil {
		log.Fatal(err)
	}
}
