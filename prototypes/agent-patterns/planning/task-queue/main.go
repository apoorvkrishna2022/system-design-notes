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

const objective = "publish release notes"

func echo(req kit.Request) (*kit.Response, error) {
	_, t, _ := strings.Cut(req.Messages[0].Text, "Task: ")
	return kit.Say("done: " + t)(req)
}

var none = kit.Say(`{"tasks":[]}`)

func finishing() *kit.Fake {
	return kit.NewFake().
		On("executor", echo, echo, echo).
		On("creator",
			kit.Say(`{"tasks":[{"title":"write draft","priority":1},{"title":"collect changes","priority":2}]}`),
			kit.Say(`{"tasks":[{"title":"Write  Draft","priority":9}]}`), // duplicate
			none).
		On("prioritiser", kit.Say(`{"tasks":[{"title":"collect changes","priority":5},{"title":"write draft","priority":3}]}`))
}

// endless invents two new tasks after every result.
func endless() *kit.Fake {
	n := 0
	more := func(req kit.Request) (*kit.Response, error) {
		n += 2
		return kit.Say(fmt.Sprintf(`{"tasks":[{"title":"polish %d","priority":1},{"title":"polish %d","priority":1}]}`, n-1, n))(req)
	}
	f := kit.NewFake().Default(more)
	for range maxRounds {
		f.On("executor", echo).On("prioritiser", none)
	}
	return f
}

func run(ctx context.Context, out io.Writer, opts *kit.Options) error {
	fmt.Fprintln(out, opts.Banner())
	for _, sc := range []struct {
		name string
		fake *kit.Fake
	}{{"queue drains", finishing()}, {"failure case: the backlog grows for ever", endless()}} {
		model, err := opts.Select(sc.fake)
		if err != nil {
			return err
		}
		trace := kit.NewTrace(out)
		budget := kit.NewBudget(kit.Limits{MaxCalls: 3 * maxRounds})
		a := &Agent{Model: kit.Traced(kit.Limit(model, budget), trace), Queue: newQueue(), Trace: trace}
		trace.Section("%s", sc.name)
		results, err := a.Run(ctx, objective)
		fmt.Fprintf(out, "\n%d tasks executed:\n  %s\n", len(results), strings.Join(results, "\n  "))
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
