// Package demo narrates a search that needs hidden tests, and one that fails.
package demo

import (
	"context"
	"errors"
	"fmt"
	"io"

	kit "prototypes/agent-patterns/internal/agentkit"
	"prototypes/agent-patterns/reflection/generator-verifier/internal/domain"
	"prototypes/agent-patterns/reflection/generator-verifier/internal/repository"
	"prototypes/agent-patterns/reflection/generator-verifier/internal/service"
	"prototypes/agent-patterns/reflection/internal/shared"
)

var problems = repository.Memory{"sum": domain.Problem{
	ID:     "sum",
	Spec:   "f(n) is the sum of the integers from 1 to n.",
	Public: []domain.Case{{N: 1, Want: 1}, {N: 2, Want: 3}},
	Hidden: []domain.Case{{N: 3, Want: 6}, {N: 10, Want: 55}, {N: 100, Want: 5050}},
}}

func Run(ctx context.Context, w io.Writer, opts *kit.Options) error {
	fmt.Fprintln(w, opts.Banner())
	scenarios := []struct {
		title string
		fake  *kit.Fake
	}{
		{"1. Wrong, overfitted and unsafe candidates are rejected; round 2 succeeds", kit.NewFake().
			On("gen-1", kit.Say("n*n"), kit.Say("n*(n+1)/2")).
			On("gen-2", kit.Say("2*n-1"), kit.Say("n*(n-1)/2")).
			On("gen-3", kit.Say(`os.Remove("x")`), kit.Say("n+n"))},
		{"2. Failure: nothing passes, so nothing is returned", kit.NewFake().
			On("gen-1", kit.Say("2*n-1"), kit.Say("2*n-1")).
			On("gen-2", kit.Say("n"), kit.Say("n*2")).
			On("gen-3", kit.Say("n/0"), kit.Say("3"))},
	}
	for _, s := range scenarios {
		model, trace, budget, err := shared.Setup(w, opts, s.fake, 6)
		if err != nil {
			return err
		}
		trace.Section("%s", s.title)
		formula, attempts, err := service.Search{Model: model, Problems: problems, Width: 3, Rounds: 2}.Run(ctx, "sum")
		for i, round := range attempts {
			for j, v := range round {
				fmt.Fprintf(w, "round %d gen-%d pass=%-5v %-14s %s\n", i+1, j+1, v.Passed, v.Formula, v.Reason)
			}
		}
		switch {
		case errors.Is(err, service.ErrNoSolution):
			fmt.Fprintf(w, "%v (%s)\n", err, budget)
		case err != nil:
			return err
		default:
			fmt.Fprintf(w, "accepted: %s (%s)\n", formula, budget)
		}
	}
	p, _ := problems.Get("sum")
	passed := 0
	for _, c := range p.Public {
		if v := service.Verify(domain.Problem{Public: []domain.Case{c}}, "2*n-1"); v.Passed {
			passed++
		}
	}
	fmt.Fprintf(w, "\n\"2*n-1\" passes %d of %d public tests: with public tests only it would have shipped.\n", passed, len(p.Public))
	return nil
}
