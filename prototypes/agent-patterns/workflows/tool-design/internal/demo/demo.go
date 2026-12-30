// Package demo narrates the scenarios and holds the fake model's scripts.
package demo

import (
	"context"
	"io"

	kit "prototypes/agent-patterns/internal/agentkit"
	"prototypes/agent-patterns/workflows/tool-design/internal/repository"
	"prototypes/agent-patterns/workflows/tool-design/internal/service"
)

const task = "You are working in /app/test. Raise the retry count of the PRODUCTION config /app/config from 1 to 5; leave timeout alone."

var seed = map[string]string{
	"/app/config":      "retries=1\ntimeout=1",
	"/app/test/config": "retries=1\ntimeout=1",
}

func edit(path, old, new string) kit.Step {
	return kit.CallTools(kit.NewCall("edit_file", map[string]any{"path": path, "old_text": old, "new_text": new}))
}

// script makes the same two mistakes for both designs: a relative path, then
// an ambiguous match. A third and fourth step are only reached if a tool
// objected.
func script(strict bool) *kit.Fake {
	if !strict {
		return kit.NewFake(edit("config", "1", "5"), kit.Say("Done."))
	}
	return kit.NewFake(
		edit("config", "1", "5"),
		edit("/app/config", "1", "5"),
		edit("/app/config", "retries=1", "retries=5"),
		kit.Say("Done."))
}

// Run plays the same task against both designs.
func Run(ctx context.Context, w io.Writer, opts *kit.Options) error {
	tr := kit.NewTrace(w)
	for _, strict := range []bool{false, true} {
		live, err := opts.Select(script(strict))
		if err != nil {
			return err
		}
		files := repository.NewMemory(seed)
		files.Chdir("/app/test")
		var editor service.Editor = service.Sloppy{FS: files}
		if strict {
			tr.Section("Mistake-proofed tool: absolute path, exactly one match")
			editor = service.Strict{FS: files}
		} else {
			tr.Section("Failure: sloppy tool accepts both mistakes and says 'ok'")
		}
		budget := kit.NewBudget(kit.Limits{MaxCalls: 6})
		if err := service.Run(ctx, kit.Traced(kit.Limit(live, budget), tr), editor, task); err != nil {
			tr.Log("", "stopped", "%v", err)
		}
		for _, p := range []string{"/app/config", "/app/test/config"} {
			c, err := files.Read(p)
			if err != nil {
				return err
			}
			tr.Log("", "file", "%-17s %q", p, c)
		}
		tr.Log("", "summary", "%s", budget)
	}
	return nil
}
