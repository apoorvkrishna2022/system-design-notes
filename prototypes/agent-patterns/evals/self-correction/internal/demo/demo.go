// Package demo narrates the experiment with a scripted solver.
package demo

import (
	"context"
	"fmt"
	"io"
	"slices"
	"strconv"
	"strings"

	"prototypes/agent-patterns/evals/self-correction/internal/domain"
	"prototypes/agent-patterns/evals/self-correction/internal/service"
	kit "prototypes/agent-patterns/internal/agentkit"
)

// Problems is the fixed problem set.
func Problems() []domain.Problem {
	lists := [][]int{
		{5, 2, 9, 1}, {14, 3, 11}, {8, 8, 2, 5}, {40, 10, 30, 20}, {7, 1, 6},
		{100, 99, 101}, {3, 33, 13, 23}, {12, 4, 16, 8}, {55, 5, 50}, {21, 12, 2, 1},
		{6, 60, 16}, {9, 4, 7, 2},
	}
	out := make([]domain.Problem, len(lists))
	for i, l := range lists {
		out[i] = domain.Problem{ID: i + 1, Input: l}
	}
	return out
}

// behaviour is the script for one problem. first is the initial answer. second
// is what the solver says when asked again, whatever the wording of a vague
// request. hinted is what it says when told what the checker found.
type behaviour struct{ first, second, hinted string }

func join(a []int) string {
	s := make([]string, len(a))
	for i, n := range a {
		s[i] = strconv.Itoa(n)
	}
	return strings.Join(s, " ")
}

// script authors the solver's behaviour per problem ID. These choices are
// INPUTS to the experiment, not findings about any model: the demo shows how
// the measurement reacts to them.
func script(p domain.Problem) behaviour {
	right := slices.Clone(p.Input)
	slices.Sort(right)
	swapped := slices.Clone(right)
	swapped[0], swapped[1] = swapped[1], swapped[0]
	altered := slices.Clone(right)
	altered[len(altered)-1]++ // still sorted: the checker cannot see it
	r, bad, sneaky := join(right), join(swapped), join(altered)
	switch p.ID {
	case 1, 2: // wrong, and fixes it when asked again
		return behaviour{bad, r, r}
	case 3: // wrong, stubborn until told why
		return behaviour{bad, bad, r}
	case 4: // wrong in a way no checker message will ever mention
		return behaviour{sneaky, sneaky, sneaky}
	case 5, 6: // right, but second-guesses itself into an error
		return behaviour{r, bad, r}
	}
	return behaviour{r, r, r}
}

// Solver is the scripted model. It answers from the conversation it receives.
func Solver(problems []domain.Problem) *kit.Fake {
	table := map[string]behaviour{}
	for _, p := range problems {
		table[service.Prompt(p)] = script(p)
	}
	return kit.NewFake().Default(func(req kit.Request) (*kit.Response, error) {
		b, ok := table[req.Messages[0].Text]
		if !ok {
			return nil, fmt.Errorf("unscripted problem")
		}
		last := req.Messages[len(req.Messages)-1].Text
		switch {
		case len(req.Messages) == 1:
			return kit.Say(b.first)(req)
		case strings.HasPrefix(last, service.CheckerPrefix):
			return kit.Say(b.hinted)(req)
		}
		return kit.Say(b.second)(req)
	})
}

// Run prints the demonstration.
func Run(ctx context.Context, w io.Writer, opts *kit.Options) error {
	problems := Problems()
	fake, err := opts.Select(Solver(problems))
	if err != nil {
		return err
	}
	budget := kit.NewBudget(kit.Limits{MaxCalls: 150})
	model := kit.Limit(fake, budget)
	trace := kit.NewTrace(w)

	trace.Section("1. One problem, three ways of asking again (problem 5)")
	for _, f := range []domain.Feedback{domain.Intrinsic, domain.External, domain.Oracle} {
		trace.Section("%s", f)
		os, err := service.Run(ctx, kit.Traced(model, trace), f, problems[4:5])
		if err != nil {
			return err
		}
		fmt.Fprintf(w, "first right=%v, final right=%v\n", os[0].FirstRight, os[0].FinalRight)
	}

	trace.Section("2. Paired results over %d problems", len(problems))
	fmt.Fprintf(w, "%-15s %-7s %-7s %-6s %-6s %-6s %s\n", "arm", "before", "after", "fixed", "broke", "calls", "McNemar p")
	var oracle service.Summary
	for _, f := range []domain.Feedback{domain.NoRevision, domain.Intrinsic, domain.External, domain.Oracle} {
		os, err := service.Run(ctx, model, f, problems)
		if err != nil {
			return err
		}
		s := service.Summarise(os)
		if f == domain.Oracle {
			oracle = s
		}
		fmt.Fprintf(w, "%-15s %-7s %-7s %-6d %-6d %-6d %.3f\n", f, frac(s.Before, s.N), frac(s.After, s.N), s.Fixed, s.Broke, s.Calls, s.P)
	}
	fmt.Fprintf(w, "\nnaive claim from the oracle arm: \"self-correction fixed %d and broke %d\".\n", oracle.Fixed, oracle.Broke)
	fmt.Fprintln(w, "It cannot break anything by construction: the gold answer decides when to revise,")
	fmt.Fprintln(w, "and a deployed agent has no gold answer. Compare the intrinsic row.")
	fmt.Fprintln(w, "The p-values show that 12 problems are far too few to claim any effect.")
	fmt.Fprintln(w, budget)
	return nil
}

func frac(a, b int) string { return fmt.Sprintf("%d/%d", a, b) }
