package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	kit "prototypes/agent-patterns/internal/agentkit"
	"prototypes/agent-patterns/planning/internal/planio"
)

const task = "How many seats do rooms Ash and Birch have together?"

func tools() *kit.Registry {
	return kit.NewRegistry(
		planio.Lookup("room_seats", "Seats in a room, by room name.", map[string]string{"Ash": "12", "Birch": "30"}),
		planio.Sum(),
	)
}

// lastResult quotes the newest tool result, so the scripted executor reports
// what the tool really returned rather than a number typed into the script.
func lastResult(req kit.Request) (*kit.Response, error) {
	m := req.Messages[len(req.Messages)-1]
	return kit.Say(m.ToolResults[0].Content)(req)
}

func script() *kit.Fake {
	return kit.NewFake().
		On("planner",
			// Failure case: a plan that needs a tool which does not exist.
			kit.Say(`{"steps":[{"goal":"email facilities","tool":"send_email"}]}`),
			kit.Say(`{"steps":[{"goal":"seats in Ash","tool":"room_seats"},{"goal":"seats in Birch","tool":"room_seats"},{"goal":"add them","tool":"sum"}]}`)).
		On("executor",
			kit.CallTools(kit.NewCall("room_seats", map[string]any{"key": "Ash"})), lastResult,
			kit.CallTools(kit.NewCall("room_seats", map[string]any{"key": "Birch"})), lastResult,
			func(req kit.Request) (*kit.Response, error) {
				// Read the two earlier results back out of the prompt.
				var nums []string
				for _, part := range strings.Split(req.Messages[0].Text, "=> ")[1:] {
					nums = append(nums, strings.Fields(part)[0])
				}
				return kit.CallTools(kit.NewCall("sum", map[string]any{"numbers": nums}))(req)
			}, lastResult).
		On("answer", func(req kit.Request) (*kit.Response, error) {
			p := req.Messages[0].Text
			return kit.Say("Together they seat " + p[strings.LastIndex(p, "=> ")+3:] + ".")(req)
		})
}

func run(ctx context.Context, out io.Writer, opts *kit.Options) error {
	fmt.Fprintln(out, opts.Banner())
	model, err := opts.Select(script())
	if err != nil {
		return err
	}
	trace := kit.NewTrace(out)
	budget := kit.NewBudget(kit.Limits{MaxCalls: 14})
	a := &Agent{Model: kit.Traced(kit.Limit(model, budget), trace), Tools: tools(), Trace: trace}
	answer, err := a.Run(ctx, task)
	if err != nil {
		return err
	}
	fmt.Fprintf(out, "\nanswer: %s\nspent: %s\n", answer, budget)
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
