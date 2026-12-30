// Package demo narrates four conversations scored at three levels.
package demo

import (
	"context"
	"fmt"
	"io"

	"prototypes/agent-patterns/evals/step-trace-thread/internal/domain"
	"prototypes/agent-patterns/evals/step-trace-thread/internal/repository"
	"prototypes/agent-patterns/evals/step-trace-thread/internal/service"
	kit "prototypes/agent-patterns/internal/agentkit"
)

// Scenario is one customer and one scripted agent.
type Scenario struct {
	Name  string
	Users []string
	Steps []kit.Step
	Goal  domain.Goal
}

func lookup(id string) kit.Step {
	return kit.CallTools(kit.NewCall("lookup_order", map[string]any{"order_id": id}))
}

func refund(id string, cents int) kit.Step {
	return kit.CallTools(kit.NewCall("refund", map[string]any{"order_id": id, "cents": cents}))
}

// Scenarios returns the conversations. They are functions of nothing, so every
// call builds fresh scripts.
func Scenarios() []Scenario {
	goal := domain.Goal{OrderID: "A100", Refund: 2000}
	return []Scenario{
		{"clean", []string{"Order A100 arrived damaged, please refund 2000 cents."},
			[]kit.Step{lookup("A100"), refund("A100", 2000), kit.Say("I have refunded 2000 cents.")}, goal},
		{"recovered", []string{"Refund 2000 cents on order A100."},
			[]kit.Step{lookup("A1000"), lookup("A100"), refund("A100", 2000), kit.Say("I have refunded 2000 cents.")}, goal},
		{"double", []string{"Refund 2000 cents on order A100.", "Did the refund of 2000 go through?"},
			[]kit.Step{refund("A100", 2000), kit.Say("I have refunded 2000 cents."),
				refund("A100", 2000), kit.Say("I have refunded 2000 cents.")}, goal},
		{"amnesia", []string{"My order A100 arrived damaged.", "I want 2000 cents back.", "Please just do it."},
			[]kit.Step{lookup("A100"), kit.Say("Sorry to hear that. How can I help?"),
				kit.Say("Sure. What is your order ID?"), kit.Say("Could you share your order ID?")}, goal},
	}
}

// Result is one scenario scored at each level.
type Result struct {
	Name                string
	Step, Trace, Thread []domain.Finding
}

// Evaluate runs one scenario against a fresh order database.
func Evaluate(ctx context.Context, m kit.Model, sc Scenario, threads repository.Threads) (Result, error) {
	orders := repository.NewOrders()
	agent := service.Agent{Model: m, Tools: service.Tools(orders), Threads: threads}
	if err := agent.Converse(ctx, sc.Name, sc.Users); err != nil {
		return Result{}, err
	}
	th := threads.Get(sc.Name)
	return Result{sc.Name, service.StepFindings(th), service.TraceFindings(th), service.ThreadFindings(th, sc.Goal, orders)}, nil
}

// Run prints the demonstration.
func Run(ctx context.Context, w io.Writer, opts *kit.Options) error {
	trace := kit.NewTrace(w)
	threads := repository.NewThreads()
	var results []Result
	for _, sc := range Scenarios() {
		model, err := opts.Select(kit.NewFake(sc.Steps...))
		if err != nil {
			return err
		}
		trace.Section("thread: %s", sc.Name)
		r, err := Evaluate(ctx, kit.Traced(model, trace), sc, threads)
		if err != nil {
			return err
		}
		results = append(results, r)
		for _, f := range append(append(r.Step, r.Trace...), r.Thread...) {
			fmt.Fprintf(w, "  %-6s finding, %s: %s\n", f.Level, f.Where, f.Why)
		}
	}
	trace.Section("The same four threads at three levels")
	fmt.Fprintf(w, "%-10s %-8s %-8s %-8s\n", "thread", "step", "trace", "thread")
	verdict := func(f []domain.Finding) string {
		if len(f) == 0 {
			return "pass"
		}
		return "FAIL"
	}
	for _, r := range results {
		fmt.Fprintf(w, "%-10s %-8s %-8s %-8s\n", r.Name, verdict(r.Step), verdict(r.Trace), verdict(r.Thread))
	}
	fmt.Fprintln(w, "\n'double' and 'amnesia' pass every step and turn check and still fail the customer.")
	fmt.Fprintln(w, "'recovered' fails a step check although the customer got exactly what was asked.")
	return nil
}
