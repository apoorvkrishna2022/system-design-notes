// Command adaptive-rag picks a retrieval strategy per question.
package main

import (
	"context"
	"io"
	"regexp"
	"strings"

	kit "prototypes/agent-patterns/internal/agentkit"
	"prototypes/agent-patterns/memory-and-retrieval/internal/script"
)

var pack = regexp.MustCompile(`BP-\d+`)

// The router is deliberately shallow, so the two-hop question is misrouted.
func fake() kit.Model {
	return script.Roles(map[string]kit.Step{
		"router": script.Rule(func(p string) string {
			if strings.Contains(p, "times") {
				return "none"
			}
			return "single"
		}),
		"direct": kit.Say("6 times 7 is 42."),
		"hop": script.Rule(func(p string) string {
			q := script.Field(p, "Question")
			if strings.Contains(q, "safe") {
				code := ""
				for line := range strings.SplitSeq(p, "\n") {
					if strings.Contains(line, "Dusty Mini robot uses") {
						code = pack.FindString(line)
					}
				}
				for line := range strings.SplitSeq(p, "\n") {
					if code != "" && strings.Contains(line, "pack "+code+" is recalled") {
						return "ANSWER: Not safe: its pack is recalled. " + line
					}
				}
				return "SEARCH: " + code + " recalled"
			}
			return "ANSWER: " + script.Extract(q, p)
		}),
	})
}

func main() {
	script.Main(fake(), func(ctx context.Context, w io.Writer, m kit.Model) error {
		_, err := run(ctx, w, m)
		return err
	})
}
