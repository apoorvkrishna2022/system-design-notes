// Command context-offloading moves large tool results into files.
package main

import (
	"context"
	"io"
	"strings"

	kit "prototypes/agent-patterns/internal/agentkit"
	"prototypes/agent-patterns/memory-and-retrieval/internal/script"
)

// With an inline log the scripted model reads the whole thing. With a stub it
// first tries to escape the folder, then greps.
func debugger(req kit.Request) (*kit.Response, error) {
	last := script.Last(req)
	if len(last.ToolResults) == 0 {
		return kit.CallTools(kit.NewCall("fetch_logs", "{}"))(req)
	}
	r := last.ToolResults[0]
	grep := func(file string) (*kit.Response, error) {
		return kit.CallTools(kit.NewCall("grep", map[string]string{"file": file, "substring": "ERROR"}))(req)
	}
	switch {
	case r.IsError:
		return grep("result-1.txt")
	case strings.HasPrefix(r.Content, "saved to"):
		return grep("../../etc/passwd")
	}
	for line := range strings.SplitSeq(r.Content, "\n") {
		if strings.Contains(line, "ERROR") {
			return kit.Say("Cause: " + line)(req)
		}
	}
	return kit.Say("No error found in what I was shown.")(req)
}

func fake() kit.Model { return script.Roles(map[string]kit.Step{"debugger": debugger}) }

func main() {
	script.Main(fake(), func(ctx context.Context, w io.Writer, m kit.Model) error {
		_, _, err := run(ctx, w, m)
		return err
	})
}
