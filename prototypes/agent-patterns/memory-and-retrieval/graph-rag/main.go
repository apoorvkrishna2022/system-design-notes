// Command graph-rag answers multi-hop and whole-corpus questions from a graph.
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

var fact = regexp.MustCompile(`(\w+) (uses|is-[a-z-]+) (\w+)\.`)

// follow chases subject->object links: a rule standing in for reasoning.
func follow(prompt string, relations ...string) string {
	at, path := "DustyMini", []string{"DustyMini"}
	for _, rel := range relations {
		m := regexp.MustCompile(`\[(\w+)\] ` + at + ` ` + rel + ` (\w+)`).FindStringSubmatch(prompt)
		if m == nil {
			return script.NotFound
		}
		at = m[2]
		path = append(path, at+" ["+m[1]+"]")
	}
	return at + " (path: " + strings.Join(path, " -> ") + ")"
}

func fake() kit.Model {
	return script.Roles(map[string]kit.Step{
		// Parses the sentence, and also "hallucinates" one extra fact for g3.
		"extractor": script.Rule(func(p string) string {
			out := []Triple{}
			for _, m := range fact.FindAllStringSubmatch(p, -1) {
				out = append(out, Triple{Subject: m[1], Relation: m[2], Object: m[3]})
				if m[1] == "Voltaro" {
					out = append(out, Triple{Subject: "Voltaro", Relation: "is-owned-by", Object: "MegaCorp"})
				}
			}
			b, _ := json.Marshal(out)
			return string(b)
		}),
		"local": script.Rule(func(p string) string { return follow(p, "uses", "is-made-by", "is-based-in") }),
		"summarizer": script.Rule(func(p string) string {
			return "Group of " + script.Field(p, "Members") + "."
		}),
		"reducer": script.Rule(func(p string) string {
			_, s, _ := strings.Cut(p, "Summaries:\n")
			return strings.ReplaceAll(s, "\n", " ")
		}),
	})
}

func main() {
	script.Main(fake(), func(ctx context.Context, w io.Writer, m kit.Model) error {
		_, err := run(ctx, w, m)
		return err
	})
}
