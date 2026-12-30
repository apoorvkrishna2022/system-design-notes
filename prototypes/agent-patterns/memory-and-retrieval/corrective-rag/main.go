// Command corrective-rag grades retrieval and falls back when it is bad.
package main

import (
	"context"
	"io"
	"strings"

	kit "prototypes/agent-patterns/internal/agentkit"
	"prototypes/agent-patterns/memory-and-retrieval/internal/script"
)

// The scripted grader counts shared words. For the dock page it misbehaves and
// answers in prose, to exercise the parser.
func fake() kit.Model {
	return script.Roles(map[string]kit.Step{
		"grader": script.Rule(func(p string) string {
			doc := script.Field(p, "Document")
			if strings.Contains(doc, "dock") {
				return "Sure! I think it might be relevant."
			}
			switch n := script.Overlap(script.Field(p, "Question"), doc); {
			case n >= 2:
				return `{"score":"yes"}`
			case n == 1:
				return `{"score":"partial"}`
			}
			return `{"score":"no"}`
		}),
		"reader": script.Reader(),
	})
}

func main() {
	script.Main(fake(), func(ctx context.Context, w io.Writer, m kit.Model) error {
		_, err := run(ctx, w, m)
		return err
	})
}
