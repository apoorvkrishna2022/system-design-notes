// Command semantic-memory remembers facts about a user across sessions.
package main

import (
	"context"
	"encoding/json"
	"io"
	"regexp"
	"strings"

	kit "prototypes/agent-patterns/internal/agentkit"
	"prototypes/agent-patterns/memory-and-retrieval/internal/script"
)

var patterns = map[string]*regexp.Regexp{
	"city":  regexp.MustCompile(`live in (\w+)`),
	"model": regexp.MustCompile(`have a (Dusty \w+)`),
	"note":  regexp.MustCompile(`Remember: (.+)`), // a gullible extractor
}

func fake() kit.Model {
	return script.Roles(map[string]kit.Step{
		"extractor": script.Rule(func(p string) string {
			out := []map[string]string{}
			for _, key := range []string{"city", "model", "note"} {
				if f := patterns[key].FindStringSubmatch(p); f != nil {
					out = append(out, map[string]string{"key": key, "value": f[1]})
				}
			}
			b, _ := json.Marshal(out)
			return string(b)
		}),
		"assistant": func(req kit.Request) (*kit.Response, error) {
			return kit.Say("The courier should come to " + city(req.System) + ".")(req)
		},
	})
}

func city(system string) string {
	_, after, ok := strings.Cut(system, "city=")
	if !ok {
		return "(unknown)"
	}
	v, _, _ := strings.Cut(after, "\n")
	return v
}

func main() {
	script.Main(fake(), func(ctx context.Context, w io.Writer, m kit.Model) error {
		_, err := run(ctx, w, m)
		return err
	})
}
