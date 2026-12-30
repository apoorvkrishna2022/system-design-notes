// Command self-rag makes the model decide when to retrieve and then critique
// its own answers.
package main

import (
	"context"
	"fmt"
	"io"
	"strings"

	kit "prototypes/agent-patterns/internal/agentkit"
	"prototypes/agent-patterns/memory-and-retrieval/internal/script"
	"prototypes/agent-patterns/memory-and-retrieval/internal/search"
)

// supported compares words: every answer word found in the passage is "full".
func supported(answer, passage string) string {
	answer, _, _ = strings.Cut(answer, " [")
	total := len(search.Tokenize(answer))
	switch n := script.Overlap(answer, passage); {
	case total == 0 || n*2 < total:
		return "none"
	case n < total*9/10:
		return "partial"
	}
	return "full"
}

func fake() kit.Model {
	return script.Roles(map[string]kit.Step{
		"decider": script.Rule(func(p string) string {
			if strings.Contains(p, "times") {
				return "no"
			}
			return "yes"
		}),
		// The writer embellishes until the critic's feedback arrives.
		"writer": script.Rule(func(p string) string {
			q := script.Field(p, "Question")
			if !strings.Contains(p, "Context:") {
				return "6 times 7 is 42."
			}
			a := script.Extract(q, p)
			if strings.Contains(a, "warranty") && !strings.Contains(p, "Feedback:") {
				text, id, _ := strings.Cut(a, " [")
				return text + " Water damage is also covered free worldwide. [" + id
			}
			return a
		}),
		"critic": script.Rule(func(p string) string {
			q, passage, answer := script.Field(p, "Question"), script.Field(p, "Passage"), script.Field(p, "Answer")
			n := script.Overlap(q, passage)
			return fmt.Sprintf(`{"relevant":%t,"support":%q,"useful":%d}`, n >= 2, supported(answer, passage), min(5, n+1))
		}),
	})
}

func main() {
	script.Main(fake(), func(ctx context.Context, w io.Writer, m kit.Model) error {
		_, err := run(ctx, w, m)
		return err
	})
}
