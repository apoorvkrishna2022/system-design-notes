// Command agentic-rag lets the model drive retrieval in a loop.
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

// researcher is a fixed rule over the tool results it has been sent.
func researcher(req kit.Request) (*kit.Response, error) {
	question := req.Messages[0].Text
	call := func(name, arg, value string) (*kit.Response, error) {
		return kit.CallTools(kit.NewCall(name, map[string]string{arg: value}))(req)
	}
	if strings.HasPrefix(question, "STUBBORN") {
		return call("search", "query", "Dusty Mini colour")
	}
	last := script.Last(req)
	if len(last.ToolResults) == 0 {
		return call("search", "q", "Dusty Mini") // wrong argument name on purpose
	}
	if last.ToolResults[0].IsError {
		return call("search", "query", "Dusty Mini")
	}
	// Look at everything read so far: which pack is it, and what is its status?
	var read strings.Builder
	for _, m := range req.Messages {
		for _, r := range m.ToolResults {
			read.WriteString(r.Content + "\n")
		}
	}
	code := ""
	for line := range strings.SplitSeq(read.String(), "\n") {
		if strings.Contains(line, "Dusty Mini robot uses") {
			code = pack.FindString(line)
		}
	}
	if code == "" {
		return kit.Say(script.NotFound)(req)
	}
	for line := range strings.SplitSeq(read.String(), "\n") {
		if strings.Contains(line, "pack "+code+" is recalled") {
			return kit.Say("Not safe: its pack is recalled. " + line)(req)
		}
	}
	return call("search", "query", code+" recalled")
}

func fake() kit.Model {
	return script.Roles(map[string]kit.Step{"researcher": researcher})
}

func main() {
	script.Main(fake(), func(ctx context.Context, w io.Writer, m kit.Model) error {
		_, err := run(ctx, w, m)
		return err
	})
}
