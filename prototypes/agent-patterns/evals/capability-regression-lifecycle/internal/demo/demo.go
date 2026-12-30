// Package demo ships four model versions through the lifecycle.
package demo

import (
	"context"
	"fmt"
	"io"
	"strings"

	"prototypes/agent-patterns/evals/capability-regression-lifecycle/internal/repository"
	"prototypes/agent-patterns/evals/capability-regression-lifecycle/internal/service"
	kit "prototypes/agent-patterns/internal/agentkit"
)

// Versions are the scripted releases: for each prompt, how many of 3 trials pass.
var Versions = []struct {
	Name  string
	Skill map[string]int
}{
	{"v1", map[string]int{"add": 3, "reverse": 1}},
	{"v2", map[string]int{"add": 3, "reverse": 3, "count": 2}},
	{"v3", map[string]int{"reverse": 3, "count": 3, "plan": 3}}, // add breaks
	{"v4", map[string]int{"add": 3, "reverse": 3, "count": 3, "plan": 3}},
}

// Fake scripts one version.
func Fake(skill map[string]int) *kit.Fake {
	answers := map[string]struct{ id, want string }{}
	for _, t := range repository.Seed() {
		answers[t.Prompt] = struct{ id, want string }{t.ID, t.Want}
	}
	seen := map[string]int{}
	return kit.NewFake().Default(func(r kit.Request) (*kit.Response, error) {
		a := answers[r.Messages[0].Text]
		seen[a.id]++
		if (seen[a.id]-1)%3 < skill[a.id] {
			return kit.Say(a.want)(r)
		}
		return kit.Say("not sure")(r)
	})
}

// Run ships each version against the stored suite. In live mode the same real
// model is evaluated once per "release".
func Run(ctx context.Context, w io.Writer, suite repository.Suites, opts *kit.Options) error {
	tr := kit.NewTrace(w)
	tr.Log("", "info", "%s", opts.Banner())
	budget := kit.NewBudget(kit.Limits{MaxCalls: len(Versions) * len(repository.Seed()) * service.DefaultPolicy.Trials})
	for _, v := range Versions {
		model, err := opts.Select(Fake(v.Skill))
		if err != nil {
			return err
		}
		rel, err := service.Evaluate(ctx, kit.Limit(model, budget), suite, v.Name, service.DefaultPolicy)
		if err != nil {
			return err
		}
		tr.Section("release %s", rel.Name)
		var parts []string
		for _, r := range rel.Results {
			parts = append(parts, fmt.Sprintf("%s[%s]=%d/%d", r.ID, r.Suite[:3], r.Passed, r.Trials))
		}
		tr.Log("", "results", "%s", strings.Join(parts, " "))
		tr.Log("", "naive", "overall pass rate %.2f", service.Overall(rel))
		if len(rel.Blocked) > 0 {
			tr.Log("", "gate", "BLOCKED by regression tasks %v", rel.Blocked)
		} else {
			tr.Log("", "gate", "ship; graduated %v", rel.Graduated)
		}
		if rel.Saturated {
			tr.Log("", "warn", "capability suite is saturated: write harder tasks")
		}
		if len(rel.Suspect) > 0 {
			tr.Log("", "warn", "never passed, audit the task itself: %v", rel.Suspect)
		}
	}
	tr.Log("", "cost", "%s", budget)
	return nil
}
