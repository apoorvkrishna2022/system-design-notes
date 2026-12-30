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

const task = "Organise a team offsite"

func fail(reason string) kit.Step { return kit.Say(`{"ok":false,"result":"` + reason + `"}`) }
func done(result string) kit.Step { return kit.Say(`{"ok":true,"result":"` + result + `"}`) }

// compose lists the child results it was given.
func compose(req kit.Request) (*kit.Response, error) {
	lines := strings.Split(req.Messages[0].Text, "\n")[1:]
	return kit.Say(strings.Join(lines, " / "))(req)
}

func good() *kit.Fake {
	return kit.NewFake().
		On("executor", fail("too broad"), done("12 May"), fail("needs venue and food"), done("Lake lodge"), done("vegetarian lunch")).
		On("planner", kit.Say(`{"subtasks":["Pick a date","Book logistics"]}`), kit.Say(`{"subtasks":["Choose a venue","Order food"]}`)).
		On("composer", compose, compose)
}

// runaway "splits" a task into itself.
func runaway() *kit.Fake {
	return kit.NewFake().On("executor", fail("too broad")).
		On("planner", kit.Say(`{"subtasks":["organise a  team OFFSITE"]}`))
}

func run(ctx context.Context, out io.Writer, opts *kit.Options) error {
	fmt.Fprintln(out, opts.Banner())
	for _, sc := range []struct {
		name string
		fake *kit.Fake
	}{{"decompose only what fails", good()}, {"failure case: subtask restates the parent", runaway()}} {
		model, err := opts.Select(sc.fake)
		if err != nil {
			return err
		}
		trace := kit.NewTrace(out)
		budget := kit.NewBudget(kit.Limits{MaxCalls: 3 * maxNodes})
		a := &Agent{Model: kit.Traced(kit.Limit(model, budget), trace), Trace: trace}
		trace.Section("%s", sc.name)
		root, err := a.Solve(ctx, task)
		var sb strings.Builder
		Print(&sb, root, 0)
		fmt.Fprint(out, "\n", sb.String())
		if err != nil {
			fmt.Fprintln(out, "stopped:", err)
		}
		fmt.Fprintln(out, "spent:", budget)
		if opts.Live {
			break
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
