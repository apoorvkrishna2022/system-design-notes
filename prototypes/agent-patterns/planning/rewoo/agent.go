// ReWOO (Reasoning WithOut Observation): the planner writes every tool call up
// front, using placeholders such as #E1 for results it has not seen. Workers
// fill the placeholders and run the tools with no model in the loop, and a
// solver reads all the evidence once. Two model calls, however many tools.
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"

	kit "prototypes/agent-patterns/internal/agentkit"
	"prototypes/agent-patterns/planning/internal/planio"
)

// Call is one planned line: "#E2 = price[pear]".
type Call struct {
	Var, Tool, Input string
}

var (
	planLine = regexp.MustCompile(`^(#E\d+) = (\w+)\[(.*)\]$`)
	varRef   = regexp.MustCompile(`#E\d+`)
)

const maxCalls = 8

// Parse reads and validates the whole plan before anything runs: every line
// well formed, names unique, and references only to EARLIER evidence.
func Parse(text string) ([]Call, error) {
	var calls []Call
	defined := map[string]bool{}
	for _, line := range strings.Split(text, "\n") {
		if line = strings.TrimSpace(line); line == "" {
			continue
		}
		m := planLine.FindStringSubmatch(line)
		if m == nil {
			return nil, fmt.Errorf("bad plan line %q", line)
		}
		for _, ref := range varRef.FindAllString(m[3], -1) {
			if !defined[ref] {
				return nil, fmt.Errorf("%s uses %s before it is defined", m[1], ref)
			}
		}
		if defined[m[1]] {
			return nil, fmt.Errorf("%s defined twice", m[1])
		}
		defined[m[1]] = true
		calls = append(calls, Call{m[1], m[2], m[3]})
	}
	if len(calls) == 0 || len(calls) > maxCalls {
		return nil, fmt.Errorf("plan needs 1 to %d calls, got %d", maxCalls, len(calls))
	}
	return calls, nil
}

// args turns the bracket text into the tool's JSON. Evidence is substituted
// into VALUES and then JSON encoded, so tool output cannot add arguments.
func args(c Call, evidence map[string]string) json.RawMessage {
	parts := strings.Split(c.Input, ",")
	for i, p := range parts {
		parts[i] = varRef.ReplaceAllStringFunc(strings.TrimSpace(p), func(v string) string { return evidence[v] })
	}
	var in any = map[string]any{"key": strings.Join(parts, ",")}
	if c.Tool == "sum" {
		in = map[string]any{"numbers": parts}
	}
	b, _ := json.Marshal(in)
	return b
}

type Agent struct {
	Model kit.Model
	Tools *kit.Registry
	Trace *kit.Trace
}

func (a *Agent) Run(ctx context.Context, task string) (string, error) {
	plan, err := kit.Ask(ctx, a.Model, "planner",
		"Write one line per tool call: #E1 = tool[input]. Later inputs may use earlier #E names. Tools: price[item], sum[a, b, ...]. Output only the lines.", task)
	if err != nil {
		return "", err
	}
	calls, err := Parse(plan)
	if err != nil {
		return "", fmt.Errorf("plan rejected: %w", err)
	}
	// Worker: no model calls. A failed call cannot change the plan; its error
	// text becomes the evidence, and anything that depends on it fails too.
	evidence := map[string]string{}
	var report strings.Builder
	for _, c := range calls {
		res := a.Tools.Execute(ctx, kit.ToolCall{Name: c.Tool, Args: args(c, evidence)})
		text := res.Content
		if res.IsError {
			text = "ERROR: " + text
		}
		evidence[c.Var] = text
		a.Trace.Log("worker", "run", "%s = %s[%s] -> %s", c.Var, c.Tool, c.Input, text)
		fmt.Fprintf(&report, "%s = %s[%s]: %s\n", c.Var, c.Tool, c.Input, text)
	}
	return kit.Ask(ctx, a.Model, "solver",
		"Answer from the evidence. If evidence has errors, say what is unknown; do not guess.",
		"Task: "+task+"\nEvidence:\n"+report.String())
}

func tools() *kit.Registry {
	return kit.NewRegistry(
		planio.Lookup("price", "Price of an item in cents.", map[string]string{"apple": "60", "pear": "85"}),
		planio.Sum(),
	)
}
