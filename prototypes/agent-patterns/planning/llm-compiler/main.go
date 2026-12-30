package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	kit "prototypes/agent-patterns/internal/agentkit"
	"prototypes/agent-patterns/planning/internal/planio"
)

const question = "How many bikes are at the three docks together?"

// slow makes a tool behave like a remote API, so parallelism is visible.
func slow(t kit.Tool, d time.Duration) kit.Tool {
	run := t.Run
	t.Run = func(ctx context.Context, args json.RawMessage) (string, error) {
		select {
		case <-time.After(d):
			return run(ctx, args)
		case <-ctx.Done():
			return "", ctx.Err()
		}
	}
	return t
}

func tools(delay time.Duration) *kit.Registry {
	stock := planio.Lookup("stock", "Bikes at a dock.", map[string]string{"pier": "4", "mill": "9", "park": "2"})
	return kit.NewRegistry(slow(stock, delay), planio.Sum())
}

func plan(third string) string {
	return `{"tasks":[
{"id":1,"tool":"stock","args":["pier"],"deps":[]},
{"id":2,"tool":"stock","args":["mill"],"deps":[]},
{"id":3,"tool":"stock","args":["` + third + `"],"deps":[]},
{"id":4,"tool":"sum","args":["$1","$2","$3"],"deps":[1,2,3]}]}`
}

const cyclic = `{"tasks":[{"id":1,"tool":"sum","args":["$2"],"deps":[2]},{"id":2,"tool":"sum","args":["$1"],"deps":[1]}]}`

func joiner(req kit.Request) (*kit.Response, error) {
	p := strings.TrimSpace(req.Messages[0].Text)
	last := p[strings.LastIndex(p, ": ")+2:]
	if strings.Contains(p, "ERROR: ") {
		return kit.Say("No total: at least one lookup failed.")(req)
	}
	return kit.Say(last + " bikes in total.")(req)
}

func scenario(p string) *kit.Fake {
	return kit.NewFake().On("planner", kit.Say(p)).On("joiner", joiner)
}

func run(ctx context.Context, out io.Writer, opts *kit.Options) error {
	fmt.Fprintln(out, opts.Banner())
	for _, s := range []struct{ name, plan string }{
		{"three lookups in parallel, then a sum", plan("park")},
		{"failure: one lookup fails, its dependents are skipped", plan("moon")},
		{"failure: the planner emits a cycle", cyclic},
	} {
		model, err := opts.Select(scenario(s.plan))
		if err != nil {
			return err
		}
		trace := kit.NewTrace(out)
		budget := kit.NewBudget(kit.Limits{MaxCalls: 2})
		a := &Agent{Model: kit.Traced(kit.Limit(model, budget), trace), Tools: tools(200 * time.Millisecond), Trace: trace}
		trace.Section("%s", s.name)
		answer, st, err := a.Run(ctx, question)
		if err != nil {
			fmt.Fprintln(out, "stopped:", err)
		} else {
			fmt.Fprintf(out, "answer: %s\ntools took %s in parallel; one at a time %s\n", answer,
				st.Elapsed.Round(10*time.Millisecond), st.Serial.Round(10*time.Millisecond))
		}
		fmt.Fprintln(out, "spent:", budget)
		if opts.Live {
			break // the other scenarios are scripted behaviours
		}
	}
	return nil
}

func main() {
	opts := kit.AddFlags(flag.CommandLine)
	flag.Parse()
	if err := run(context.Background(), os.Stdout, opts); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}
