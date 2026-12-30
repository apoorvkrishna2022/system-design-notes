// Package demo narrates the planning evaluation.
package demo

import (
	"context"
	"fmt"
	"io"
	"strings"

	"prototypes/agent-patterns/evals/planning-quality/internal/domain"
	"prototypes/agent-patterns/evals/planning-quality/internal/service"
	kit "prototypes/agent-patterns/internal/agentkit"
)

// Sample is a hand-written plan standing in for a model's answer.
type Sample struct {
	Name string
	Plan []string
}

func f(s string) []string { return strings.Fields(s) }

// Reference is the "golden" plan a naive evaluator compares with.
var Reference = f("backup migrate drain_a upgrade_a restore_a drain_b upgrade_b restore_b")

// Samples are chosen to break the naive scorers in different ways.
var Samples = []Sample{
	{"reference", Reference},
	{"b first", f("backup migrate drain_b upgrade_b restore_b drain_a upgrade_a restore_a")},
	{"wrong order", f("drain_a upgrade_a restore_a backup migrate drain_b upgrade_b restore_b")},
	{"outage", f("backup migrate drain_a drain_b upgrade_a upgrade_b restore_a restore_b")},
	{"detour", f("backup drain_a restore_a migrate drain_a upgrade_a restore_a drain_b upgrade_b restore_b")},
	{"invented step", f("backup migrate rolling_upgrade")},
	{"stops early", f("backup migrate drain_a upgrade_a restore_a")},
}

// Script is the scripted planner: a plan that breaks a precondition, then one
// that causes an outage, then a correct one.
func Script() *kit.Fake {
	say := func(i int) kit.Step { return kit.Say(strings.Join(Samples[i].Plan, "\n")) }
	return kit.NewFake(say(2), say(3), say(1))
}

// Run prints the demonstration.
func Run(ctx context.Context, w io.Writer, opts *kit.Options) error {
	model, err := opts.Select(Script())
	if err != nil {
		return err
	}
	world := domain.Upgrade()
	trace := kit.NewTrace(w)

	best, ok := service.ShortestPlan(world)
	if !ok {
		return fmt.Errorf("world has no solution")
	}
	trace.Section("1. Same plans, three scorers (plans here are hand-written samples)")
	fmt.Fprintf(w, "shortest safe plan found by search: %d steps\n\n", len(best))
	fmt.Fprintf(w, "%-14s %-6s %-5s | %-5s %-5s %-6s %s\n", "plan", "exact", "F1", "valid", "goal", "effic", "first problem")
	for _, s := range Samples {
		r := service.Evaluate(world, s.Plan)
		problem := r.FailedWhy
		if len(r.Violations) > 0 {
			problem = r.Violations[0]
		}
		if problem == "" && r.GoalMet < r.GoalTotal {
			problem = "goal incomplete"
		}
		if len(r.Redundant) > 0 {
			problem = fmt.Sprintf("redundant steps %v", r.Redundant)
		}
		fmt.Fprintf(w, "%-14s %-6v %-5.2f | %-5v %d/%-3d %-6.2f %s\n", s.Name,
			service.ExactMatch(s.Plan, Reference), service.ActionF1(s.Plan, Reference),
			r.Valid(), r.GoalMet, r.GoalTotal, r.Efficiency(), problem)
	}
	fmt.Fprintln(w, "\nnaive scorers fooled: 'wrong order' and 'outage' have F1 1.00 yet are unusable;")
	fmt.Fprintln(w, "'b first' is as good as the reference yet fails exact match.")

	trace.Section("2. Planner in a loop with the validator")
	attempts, err := service.PlanWithFeedback(ctx, kit.Traced(model, trace), world)
	if err != nil {
		return err
	}
	for i, a := range attempts {
		fmt.Fprintf(w, "attempt %d: valid=%v goal %d/%d violations=%d\n", i+1, a.Report.Valid(), a.Report.GoalMet, a.Report.GoalTotal, len(a.Report.Violations))
	}
	if n := len(attempts); n > 0 {
		fmt.Fprintf(w, "first-shot valid: %v; valid after validator feedback: %v (%d model calls)\n",
			attempts[0].Report.Valid(), attempts[n-1].Report.Valid(), n)
	}
	return nil
}
