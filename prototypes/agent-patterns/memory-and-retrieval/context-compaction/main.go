// Command context-compaction summarises old turns to free context.
package main

import (
	"context"
	"io"
	"regexp"
	"strings"

	kit "prototypes/agent-patterns/internal/agentkit"
	"prototypes/agent-patterns/memory-and-retrieval/internal/script"
)

var reference = regexp.MustCompile(`[A-Z]\d?-\d+`)

// The scripted summariser keeps only lines that mention an order or ticket
// number, so it loses the user's contact preference. That is the failure.
func fake() kit.Model {
	return script.Roles(map[string]kit.Step{
		"summarizer": script.Rule(func(p string) string {
			var keep []string
			for line := range strings.SplitSeq(p, "\n") {
				if reference.MatchString(line) {
					keep = append(keep, "- "+line)
				}
			}
			return strings.Join(keep, "\n")
		}),
	})
}

func main() {
	script.Main(fake(), func(ctx context.Context, w io.Writer, m kit.Model) error {
		_, err := run(ctx, w, m)
		return err
	})
}
