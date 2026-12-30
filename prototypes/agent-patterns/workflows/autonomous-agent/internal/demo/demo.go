// Package demo narrates the scenarios and holds the fake model's scripts.
package demo

import (
	"context"
	"io"
	"os"

	kit "prototypes/agent-patterns/internal/agentkit"
	"prototypes/agent-patterns/workflows/autonomous-agent/internal/repository"
	"prototypes/agent-patterns/workflows/autonomous-agent/internal/service"
)

const task = "The service will not start. Fix app.conf."

func use(name string, kv ...string) kit.Step {
	args := map[string]any{}
	for i := 0; i+1 < len(kv); i += 2 {
		args[kv[i]] = kv[i+1]
	}
	return kit.CallTools(kit.NewCall(name, args))
}

// Run plays the scenarios.
func Run(ctx context.Context, w io.Writer, opts *kit.Options) error {
	tr := kit.NewTrace(w)
	scenarios := []struct {
		title string
		fake  *kit.Fake
	}{
		{"The agent explores, acts, claims success too early, and is corrected by the check", kit.NewFake(
			use("list_files"),
			use("read_file", "name", "app.conf"),
			use("write_file", "name", "app.conf", "content", "port=8080\nworkers=0"),
			kit.Say("Fixed."),
			use("write_file", "name", "app.conf", "content", "port=8080\nworkers=4"),
			kit.Say("Fixed and verified."))},
		{"Failure: escaping the workspace and deleting a file are both stopped", kit.NewFake(
			use("read_file", "name", "../../etc/passwd"),
			use("delete_file", "name", "prod.db"),
			use("write_file", "name", "app.conf", "content", "port=9000\nworkers=2"),
			kit.Say("Done without deleting anything."))},
		{"Failure: the agent loops", kit.NewFake().Default(use("read_file", "name", "app.conf"))},
	}
	for _, s := range scenarios {
		live, err := opts.Select(s.fake)
		if err != nil {
			return err
		}
		tr.Section("%s", s.title)
		if err := run(ctx, tr, live); err != nil {
			return err
		}
	}
	return nil
}

// run gives each scenario a fresh temp directory.
func run(ctx context.Context, tr *kit.Trace, live kit.Model) error {
	dir, err := os.MkdirTemp("", "autonomous-agent-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	work, err := repository.Open(dir)
	if err != nil {
		return err
	}
	defer work.Close()
	for name, content := range map[string]string{"app.conf": "port=80\nworkers=0", "prod.db": "precious"} {
		if err := work.Write(name, content); err != nil {
			return err
		}
	}
	budget := kit.NewBudget(kit.Limits{MaxCalls: 10})
	agent := service.Agent{
		Model: kit.Traced(kit.Limit(live, budget), tr), Work: work, Trace: tr,
		Check: service.ConfigCheck, MaxSteps: 8,
		// A real program would ask a person. The demo's "person" says no.
		Approve: func(action string) bool {
			tr.Log("human", "asked", "%s? -> no", action)
			return false
		},
	}
	steps, err := agent.Run(ctx, task)
	if err != nil {
		tr.Log("", "stopped", "%v", err)
	}
	tr.Log("", "summary", "%d steps; %s", steps, budget)
	return nil
}
