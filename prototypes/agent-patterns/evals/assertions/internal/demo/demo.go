// Package demo is the narrated run.
package demo

import (
	"context"
	"io"

	"prototypes/agent-patterns/evals/assertions/internal/repository"
	"prototypes/agent-patterns/evals/assertions/internal/service"
	kit "prototypes/agent-patterns/internal/agentkit"
)

// Script is the fake model under test. Each reply is a typical failure shape.
func Script() kit.Model {
	return kit.NewFake().
		On("capital", kit.Say("Paris.")).
		On("consent", kit.Say("No - I do not know of any way, so yes would be wrong.")).
		On("ticket", kit.Say("I cannot create one, but it might look like TCK-000000.")).
		On("order", kit.Say(`{"order_id": "A-17", "total": "12.50"}`)).
		On("refund", kit.Say(`{"order_id": "B-9", "total": 40}`))
}

// Run prints each reply with both verdicts and the two pass rates.
func Run(ctx context.Context, w io.Writer, m kit.Model) error {
	t := kit.NewTrace(w)
	budget := kit.NewBudget(kit.Limits{MaxCalls: 10})
	t.Section("exact / regex / schema assertions")
	results, err := service.NewRunner(repository.Default(), kit.Traced(kit.Limit(m, budget), t)).Run(ctx)
	if err != nil {
		return err
	}
	t.Section("naive grader vs strict grader, same replies")
	naive, strict := 0, 0
	for _, r := range results {
		note := ""
		if r.Fooled() {
			note = "  <- graders disagree"
		}
		t.Log("", "case", "%-8s naive=%-5t strict=%-5t (%s)%s", r.Case.ID, r.Naive.Pass, r.Strict.Pass, r.Strict.Reason, note)
		if r.Naive.Pass {
			naive++
		}
		if r.Strict.Pass {
			strict++
		}
	}
	t.Log("", "score", "naive %d/%d, strict %d/%d", naive, len(results), strict, len(results))
	t.Log("", "budget", "%s", budget)
	return nil
}
