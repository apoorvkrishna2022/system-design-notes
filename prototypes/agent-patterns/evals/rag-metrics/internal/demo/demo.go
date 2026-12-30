// Package demo is the narrated run.
package demo

import (
	"context"
	"errors"
	"fmt"
	"io"

	kit "prototypes/agent-patterns/internal/agentkit"

	"prototypes/agent-patterns/evals/rag-metrics/internal/repository"
	"prototypes/agent-patterns/evals/rag-metrics/internal/retrieval"
	"prototypes/agent-patterns/evals/rag-metrics/internal/service"
)

// Evaluator wires the demo data to a retriever and verifier.
func Evaluator(m kit.Model, r retrieval.Retriever, v service.Verifier) service.Evaluator {
	store := repository.NewMemory(chunks, cases)
	return service.Evaluator{Chunks: store, Cases: store, Retriever: r, Verifier: v, Answerer: m, K: 2}
}

// Run prints the comparison.
func Run(ctx context.Context, w io.Writer, model kit.Model, banner string) error {
	tr := kit.NewTrace(w)
	tr.Width = 200
	fmt.Fprintln(w, banner)
	budget := kit.NewBudget(kit.Limits{MaxCalls: 40})
	m := kit.Limit(model, budget)

	configs := []struct {
		title string
		r     retrieval.Retriever
		v     service.Verifier
	}{
		{"naive retriever + naive verifier", retrieval.Count{}, service.Lexical{Threshold: 0.7}},
		{"BM25 retriever + naive verifier", retrieval.BM25{}, service.Lexical{Threshold: 0.7}},
		{"BM25 retriever + judge verifier", retrieval.BM25{}, service.Judge{Model: kit.Traced(m, tr)}},
	}
	for _, c := range configs {
		tr.Section("%s", c.title)
		scores, err := Evaluator(m, c.r, c.v).Run(ctx)
		if err != nil {
			return err
		}
		fmt.Fprintf(w, "%-9s %-22s %9s %7s %8s\n", "case", "retrieved", "precision", "recall", "faithful")
		for _, s := range scores {
			fmt.Fprintf(w, "%-9s %-22s %9.2f %7.2f %8.2f\n", s.CaseID, fmt.Sprint(s.Retrieved), s.ContextPrecision, s.ContextRecall, s.Faithfulness)
			fmt.Fprintf(w, "          answer: %s\n", s.Answer)
			for _, u := range s.Unsupported {
				fmt.Fprintf(w, "          unsupported: %s\n", u)
			}
		}
	}

	if _, scripted := model.(*kit.Fake); scripted {
		tr.Section("what fooled the naive eval")
		fmt.Fprintln(w, "1. Word overlap cannot tell 60 days from 30 days; compare the returns row across verifiers.")
		fmt.Fprintln(w, "2. Faithfulness is not correctness: the shipping answer repeats a stale chunk. Context recall exposes it.")
	}

	tr.Section("failure case: the judge replies with prose instead of JSON")
	broken := kit.NewFake(kit.Say("Looks supported to me!"), kit.Say("Yes, all good."))
	_, err := service.Judge{Model: kit.Traced(broken, tr)}.Verify(ctx, []string{"Refunds are instant"}, chunks[:1])
	if !errors.Is(err, service.ErrBadVerdict) {
		return fmt.Errorf("expected a bad-verdict error, got %v", err)
	}
	fmt.Fprintf(w, "rejected after one retry, nothing counted as supported: %v\n", err)
	fmt.Fprintln(w, "\nbudget:", budget)
	return nil
}
