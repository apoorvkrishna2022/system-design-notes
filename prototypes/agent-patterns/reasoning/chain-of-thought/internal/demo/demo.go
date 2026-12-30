// Package demo narrates the chain-of-thought scenarios.
package demo

import (
	"context"
	"fmt"
	"io"

	kit "prototypes/agent-patterns/internal/agentkit"
	"prototypes/agent-patterns/reasoning/chain-of-thought/internal/repository"
	"prototypes/agent-patterns/reasoning/chain-of-thought/internal/service"
)

// The questions, with the truth computed from their own numbers.
const (
	Question = "A bakery fills 7 trays with 12 rolls each, sells 29, then bakes 2 more trays. How many rolls are there now?"
	Trap     = "A 30 metre rope is cut every 5 metres. How many cuts are needed?"
)

// Truth and TrapTruth grade the replies.
func Truth() int     { return 7*12 - 29 + 2*12 }
func TrapTruth() int { return 30/5 - 1 }

// Scripts returns the fake's replies for the three scenarios.
func Scripts() (direct, chain, trap *kit.Fake) {
	direct = kit.NewFake(kit.Say("Answer: 84"))
	chain = kit.NewFake(
		kit.Say("Step: 7 * 12 = 84\nStep: 84 - 29 = 65\nStep: 65 + 24 = 89\nAnswer: 89"), // slip in step 2
		kit.Say("Step: 7 * 12 = 84\nStep: 84 - 29 = 55\nStep: 2 * 12 = 24\nStep: 55 + 24 = 79\nAnswer: 79"),
	)
	trap = kit.NewFake(kit.Say("Step: 30 / 5 = 6\nAnswer: 6")) // right arithmetic, wrong model of the problem
	return direct, chain, trap
}

// Run executes the scenarios.
func Run(ctx context.Context, w io.Writer, opts *kit.Options) error {
	tr := kit.NewTrace(w)
	direct, chain, trap := Scripts()
	run := func(title string, fake *kit.Fake, question string, truth int, useChain bool) error {
		live, err := opts.Select(fake)
		if err != nil {
			return err
		}
		budget := kit.NewBudget(kit.Limits{MaxCalls: 5})
		s := service.NewSolver(kit.Traced(kit.Limit(live, budget), tr), repository.Default(), tr)
		tr.Section("%s", title)
		solve := s.Direct
		if useChain {
			solve = s.Chain
		}
		res, err := solve(ctx, question)
		if err != nil {
			fmt.Fprintln(w, "gave up:", err)
		} else {
			fmt.Fprintf(w, "answer %d, verified=%t, correct=%t (truth %d)\n", res.Answer, res.Verified, res.Answer == truth, truth)
		}
		fmt.Fprintln(w, "cost:", budget)
		return nil
	}
	if err := run("1. direct answer: nothing to check", direct, Question, Truth(), false); err != nil {
		return err
	}
	if err := run("2. chain of thought: a slip is caught and repaired", chain, Question, Truth(), true); err != nil {
		return err
	}
	return run("3. limit: verified steps can still be the wrong steps", trap, Trap, TrapTruth(), true)
}
