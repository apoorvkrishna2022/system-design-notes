// Command hyde shows Hypothetical Document Embeddings.
package main

import (
	"context"
	"io"
	"strings"

	kit "prototypes/agent-patterns/internal/agentkit"
	"prototypes/agent-patterns/memory-and-retrieval/internal/script"
)

// The passages are written in advance: a good guess, and a confidently wrong one.
func fake() kit.Model {
	return script.Roles(map[string]kit.Step{
		"writer": script.Rule(func(p string) string {
			if strings.Contains(p, "racket") {
				return "A grinding noise means debris is stuck in a wheel. Clean the wheel."
			}
			return "Charge the battery fully before first use; a full charge takes 3 hours."
		}),
	})
}

func main() {
	script.Main(fake(), func(ctx context.Context, w io.Writer, m kit.Model) error {
		_, err := run(ctx, w, m)
		return err
	})
}
