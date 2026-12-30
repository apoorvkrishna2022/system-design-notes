package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"

	kit "prototypes/agent-patterns/internal/agentkit"
	"prototypes/agent-patterns/planning/internal/planio"
)

const task = "Check the version and the licence of the library 'glide'."

func tools() *kit.Registry {
	return kit.NewRegistry(planio.Lookup("repo_info", "Facts about a library: version or licence.",
		map[string]string{"version": "2.3.1", "licence": "MIT"}))
}

func write(a, b Status) kit.Step {
	return kit.CallTools(kit.NewCall("todo_write", map[string]any{"items": []Item{{"find version", a}, {"find licence", b}}}))
}

func look(k string) kit.Step {
	return kit.CallTools(kit.NewCall("repo_info", map[string]any{"key": k}))
}

// report quotes what repo_info actually returned earlier in the history.
func report(req kit.Request) (*kit.Response, error) {
	asked := map[string]string{} // call id -> key
	found := map[string]string{}
	for _, m := range req.Messages {
		for _, c := range m.ToolCalls {
			var a struct{ Key string }
			if c.Name == "repo_info" && json.Unmarshal(c.Args, &a) == nil {
				asked[c.ID] = a.Key
			}
		}
		for _, r := range m.ToolResults {
			if k, ok := asked[r.CallID]; ok {
				found[k] = r.Content
			}
		}
	}
	return kit.Say(fmt.Sprintf("glide is version %s under the %s licence.", found["version"], found["licence"]))(req)
}

func script() *kit.Fake {
	return kit.NewFake(
		write(InProgress, Pending),
		write(Done, Pending), // cheats: no work done yet, the tool refuses
		look("version"),
		write(Done, InProgress),
		kit.Say("All finished!"), // stops early, the harness nudges
		look("licence"),
		write(Done, Done),
		report,
	)
}

func run(ctx context.Context, out io.Writer, opts *kit.Options) error {
	fmt.Fprintln(out, opts.Banner())
	model, err := opts.Select(script())
	if err != nil {
		return err
	}
	budget := kit.NewBudget(kit.Limits{MaxCalls: 12})
	list := &List{Repo: &memoryTodos{}}
	a := &Agent{Model: kit.Traced(kit.Limit(model, budget), kit.NewTrace(out)), Tools: tools(), List: list}
	answer, err := a.Run(ctx, task, 12)
	if err != nil {
		return err
	}
	fmt.Fprintf(out, "\nanswer: %s\nlist:   %s\nspent:  %s\n", answer, list.Render(), budget)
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
