// Command rag shows plain retrieval-augmented generation.
package main

import (
	"context"
	"io"
	"strings"

	kit "prototypes/agent-patterns/internal/agentkit"
	"prototypes/agent-patterns/memory-and-retrieval/internal/script"
)

// fake copies the best context line, and invents a source for one question.
func fake() kit.Model {
	return script.Roles(map[string]kit.Step{
		"reader": script.Rule(func(p string) string {
			q := script.Field(p, "Question")
			if strings.Contains(q, "moon") {
				return "Yes, moon landings are covered [kb-space]."
			}
			return script.Extract(q, p)
		}),
	})
}

func main() {
	script.Main(fake(), func(ctx context.Context, w io.Writer, m kit.Model) error {
		_, err := run(ctx, w, m)
		return err
	})
}
