// Package demo compares a naive test set with a dimension-driven one.
package demo

import (
	"context"
	"fmt"
	"io"
	"strings"

	"prototypes/agent-patterns/evals/synthetic-testgen/internal/domain"
	"prototypes/agent-patterns/evals/synthetic-testgen/internal/repository"
	"prototypes/agent-patterns/evals/synthetic-testgen/internal/service"
	kit "prototypes/agent-patterns/internal/agentkit"
)

// ScriptedWriter fills a sentence template from the tuple in the prompt.
func ScriptedWriter() kit.Model {
	ask := map[string]string{"refund": "I want my money back", "cancel": "stop my subscription", "invoice": "send me the bill"}
	hi := map[string]string{"refund": "mera paisa wapas karo", "cancel": "subscription band karo", "invoice": "bill bhej do"}
	return kit.NewFake().Default(func(req kit.Request) (*kit.Response, error) {
		p := strings.Split(req.Messages[0].Text, " | ")
		if len(p) != 4 {
			return kit.Say("")(req)
		}
		q := ask[p[0]]
		if p[2] == "hinglish" {
			q = hi[p[0]]
		}
		q = map[string]string{"new": "Just signed up and ", "returning": "Been here a year, ", "angry": "THIS IS UNACCEPTABLE!! "}[p[1]] + q
		if p[3] == "complete" {
			q += ", order 4417"
		}
		return kit.Say(q)(req)
	})
}

// bug is the system under test: it mishandles cancellations written in Hinglish.
func bug(t domain.Tuple) bool { return t[0] == "cancel" && t[2] == "hinglish" }

func failures(ts []domain.Tuple) (n int) {
	for _, t := range ts {
		if bug(t) {
			n++
		}
	}
	return
}

// Run executes the demo.
func Run(ctx context.Context, w io.Writer, opts *kit.Options, repo repository.Dimensions) error {
	live, err := opts.Select(ScriptedWriter())
	if err != nil {
		return err
	}
	budget := kit.NewBudget(kit.Limits{MaxCalls: 20})
	model := sample(kit.Limit(live, budget), w, 2)
	fmt.Fprintln(w, opts.Banner())
	all := service.Product(repo.All(), repo.Valid)
	const n = 9
	naive, spread := all[:n], service.FarthestPoint(all, n)
	fmt.Fprintf(w, "%d valid combinations, budget %d test cases\n\n", len(all), n)
	for _, s := range []struct {
		name string
		t    []domain.Tuple
	}{{"first N (naive)", naive}, {"farthest point", spread}} {
		fmt.Fprintf(w, "%-18s pair coverage %3.0f%%, cases hitting the hidden bug: %d\n", s.name, 100*service.PairCoverage(s.t, all), failures(s.t))
	}
	kept, rejected, err := service.Generate(ctx, model, spread)
	if err != nil {
		return err
	}
	fmt.Fprintln(w, "\ngenerated cases (a person still reads a sample of these):")
	for _, c := range kept {
		fmt.Fprintf(w, "  %-52s %q\n", c.Tuple, c.Query)
	}
	for _, r := range rejected {
		fmt.Fprintln(w, "  rejected", r)
	}
	a, b := "I want a refund for my order", "I want a refund for my orders"
	_, why := service.Accept(b, []domain.Case{{Tuple: domain.Tuple{"first"}, Query: a}})
	fmt.Fprintf(w, "\nfailure case, unstructured prompting tends to repeat itself: %q vs %q similarity %.2f -> %s\n",
		a, b, service.Similarity(a, b), why)
	fmt.Fprintln(w, budget)
	return nil
}
