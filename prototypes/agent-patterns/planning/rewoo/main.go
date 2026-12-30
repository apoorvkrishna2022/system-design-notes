package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	kit "prototypes/agent-patterns/internal/agentkit"
)

// solver quotes the last evidence line, or admits failure if any line failed.
func solver(req kit.Request) (*kit.Response, error) {
	lines := strings.Split(strings.TrimSpace(req.Messages[0].Text), "\n")
	for _, l := range lines {
		if strings.Contains(l, "ERROR: ") {
			return kit.Say("I cannot give a total. Failed evidence: " + l)(req)
		}
	}
	last := lines[len(lines)-1]
	return kit.Say("Total in cents: " + last[strings.LastIndex(last, ": ")+2:])(req)
}

func scenario(plan string) *kit.Fake {
	return kit.NewFake().On("planner", kit.Say(plan)).On("solver", solver)
}

var scenarios = []struct {
	name, task, plan string
}{
	{"two tool results feed a third", "What do an apple and a pear cost together?",
		"#E1 = price[apple]\n#E2 = price[pear]\n#E3 = sum[#E1, #E2]"},
	{"failure: a tool fails and the fixed plan cannot adapt", "What do an apple and a mango cost together?",
		"#E1 = price[apple]\n#E2 = price[mango]\n#E3 = sum[#E1, #E2]"},
	{"failure: plan uses evidence it never produces", "What does an apple cost?",
		"#E1 = sum[#E2, 1]"},
}

func run(ctx context.Context, out io.Writer, opts *kit.Options) error {
	fmt.Fprintln(out, opts.Banner())
	for _, s := range scenarios {
		model, err := opts.Select(scenario(s.plan))
		if err != nil {
			return err
		}
		trace := kit.NewTrace(out)
		budget := kit.NewBudget(kit.Limits{MaxCalls: 2})
		a := &Agent{Model: kit.Traced(kit.Limit(model, budget), trace), Tools: tools(), Trace: trace}
		trace.Section("%s", s.name)
		if answer, err := a.Run(ctx, s.task); err != nil {
			fmt.Fprintln(out, "stopped:", err)
		} else {
			fmt.Fprintln(out, "answer:", answer)
		}
		fmt.Fprintln(out, "spent:", budget)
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
