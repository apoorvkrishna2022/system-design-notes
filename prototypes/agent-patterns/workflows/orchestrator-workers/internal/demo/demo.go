// Package demo narrates the scenarios and holds the fake model's scripts.
package demo

import (
	"context"
	"io"
	"strings"

	kit "prototypes/agent-patterns/internal/agentkit"
	"prototypes/agent-patterns/workflows/orchestrator-workers/internal/repository"
	"prototypes/agent-patterns/workflows/orchestrator-workers/internal/service"
)

// Project is the starting state of every scenario.
var Project = map[string]string{
	"config.yaml": "timeout_secs: 30\nretries: 2",
	"server.go":   "t := cfg.Get(\"timeout_secs\")",
	"docs.md":     "Set timeout_secs to tune requests.\nDefault is timeout_secs=30.",
	"LICENSE":     "MIT",
}

// The new name must not contain the old one, or the "old name gone" check
// could not tell them apart.
const to = "deadline_secs"

func edit(all bool) kit.Step {
	return func(req kit.Request) (*kit.Response, error) {
		_, after, _ := strings.Cut(req.Messages[0].Text, "<file>\n")
		body, _, _ := strings.Cut(after, "\n</file>")
		n := 1
		if all {
			n = -1
		}
		return kit.Say(strings.Replace(body, "timeout_secs", to, n))(req)
	}
}

func planFor(files ...string) kit.Step {
	var parts []string
	for _, f := range files {
		parts = append(parts, `{"file":"`+f+`","instruction":"Rename timeout_secs to `+to+`."}`)
	}
	return kit.Say(`{"tasks":[` + strings.Join(parts, ",") + `]}`)
}

// Run plays the scenarios.
func Run(ctx context.Context, w io.Writer, opts *kit.Options) error {
	tr := kit.NewTrace(w)
	scenarios := []struct {
		title string
		fake  *kit.Fake
	}{
		{"Plan is validated, a sloppy worker is retried, then commit", kit.NewFake().
			On("orchestrator", planFor("config.yaml", "server.go", "settings.py"),
				planFor("config.yaml", "server.go", "docs.md"),
				kit.Say("The setting is now called "+to+" everywhere.")).
			On("worker:config.yaml", edit(true)).
			On("worker:server.go", edit(true)).
			On("worker:docs.md", edit(false), edit(true))},
		{"Failure: the plan forgets a file; every worker succeeds but the goal check fails", kit.NewFake().
			On("orchestrator", planFor("config.yaml", "server.go")).
			On("worker:config.yaml", edit(true)).
			On("worker:server.go", edit(true))},
	}
	for _, s := range scenarios {
		live, err := opts.Select(s.fake)
		if err != nil {
			return err
		}
		tr.Section("%s", s.title)
		files := repository.NewMemory(Project)
		budget := kit.NewBudget(kit.Limits{MaxCalls: 12})
		// One worker at a time here, only so that the printed trace is the same
		// on every run. With Parallel unset they all run concurrently.
		job := service.Rename{Model: kit.Traced(kit.Limit(live, budget), tr), Files: files, Trace: tr, From: "timeout_secs", To: to, Parallel: 1}
		summary, err := job.Run(ctx)
		if err != nil {
			tr.Log("", "stopped", "%v", err)
		} else {
			tr.Log("", "done", "%s", summary)
		}
		for _, p := range files.List() {
			c, err := files.Read(p)
			if err != nil {
				return err
			}
			tr.Log("", "file", "%-11s %q", p, c)
		}
		tr.Log("", "summary", "%s", budget)
	}
	return nil
}
