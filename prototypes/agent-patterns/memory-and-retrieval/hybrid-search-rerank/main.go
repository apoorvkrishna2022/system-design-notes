// Command hybrid-search-rerank compares keyword, vector, fused and reranked
// retrieval on the same queries.
package main

import (
	"cmp"
	"context"
	"encoding/json"
	"io"
	"regexp"
	"slices"
	"strings"

	kit "prototypes/agent-patterns/internal/agentkit"
	"prototypes/agent-patterns/memory-and-retrieval/internal/script"
)

var passage = regexp.MustCompile(`(?m)^\[([a-z0-9-]+)\] (.*)$`)

// The scripted reranker orders by shared words (ties keep their order), knows
// that "covered" means warranty, and, for one query, also returns an id that does not exist.
func fake() kit.Model {
	return script.Roles(map[string]kit.Step{
		"reranker": script.Rule(func(p string) string {
			q := script.Field(p, "Question")
			found := passage.FindAllStringSubmatch(p, -1)
			// "covered" is a warranty question: a judgement keyword scores miss.
			score := func(text string) int {
				if strings.Contains(q, "covered") && strings.Contains(text, "warranty") {
					return 10
				}
				return script.Overlap(q, text)
			}
			slices.SortStableFunc(found, func(a, b []string) int { return cmp.Compare(score(b[2]), score(a[2])) })
			ids := []string{}
			if strings.Contains(q, "rattle") {
				ids = append(ids, "kb-imaginary")
			}
			for _, m := range found {
				ids = append(ids, m[1])
			}
			b, _ := json.Marshal(map[string]any{"ranking": ids})
			return string(b)
		}),
	})
}

func main() {
	script.Main(fake(), func(ctx context.Context, w io.Writer, m kit.Model) error {
		_, err := run(ctx, w, m)
		return err
	})
}
