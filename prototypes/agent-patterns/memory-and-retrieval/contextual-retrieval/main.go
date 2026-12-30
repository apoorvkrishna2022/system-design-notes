// Command contextual-retrieval adds document context to chunks before indexing.
package main

import (
	"context"
	"io"
	"strings"

	kit "prototypes/agent-patterns/internal/agentkit"
	"prototypes/agent-patterns/memory-and-retrieval/internal/script"
)

// Builds the line from the labels in the prompt. For one chunk it rambles, to
// exercise the length cap.
func fake() kit.Model {
	return script.Roles(map[string]kit.Step{
		"contextualizer": script.Rule(func(p string) string {
			if strings.Contains(p, "every six months") {
				return strings.Repeat("This chunk is about many things. ", 20)
			}
			return "From the " + script.Field(p, "Manual") + ", section " + script.Field(p, "Section") + "."
		}),
	})
}

func main() {
	script.Main(fake(), func(ctx context.Context, w io.Writer, m kit.Model) error {
		_, err := run(ctx, w, m)
		return err
	})
}
