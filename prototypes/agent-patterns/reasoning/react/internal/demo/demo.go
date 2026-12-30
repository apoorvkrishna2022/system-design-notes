// Package demo narrates the ReAct scenarios.
package demo

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"strconv"
	"strings"

	kit "prototypes/agent-patterns/internal/agentkit"
	"prototypes/agent-patterns/reasoning/react/internal/repository"
	"prototypes/agent-patterns/reasoning/react/internal/service"
)

// Question needs two lookups and one calculation.
const Question = "How many times larger is Port Ellery than Karsk?"

func last(req kit.Request) string {
	m := req.Messages[len(req.Messages)-1]
	if len(m.ToolResults) == 0 {
		return ""
	}
	return m.ToolResults[0].Content
}

// Happy scripts a run that misspells a town, recovers, and computes. The later
// steps read real observations from the request instead of knowing them.
func Happy() *kit.Fake {
	var first int
	return kit.NewFake(
		kit.SayAndCall("Thought: I need Port Ellery's population.", kit.NewCall("population", map[string]any{"town": "Port Elery"})),
		kit.SayAndCall("Thought: misspelled. Use the listed name.", kit.NewCall("population", map[string]any{"town": "Port Ellery"})),
		func(req kit.Request) (*kit.Response, error) {
			first, _ = strconv.Atoi(last(req))
			return kit.SayAndCall("Thought: now Karsk.", kit.NewCall("population", map[string]any{"town": "Karsk"}))(req)
		},
		func(req kit.Request) (*kit.Response, error) {
			second, _ := strconv.Atoi(last(req))
			args, _ := json.Marshal(map[string]int{"a": first, "b": second})
			return kit.SayAndCall("Thought: divide the two.", kit.NewCall("divide", json.RawMessage(args)))(req)
		},
		func(req kit.Request) (*kit.Response, error) {
			return kit.Say("Port Ellery is " + last(req) + " times larger than Karsk.")(req)
		},
	)
}

// Loop scripts a model that never changes its action.
func Loop() *kit.Fake {
	return kit.NewFake().Default(kit.SayAndCall("Thought: try again.",
		kit.NewCall("population", map[string]any{"town": "Atlantis"})))
}

// Run executes both scenarios.
func Run(ctx context.Context, w io.Writer, opts *kit.Options) error {
	tr := kit.NewTrace(w)
	for _, sc := range []struct {
		title, question string
		fake            *kit.Fake
	}{
		{"1. thought, action, observation (with a bad call)", Question, Happy()},
		{"2. failure: a stuck model is cut off", "What is the population of Atlantis?", Loop()},
	} {
		live, err := opts.Select(sc.fake)
		if err != nil {
			return err
		}
		budget := kit.NewBudget(kit.Limits{MaxCalls: 10})
		agent := service.New(kit.Traced(kit.Limit(live, budget), tr), service.Tools(repository.Default()), tr)
		tr.Section("%s", sc.title)
		run, err := agent.Ask(ctx, sc.question)
		if err != nil {
			fmt.Fprintln(w, "stopped:", err)
		} else {
			fmt.Fprintln(w, "answer:", run.Answer)
			fmt.Fprintln(w, "grounded in an observation:", Grounded(run))
		}
		fmt.Fprintln(w, "cost:", budget)
	}
	return nil
}

// Grounded reports whether the last observation appears in the answer. It is a
// crude check: it cannot tell that the number is used correctly.
func Grounded(r service.Run) bool {
	return len(r.Observations) > 0 && strings.Contains(r.Answer, r.Observations[len(r.Observations)-1])
}
