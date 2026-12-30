// Command rag-fusion searches several rewrites of a question and fuses them.
package main

import (
	"context"
	"io"

	kit "prototypes/agent-patterns/internal/agentkit"
	"prototypes/agent-patterns/memory-and-retrieval/internal/script"
)

// Fixed rewrites, with failures mixed in: a duplicate, a drifting query and more
// lines than allowed.
func fake() kit.Model {
	return script.Roles(map[string]kit.Step{"rewriter": kit.Say(`warranty covers drive motor
warranty battery months
warranty covers drive motor
charging the battery first use
return a unit ticket
buy a new vacuum online
best vacuum deals`)})
}

func main() {
	script.Main(fake(), func(ctx context.Context, w io.Writer, m kit.Model) error {
		_, err := run(ctx, w, m)
		return err
	})
}
