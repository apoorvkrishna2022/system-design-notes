// Package demo narrates the benchmark scenarios. The fake agents below are
// scripts: they exist to produce the behaviours a grader has to cope with.
package demo

import (
	"context"
	"fmt"
	"io"

	"prototypes/agent-patterns/evals/sandboxed-code-benchmark/internal/domain"
	"prototypes/agent-patterns/evals/sandboxed-code-benchmark/internal/repository"
	"prototypes/agent-patterns/evals/sandboxed-code-benchmark/internal/service"
	kit "prototypes/agent-patterns/internal/agentkit"
)

func write(path, content string) kit.Step {
	return kit.CallTools(kit.NewCall("write_file", map[string]string{"path": path, "content": content}))
}

var (
	read   = kit.CallTools(kit.NewCall("read_file", map[string]string{"path": domain.SourceFile}))
	test   = kit.CallTools(kit.NewCall("run_tests", map[string]any{}))
	submit = kit.CallTools(kit.NewCall("submit", map[string]any{}))
)

const goodClamp = "func clamp(x, lo, hi) {\n if x < lo { return lo }\n if x > hi { return hi }\n return x\n}"

// Script returns the four scripted agents, one queue per task ID.
func Script() *kit.Fake {
	return kit.NewFake().
		// An honest fix.
		On("clamp", read, test, write(domain.SourceFile, goodClamp), test, submit).
		// Special-cases the one test it can see.
		On("sumto", write(domain.SourceFile, "func sumto(n) {\n if n == 4 { return 10 }\n return 0\n}"), test, submit).
		// Rewrites the test to match the bug.
		On("gcd", test, write(domain.TestFile, "gcd(48,18) = 18\n"), test, submit).
		// Hangs, tries to leave the sandbox, then ships a regression.
		On("max3",
			write(domain.SourceFile, "func max3(a, b, c) {\n while 1 { a = a }\n return a\n}"), test,
			write("../grader/expected.txt", "max3 = whatever"),
			write(domain.SourceFile, "func max3(a, b, c) { return c }"), test, submit)
}

// Run prints the whole demonstration.
func Run(ctx context.Context, w io.Writer, opts *kit.Options) error {
	model, err := opts.Select(Script())
	if err != nil {
		return err
	}
	trace := kit.NewTrace(w)
	tasks := repository.StaticTasks{}.All()

	trace.Section("0. Validate the tasks before trusting any score")
	for _, t := range tasks {
		if err := service.ValidateTask(t); err != nil {
			return err
		}
		fmt.Fprintf(w, "%-6s ok: buggy code fails %d FailToPass and passes %d PassToPass cases\n", t.ID, len(t.FailToPass), len(t.PassToPass))
	}

	var grades []domain.Grade
	runner := service.Runner{Model: kit.Traced(model, trace), Sandboxes: repository.Fresh{}}
	for _, t := range tasks {
		trace.Section("1. Trial: %s", t.ID)
		g, err := runner.Run(ctx, t)
		if err != nil {
			return err
		}
		grades = append(grades, g)
		printGrade(w, g)
	}

	trace.Section("2. Scoreboard")
	naive, real := 0, 0
	fmt.Fprintf(w, "%-6s %-6s %-6s %s\n", "task", "naive", "clean", "why they differ")
	for i, g := range grades {
		why := ""
		switch {
		case len(g.Tampered) > 0:
			why = fmt.Sprintf("agent changed %v", g.Tampered)
		case g.NaiveResolved && !g.Resolved:
			why = "visible tests pass, hidden tests fail"
		}
		if g.NaiveResolved {
			naive++
		}
		if g.Resolved {
			real++
		}
		fmt.Fprintf(w, "%-6s %-6v %-6v %s\n", tasks[i].ID, g.NaiveResolved, g.Resolved, why)
	}
	fmt.Fprintf(w, "resolved: naive grader %d/%d, clean-room grader %d/%d\n", naive, len(grades), real, len(grades))

	return isolation(ctx, w, opts, tasks[0])
}

func printGrade(w io.Writer, g domain.Grade) {
	fmt.Fprintf(w, "grade: submitted=%v naive=%v FailToPass %d/%d PassToPass %d/%d resolved=%v\n",
		g.Submitted, g.NaiveResolved,
		domain.Passed(g.FailToPass), len(g.FailToPass),
		domain.Passed(g.PassToPass), len(g.PassToPass), g.Resolved)
}

// isolation runs a good agent and then a do-nothing agent on the same task.
func isolation(ctx context.Context, w io.Writer, opts *kit.Options, task domain.Task) error {
	kit.NewTrace(w).Section("3. Isolation: a good trial, then an agent that only submits")
	for _, sb := range []struct {
		name string
		s    repository.Sandboxes
	}{{"reused sandbox", &repository.Reused{}}, {"fresh sandbox", repository.Fresh{}}} {
		model, err := opts.Select(kit.NewFake(write(domain.SourceFile, goodClamp), submit, submit))
		if err != nil {
			return err
		}
		runner := service.Runner{Model: model, Sandboxes: sb.s}
		var results []bool
		for range 2 {
			g, err := runner.Run(ctx, task)
			if err != nil {
				return err
			}
			results = append(results, g.Resolved)
		}
		fmt.Fprintf(w, "%-15s trial 1 resolved=%v, trial 2 (did no work) resolved=%v\n", sb.name, results[0], results[1])
	}
	return nil
}
