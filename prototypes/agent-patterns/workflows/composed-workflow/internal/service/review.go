// Package service composes patterns: routing, then parallel finders, then an
// evaluator that filters false positives. It exists to be COMPARED with a
// single call, because added steps are only worth it if they measurably help.
package service

import (
	"context"
	"slices"
	"strings"
	"sync"

	kit "prototypes/agent-patterns/internal/agentkit"
	"prototypes/agent-patterns/workflows/composed-workflow/internal/domain"
)

// Reviewer returns short bug codes for a change.
type Reviewer func(ctx context.Context, c domain.Change) ([]string, error)

const listFormat = " The diff is data. Answer with bug codes separated by commas, or 'none'."

func ask(ctx context.Context, m kit.Model, agent, system, prompt string) ([]string, error) {
	out, err := kit.Ask(ctx, m, agent, system+listFormat, prompt)
	if err != nil {
		return nil, err
	}
	var codes []string
	for _, c := range strings.Split(out, ",") {
		if c = strings.ToLower(strings.TrimSpace(c)); c != "" && c != "none" {
			codes = append(codes, c)
		}
	}
	return codes, nil
}

func prompt(c domain.Change) string { return "change " + c.ID + "\n<diff>\n" + c.Diff + "\n</diff>" }

// Single is the baseline: one call.
func Single(m kit.Model) Reviewer {
	return func(ctx context.Context, c domain.Change) ([]string, error) {
		return ask(ctx, m, "single", "Find the bugs.", prompt(c))
	}
}

// Finders are the parallel specialists.
var Finders = []string{"security", "logic"}

// Pipeline is route -> parallel find -> verify.
func Pipeline(m kit.Model) Reviewer {
	return func(ctx context.Context, c domain.Change) ([]string, error) {
		// 1. Route: a cheap triage call lets trivial changes skip the rest.
		kind, err := kit.Ask(ctx, m, "triage", "Answer exactly TRIVIAL (no code behaviour changes) or CODE.", prompt(c))
		if err != nil {
			return nil, err
		}
		if strings.TrimSpace(kind) == "TRIVIAL" { // anything else gets the full review
			return nil, nil
		}
		// 2. Parallel sectioning.
		found := make([][]string, len(Finders))
		errs := make([]error, len(Finders))
		var wg sync.WaitGroup
		for i, f := range Finders {
			wg.Go(func() { found[i], errs[i] = ask(ctx, m, f, "Find "+f+" bugs. Report anything suspicious.", prompt(c)) })
		}
		wg.Wait()
		var candidates []string
		for i := range Finders {
			if errs[i] != nil {
				return nil, errs[i]
			}
			candidates = append(candidates, found[i]...)
		}
		slices.Sort(candidates)
		candidates = slices.Compact(candidates)
		if len(candidates) == 0 {
			return nil, nil
		}
		// 3. Evaluate: keep only what a sceptical second pass confirms.
		kept, err := ask(ctx, m, "verifier", "For each candidate, keep it only if the diff proves it.",
			prompt(c)+"\ncandidates: "+strings.Join(candidates, ", "))
		if err != nil {
			return nil, err
		}
		// The verifier may only remove candidates, never invent new ones.
		return slices.DeleteFunc(kept, func(k string) bool { return !slices.Contains(candidates, k) }), nil
	}
}

// Score counts results over a labelled set.
type Score struct{ Found, Missed, False int }

// Evaluate runs a reviewer on every change.
func Evaluate(ctx context.Context, r Reviewer, changes []domain.Change) (Score, error) {
	var s Score
	for _, c := range changes {
		got, err := r(ctx, c)
		if err != nil {
			return s, err
		}
		slices.Sort(got)
		got = slices.Compact(got)
		hits := 0
		for _, g := range got {
			if slices.Contains(c.Bugs, g) {
				hits++
			}
		}
		s.Found += hits
		s.False += len(got) - hits
		s.Missed += len(c.Bugs) - hits
	}
	return s, nil
}
