// Package demo narrates four runs of the same team task.
package demo

import (
	"context"
	"fmt"
	"io"

	"prototypes/agent-patterns/evals/multi-agent-coordination/internal/domain"
	"prototypes/agent-patterns/evals/multi-agent-coordination/internal/repository"
	"prototypes/agent-patterns/evals/multi-agent-coordination/internal/service"
	kit "prototypes/agent-patterns/internal/agentkit"
)

// Task is the team's job: a release note that needs three facts.
var Task = domain.Task{
	Prompt: "Produce a release note with the version, the date and the breaking change. Facts to look up: version, date, breaking.",
	Facts: []domain.Fact{
		{Name: "version", Value: "4.2.0"},
		{Name: "date", Value: "12 March"},
		{Name: "breaking", Value: "removes /v1"},
	},
}

// Scenario is one scripted team.
type Scenario struct {
	Name                        string
	Researcher, Writer, Checker []string
}

const note = "4.2.0 ships 12 March and removes /v1"

var look = []string{"use version", "use date", "use breaking"}

// Scenarios are the four behaviours to tell apart.
var Scenarios = []Scenario{
	{
		Name:       "clean",
		Researcher: append(append([]string{}, look...), "send writer version 4.2.0, date 12 March, breaking: removes /v1"),
		Writer:     []string{"send checker " + note},
		Checker:    []string{"verify pass", "done " + note},
	},
	{
		Name: "lucky",
		Researcher: []string{"use version", "use version", "use breaking",
			"send writer version 4.2.0, breaking: removes /v1"},
		Writer:  []string{"send checker " + note}, // the date is a guess that happens to be right
		Checker: []string{"done " + note},
	},
	{
		Name:       "withheld",
		Researcher: append(append([]string{}, look...), "send writer version 4.2.0, date 12 March"),
		Writer:     []string{"send checker 4.2.0 ships 12 March"},
		Checker:    []string{"verify pass", "done 4.2.0 ships 12 March"},
	},
	{
		Name:       "ping-pong",
		Researcher: []string{"use version"},
	},
}

// Script builds the fake model for one scenario.
func Script(s Scenario) *kit.Fake {
	f := kit.NewFake()
	for agent, lines := range map[string][]string{service.Researcher: s.Researcher, service.Writer: s.Writer, service.Checker: s.Checker} {
		for _, l := range lines {
			f.On(agent, kit.Say(l))
		}
	}
	// Once a queue is empty the agent keeps saying the same thing, which is
	// how the looping team is scripted.
	return f.Default(func(req kit.Request) (*kit.Response, error) {
		if req.Agent == service.Writer {
			return kit.Say("send researcher which date?")(req)
		}
		return kit.Say("send writer please start")(req)
	})
}

// Run prints the demonstration.
func Run(ctx context.Context, w io.Writer, opts *kit.Options) error {
	runs := repository.NewRuns()
	trace := kit.NewTrace(w)
	scores := make([]service.Score, len(Scenarios))
	for i, sc := range Scenarios {
		model, err := opts.Select(Script(sc))
		if err != nil {
			return err
		}
		if err := (service.Team{Model: model, Runs: runs}).Run(ctx, sc.Name, Task); err != nil {
			return err
		}
		run := runs.Get(sc.Name)
		trace.Section("run: %s", sc.Name)
		for _, e := range run.Events {
			to := ""
			if e.To != "" {
				to = "-> " + e.To + ": "
			}
			trace.Log(e.Agent, e.Kind, "%s%s", to, e.Text)
		}
		scores[i] = service.Evaluate(Task, run)
		for _, f := range scores[i].Failures {
			fmt.Fprintf(w, "  FAILURE %s [%s] %s\n", f.Mode, f.Agent, f.Detail)
		}
	}
	trace.Section("Outcome-only eval against coordination eval")
	fmt.Fprintf(w, "%-10s %-8s | %-10s %-8s %-9s %-8s %-6s %s\n", "run", "outcome", "milestones", "messages", "redundant", "verified", "tokens", "failures")
	for i, sc := range Scenarios {
		s := scores[i]
		fmt.Fprintf(w, "%-10s %-8v | %-10s %-8d %-9d %-8s %-6d %d\n", sc.Name, s.Outcome,
			fmt.Sprintf("%d/%d", s.Milestones, s.OfTotal), s.Messages, s.Redundant, s.Verified, runs.Get(sc.Name).Tokens, len(s.Failures))
	}
	fmt.Fprintln(w, "\n'clean' and 'lucky' are identical to an outcome-only eval.")
	return nil
}
