// Package script builds the offline stand-in model. Each role is a small fixed
// RULE that reads the request the program really sent and replies from it, so
// a retrieval miss produces a visibly wrong or empty answer. It is still a
// script: it shows control flow, not model intelligence.
package script

import (
	"context"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	kit "prototypes/agent-patterns/internal/agentkit"
	"prototypes/agent-patterns/memory-and-retrieval/internal/search"
)

// NotFound is what the scripted reader says when the context does not answer.
const NotFound = "NOT FOUND in the provided context."

// Roles maps Request.Agent to the rule that answers it, every time it is called.
func Roles(rules map[string]kit.Step) *kit.Fake {
	return kit.NewFake().Default(func(req kit.Request) (*kit.Response, error) {
		rule, ok := rules[req.Agent]
		if !ok {
			return nil, fmt.Errorf("no script for agent %q", req.Agent)
		}
		return rule(req)
	})
}

// Rule turns a text-to-text function into a Step over the newest user message.
func Rule(f func(prompt string) string) kit.Step {
	return func(req kit.Request) (*kit.Response, error) {
		return kit.Say(f(Last(req).Text))(req)
	}
}

// Last is the newest message of a request.
func Last(req kit.Request) kit.Message {
	if len(req.Messages) == 0 {
		return kit.Message{}
	}
	return req.Messages[len(req.Messages)-1]
}

// Field returns the rest of the first line that starts with name+": ".
func Field(prompt, name string) string {
	for line := range strings.SplitSeq(prompt, "\n") {
		if v, ok := strings.CutPrefix(line, name+": "); ok {
			return v
		}
	}
	return ""
}

// Overlap counts distinct terms of a that also occur in b.
func Overlap(a, b string) int {
	have := map[string]bool{}
	for _, t := range search.Tokenize(b) {
		have[t] = true
	}
	n := 0
	for _, t := range search.Tokenize(a) {
		if have[t] {
			n++
			delete(have, t)
		}
	}
	return n
}

// Extract is the scripted reader: it copies the "[id] text" line that shares
// the most words with the question, and cites it.
func Extract(question, prompt string) string {
	best, bestID, score := "", "", 0
	for line := range strings.SplitSeq(prompt, "\n") {
		id, text, ok := strings.Cut(line, "] ")
		if !ok || !strings.HasPrefix(id, "[") {
			continue
		}
		if n := Overlap(question, text); n > score {
			best, bestID, score = text, id+"]", n
		}
	}
	if score == 0 {
		return NotFound
	}
	return best + " " + bestID
}

// Reader answers "Question: ..." prompts with Extract.
func Reader() kit.Step {
	return Rule(func(p string) string { return Extract(Field(p, "Question"), p) })
}

// Main is the shared command line of every pattern demo.
func Main(fake kit.Model, demo func(ctx context.Context, w io.Writer, m kit.Model) error) {
	opts := kit.AddFlags(flag.CommandLine)
	flag.Parse()
	model, err := opts.Select(fake)
	if err == nil {
		fmt.Println(opts.Banner())
		err = demo(context.Background(), os.Stdout, model)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}
