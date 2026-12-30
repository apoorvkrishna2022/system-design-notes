// Package demo compares two prompt versions.
package demo

import (
	"context"
	"fmt"
	"io"
	"strings"

	"prototypes/agent-patterns/evals/eval-harness/internal/domain"
	"prototypes/agent-patterns/evals/eval-harness/internal/repository"
	"prototypes/agent-patterns/evals/eval-harness/internal/service"
	kit "prototypes/agent-patterns/internal/agentkit"
)

var cases = []domain.Case{
	{ID: "refund", Input: "I want my money back", Want: "billing"},
	{ID: "invoice", Input: "send the invoice", Want: "billing"},
	{ID: "charged-twice", Input: "you charged me twice", Want: "billing"},
	{ID: "parcel", Input: "parcel not here", Want: "shipping"},
	{ID: "address", Input: "change delivery address", Want: "shipping"},
	{ID: "hacked", Input: "someone is in my account", Want: "security", Critical: true},
}

const (
	v1 = "Classify as billing, shipping or security. One word."
	v2 = "Classify as billing, shipping or security. One word. Money matters are billing."
)

// Scripted: v1 misses money words, v2 fixes them but now sends "account" to
// billing. "address" is flaky under v2.
func Scripted() kit.Model {
	calls := 0
	return kit.NewFake().Default(func(req kit.Request) (*kit.Response, error) {
		in, money := req.Messages[0].Text, strings.Contains(req.System, "Money")
		out := "shipping"
		switch {
		case strings.Contains(in, "account"):
			out = "security"
			if money {
				out = "billing"
			}
		case strings.Contains(in, "invoice"), money && (strings.Contains(in, "money") || strings.Contains(in, "charged")):
			out = "billing"
		case strings.Contains(in, "address") && money:
			calls++ // safe: the harness calls sequentially
			if calls%3 == 0 {
				out = "billing"
			}
		}
		return kit.Say(out)(req)
	})
}

// Run executes the demo.
func Run(ctx context.Context, w io.Writer, opts *kit.Options, repo repository.Runs) error {
	live, err := opts.Select(Scripted())
	if err != nil {
		return err
	}
	budget := kit.NewBudget(kit.Limits{MaxCalls: 40})
	model := sample(kit.Limit(live, budget), w, 2)
	fmt.Fprintln(w, opts.Banner())
	for _, p := range [][2]string{{"run-v1", v1}, {"run-v2", v2}} {
		r, err := service.Evaluate(ctx, model, p[0], p[1], cases, 3)
		if err != nil {
			return err
		}
		if err := repo.Save(r); err != nil {
			return err
		}
		fmt.Fprintf(w, "saved %s: prompt %s, dataset %s\n", r.Name, r.PromptHash, r.DatasetHash)
	}
	a, err := repo.Load("run-v1")
	if err != nil {
		return err
	}
	b, err := repo.Load("run-v2")
	if err != nil {
		return err
	}
	d, err := service.Compare(a, b, cases)
	if err != nil {
		return err
	}
	fmt.Fprintf(w, "\nNAIVE: pass rate %.0f%% -> %.0f%%, ship it\n", 100*d.Before, 100*d.After)
	fmt.Fprintf(w, "case by case: fixed %v, broke %v, flaky in v2 %v\nrelease blocked: %v (critical case broke)\n", d.Fixed, d.Broke, d.Flaky, d.Block)
	edited := append(cases[:len(cases)-1:len(cases)-1], domain.Case{ID: "hacked", Input: "someone is in my account", Want: "billing", Critical: true})
	b.DatasetHash = service.Hash(edited)
	_, err = service.Compare(a, b, cases)
	fmt.Fprintf(w, "\nfailure case, someone \"fixes\" the expected answer and compares anyway:\n  %v\n%s\n", err, budget)
	return nil
}
