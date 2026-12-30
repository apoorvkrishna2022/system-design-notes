// Package demo is the narrated run.
package demo

import (
	"context"
	"io"

	"prototypes/agent-patterns/evals/code-based-checks/internal/repository"
	"prototypes/agent-patterns/evals/code-based-checks/internal/service"
	kit "prototypes/agent-patterns/internal/agentkit"
)

// Script is the fake model: one good invoice, one with a slipped total, one
// with an invented line that still "adds up".
func Script() kit.Model {
	return kit.NewFake().
		On("o1", kit.Say(`{"lines":[{"sku":"PEN","qty":4,"unit_cents":150},{"sku":"PAD","qty":2,"unit_cents":425}],"total_cents":1450}`)).
		On("o2", kit.Say(`{"lines":[{"sku":"INK","qty":3,"unit_cents":990},{"sku":"PEN","qty":1,"unit_cents":150}],"total_cents":3021}`)).
		On("o3", kit.Say(`{"lines":[{"sku":"PAD","qty":5,"unit_cents":425},{"sku":"BAG","qty":1,"unit_cents":100}],"total_cents":2225}`))
}

// Run compares "the output parses" with "the output is right".
func Run(ctx context.Context, w io.Writer, m kit.Model) error {
	t := kit.NewTrace(w)
	budget := kit.NewBudget(kit.Limits{MaxCalls: 6})
	t.Section("code-based checks on generated invoices")
	outcomes, err := service.NewRunner(repository.Default(), kit.Traced(kit.Limit(m, budget), t)).Run(ctx)
	if err != nil {
		return err
	}
	naive, strict := 0, 0
	for _, o := range outcomes {
		t.Section("order %s", o.OrderID)
		for _, f := range o.Report {
			status := "ok"
			if f.Err != nil {
				status = "FAIL " + f.Err.Error()
			}
			t.Log("", "check", "%-12s %s", f.Check, status)
		}
		if o.Report[0].Err == nil {
			naive++
		}
		if o.Report.Pass() {
			strict++
		}
	}
	t.Section("score")
	t.Log("", "naive", "format only: %d/%d pass", naive, len(outcomes))
	t.Log("", "checks", "all properties: %d/%d pass", strict, len(outcomes))
	t.Log("", "budget", "%s", budget)
	return nil
}
