// Package demo narrates an error-analysis pass.
package demo

import (
	"context"
	"fmt"
	"io"
	"strings"

	"prototypes/agent-patterns/evals/error-analysis/internal/repository"
	"prototypes/agent-patterns/evals/error-analysis/internal/service"
	kit "prototypes/agent-patterns/internal/agentkit"
)

// ScriptedCoder maps key words of a note to a category.
func ScriptedCoder() kit.Model {
	keys := [][2]string{{"date", "wrong-date"}, {"long", "tone"}, {"rule", "invented-policy"}, {"policy", "invented-policy"}, {"person", "missed-handoff"}}
	return kit.NewFake().Default(func(req kit.Request) (*kit.Response, error) {
		for _, k := range keys {
			if strings.Contains(req.Messages[0].Text, k[0]) {
				return kit.Say(k[1])(req)
			}
		}
		return kit.Say("other")(req)
	})
}

// Run executes the demo.
func Run(ctx context.Context, w io.Writer, opts *kit.Options, repo repository.Traces) error {
	live, err := opts.Select(ScriptedCoder())
	if err != nil {
		return err
	}
	budget := kit.NewBudget(kit.Limits{MaxCalls: 40})
	model := sample(kit.Limit(live, budget), w, 2)
	fmt.Fprintln(w, opts.Banner())
	traces := repo.All()
	good := 0
	for _, t := range traces {
		if t.Severity < 3 {
			good++
		}
	}
	fmt.Fprintf(w, "\nNAIVE: one quality score = share of traces without serious failure = %.0f%% -> \"mostly fine\", and says nothing about what to fix\n",
		100*float64(good)/float64(len(traces)))
	rows, err := service.Analyse(ctx, model, repo.Taxonomy(), traces)
	if err != nil {
		return err
	}
	fmt.Fprintf(w, "\n%-16s %5s %7s %5s  example traces\n", "category", "count", "max sev", "risk")
	for _, r := range rows {
		fmt.Fprintf(w, "%-16s %5d %7d %5d  %v\n", r.Category, r.Count, r.MaxSev, r.Risk, r.Examples)
	}
	if len(rows) > 0 {
		most := rows[0]
		for _, r := range rows {
			if r.Count > most.Count {
				most = r
			}
		}
		fmt.Fprintf(w, "\nmost frequent: %s; highest risk: %s -> write the next evaluator for the highest risk\n", most.Category, rows[0].Category)
	}
	fmt.Fprintf(w, "new categories per batch of 5 traces: %v\n", service.Discovery(rows, len(traces), 5))
	got, err := service.Code(ctx, kit.NewFake(kit.Say("vibes-are-off")), repo.Taxonomy(), "odd reply")
	if err != nil {
		return err
	}
	fmt.Fprintf(w, "failure case: a coder that invents the category \"vibes-are-off\" is recorded as %q\n%s\n", got, budget)
	return nil
}
