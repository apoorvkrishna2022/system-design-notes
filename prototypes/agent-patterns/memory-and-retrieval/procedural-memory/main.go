// Command procedural-memory turns a successful tool sequence into a reusable skill.
package main

import (
	"context"
	"io"
	"strings"

	kit "prototypes/agent-patterns/internal/agentkit"
	"prototypes/agent-patterns/memory-and-retrieval/internal/script"
)

// The planner tries verify then refund, and reads errors to learn what is missing.
func planner(req kit.Request) (*kit.Response, error) {
	do := func(name string) (*kit.Response, error) { return kit.CallTools(kit.NewCall(name, "{}"))(req) }
	last := script.Last(req)
	if len(last.ToolResults) == 0 {
		if strings.Contains(last.Text, "verify_order") {
			return do("refund")
		}
		return do("verify_order")
	}
	switch r := last.ToolResults[0]; {
	case strings.Contains(r.Content, "needs approve"):
		return do("approve")
	case r.Content == "refund ok":
		return kit.Say("Refunded.")(req)
	}
	return do("refund")
}

func fake() kit.Model { return script.Roles(map[string]kit.Step{"planner": planner}) }

func main() {
	script.Main(fake(), func(ctx context.Context, w io.Writer, m kit.Model) error {
		_, err := run(ctx, w, m)
		return err
	})
}
