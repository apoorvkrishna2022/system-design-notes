package agent

import (
	"strings"

	kit "prototypes/agent-patterns/internal/agentkit"
)

// Latest returns what the model was just given: the newest tool results, or the
// newest user text. Scripts use it to quote real data instead of inventing it.
func Latest(req kit.Request) string {
	if len(req.Messages) == 0 {
		return ""
	}
	last := req.Messages[len(req.Messages)-1]
	if len(last.ToolResults) == 0 {
		return last.Text
	}
	parts := make([]string, len(last.ToolResults))
	for i, r := range last.ToolResults {
		parts[i] = r.Content
	}
	return strings.Join(parts, "; ")
}

// Bullets is a scripted summary: it keeps only the "- " lines of what the fake
// was shown and joins them, so the reply is built from real results.
func Bullets(prefix string) kit.Step {
	return func(req kit.Request) (*kit.Response, error) {
		var keep []string
		for _, line := range strings.Split(Latest(req), "\n") {
			if s, ok := strings.CutPrefix(line, "- "); ok {
				keep = append(keep, s)
			}
		}
		return kit.Say(prefix + strings.Join(keep, " | "))(req)
	}
}

// Quote is a scripted reply that repeats what the fake was just shown.
func Quote(prefix string) kit.Step {
	return func(req kit.Request) (*kit.Response, error) { return kit.Say(prefix + Latest(req))(req) }
}
