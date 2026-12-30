// Package service grades tool calls. It never executes them: the question is
// only whether the request the model made is the right one.
package service

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	kit "prototypes/agent-patterns/internal/agentkit"

	"prototypes/agent-patterns/evals/tool-call-eval/internal/domain"
	"prototypes/agent-patterns/evals/tool-call-eval/internal/matching"
)

// Grader judges the calls made for one case.
type Grader interface {
	Name() string
	Grade(c domain.Case, calls []kit.ToolCall) domain.Verdict
}

func pass() domain.Verdict { return domain.Verdict{Pass: true} }

func fail(format string, a ...any) domain.Verdict {
	return domain.Verdict{Reason: fmt.Sprintf(format, a...)}
}

// NameOnly is naive grader 1: did each expected tool get called? Arguments and
// extra calls are ignored, so it passes calls that would do the wrong thing.
type NameOnly struct{}

// Name implements Grader.
func (NameOnly) Name() string { return "name-only" }

// Grade implements Grader.
func (NameOnly) Grade(c domain.Case, calls []kit.ToolCall) domain.Verdict {
	for _, e := range c.Expected {
		if !slices.ContainsFunc(calls, func(a kit.ToolCall) bool { return a.Name == e.Name }) {
			return fail("%s not called", e.Name)
		}
	}
	return pass()
}

// Exact is naive grader 2: the calls must be textually identical to the first
// acceptable value of every argument, in the listed order. It fails calls that
// are perfectly good.
type Exact struct{}

// Name implements Grader.
func (Exact) Name() string { return "string-exact" }

// Grade implements Grader.
func (Exact) Grade(c domain.Case, calls []kit.ToolCall) domain.Verdict {
	if len(calls) != len(c.Expected) {
		return fail("want %d calls, got %d", len(c.Expected), len(calls))
	}
	for i, e := range c.Expected {
		args := map[string]any{}
		for k, v := range e.Args {
			if v[0] != nil {
				args[k] = v[0]
			}
		}
		want, _ := json.Marshal(args)
		if calls[i].Name != e.Name || string(calls[i].Args) != string(want) {
			return fail("call %d differs from %s %s", i+1, e.Name, want)
		}
	}
	return pass()
}

// Structured checks in order: tool exists, arguments satisfy the schema, then a
// one-to-one match of expected and actual calls with normalised values.
type Structured struct{ Tools []kit.ToolDef }

// Name implements Grader.
func (Structured) Name() string { return "structured" }

// Grade implements Grader.
func (g Structured) Grade(c domain.Case, calls []kit.ToolCall) domain.Verdict {
	for _, a := range calls {
		i := slices.IndexFunc(g.Tools, func(t kit.ToolDef) bool { return t.Name == a.Name })
		if i < 0 {
			return fail("hallucinated tool %q", a.Name)
		}
		if err := g.Tools[i].Schema.Validate(a.Args); err != nil {
			return fail("schema: %v", err)
		}
	}
	if len(c.Expected) == 0 && len(calls) > 0 {
		return fail("should not have called any tool, called %s", calls[0].Name)
	}
	n := Matched(c.Expected, calls)
	switch {
	case n < len(c.Expected):
		return fail("wrong or missing call: %d of %d expected calls matched", n, len(c.Expected))
	case len(calls) > n:
		return fail("%d extra call(s)", len(calls)-n)
	}
	return pass()
}

// Matched is how many expected calls pair off with distinct actual calls.
func Matched(expected []domain.Expected, calls []kit.ToolCall) int {
	return matching.Max(len(expected), len(calls), func(i, j int) bool { return satisfies(calls[j], expected[i]) })
}

func satisfies(a kit.ToolCall, e domain.Expected) bool {
	var args map[string]any
	if a.Name != e.Name || json.Unmarshal(a.Args, &args) != nil {
		return false
	}
	for k := range args {
		if _, ok := e.Args[k]; !ok {
			return false
		}
	}
	for k, accepted := range e.Args {
		got, present := args[k]
		ok := slices.ContainsFunc(accepted, func(want any) bool {
			if want == nil {
				return !present
			}
			return present && canon(want) == canon(got)
		})
		if !ok {
			return false
		}
	}
	return true
}

// canon turns a value into a comparable string: case and surrounding space are
// ignored, 100 equals 100.0, and list order does not matter.
func canon(v any) string {
	switch x := v.(type) {
	case string:
		return fmt.Sprintf("%q", strings.ToLower(strings.TrimSpace(x)))
	case int:
		return canon(float64(x))
	case []any:
		parts := make([]string, len(x))
		for i, e := range x {
			parts[i] = canon(e)
		}
		slices.Sort(parts)
		return "[" + strings.Join(parts, ",") + "]"
	}
	b, _ := json.Marshal(v)
	return string(b)
}
