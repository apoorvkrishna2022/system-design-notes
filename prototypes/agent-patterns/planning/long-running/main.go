package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"

	kit "prototypes/agent-patterns/internal/agentkit"
)

const (
	goal        = "Write a small handbook: an install page, a usage page and an FAQ."
	maxSessions = 8
)

func write(name, content string) kit.Step {
	return kit.CallTools(kit.NewCall("write_file", map[string]any{"name": name, "content": content}))
}

func script() *kit.Fake {
	return kit.NewFake().
		On("initializer", kit.Say(`{"features":[
{"id":"install","want":"how to install","file":"install.md","needs":"## Install"},
{"id":"usage","want":"how to use","file":"usage.md","needs":"## Usage"},
{"id":"faq","want":"common questions","file":"faq.md","needs":"## FAQ"}]}`)).
		On("coder",
			write("install.md", "## Install\nUnpack and run."), kit.Say("Install page done."),
			kit.Say("Usage page done, all good!"), // claims success, wrote nothing
			write("usage.md", "## Usage\nRun the tool."), kit.Fail(errors.New("connection lost")),
			write("faq.md", "## FAQ\nNone yet."), kit.Say("FAQ done."))
}

// sessions runs until every feature passes. Each call to Session starts over
// from the files, so this loop could equally be separate processes.
func sessions(ctx context.Context, h *Harness) (int, error) {
	for n := 1; n <= maxSessions; n++ {
		done, err := h.Session(ctx, n)
		if err != nil {
			return n, err
		}
		if done {
			return n - 1, nil
		}
	}
	// The last session may have finished the last feature.
	features, err := h.Repo.Features()
	if err != nil {
		return maxSessions, err
	}
	for _, f := range features {
		if !f.Passes || !h.check(f) {
			return maxSessions, fmt.Errorf("unfinished after %d sessions", maxSessions)
		}
	}
	return maxSessions, nil
}

func run(ctx context.Context, out io.Writer, opts *kit.Options) (err error) {
	fmt.Fprintln(out, opts.Banner())
	model, err := opts.Select(script())
	if err != nil {
		return err
	}
	dir, err := os.MkdirTemp("", "long-running-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	root, err := os.OpenRoot(dir)
	if err != nil {
		return err
	}
	defer root.Close()
	trace := kit.NewTrace(out)
	budget := kit.NewBudget(kit.Limits{MaxCalls: 1 + maxSessions*maxTurns})
	h := &Harness{Model: kit.Traced(kit.Limit(model, budget), trace), Repo: fileRepo{root}, Trace: trace}
	if err := h.Initialize(ctx, goal); err != nil {
		return err
	}
	n, err := sessions(ctx, h)
	if err != nil {
		return err
	}
	log, err := h.Repo.Log()
	if err != nil {
		return err
	}
	fmt.Fprintf(out, "\nall features pass after %d sessions\n%s:\n%sspent: %s\n", n, logFile, log, budget)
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
