// Package demo narrates the least-to-most scenarios.
package demo

import (
	"context"
	"fmt"
	"io"

	kit "prototypes/agent-patterns/internal/agentkit"
	"prototypes/agent-patterns/reasoning/least-to-most/internal/repository"
	"prototypes/agent-patterns/reasoning/least-to-most/internal/service"
)

// Hard and Next are the two commands; Next shares parts with Hard.
const (
	Hard = "jump twice after walk left thrice"
	Next = "walk left thrice and jump"
)

// Solver scripts the chain for Hard, dropping one repetition once.
func Solver() *kit.Fake {
	return kit.NewFake().
		On("decompose", kit.Say("jump\njump twice\nwalk left\nwalk left thrice\n"+Hard)).
		On("solve",
			kit.Say("JUMP"), kit.Say("JUMP JUMP"), kit.Say("LTURN WALK"),
			kit.Say("LTURN WALK LTURN WALK"), // one repetition short
			kit.Say("LTURN WALK LTURN WALK LTURN WALK"),
			kit.Say("LTURN WALK LTURN WALK LTURN WALK JUMP JUMP"))
}

// Follower scripts the second command: only the new composition needs a call.
func Follower() *kit.Fake {
	return kit.NewFake().
		On("decompose", kit.Say("walk left thrice\njump\n"+Next)).
		On("solve", kit.Say("LTURN WALK LTURN WALK LTURN WALK JUMP"))
}

// Run executes the scenarios.
func Run(ctx context.Context, w io.Writer, opts *kit.Options) error {
	tr := kit.NewTrace(w)
	store := repository.NewMemory() // shared by scenarios 2 and 3
	report := func(cmd, got string) {
		fmt.Fprintf(w, "answer: %s\ncorrect=%t (truth: %s)\n", got, got == Interpret(cmd), Interpret(cmd))
	}

	tr.Section("1. one shot: the order of \"after\" is easy to get wrong")
	direct, err := opts.Select(kit.NewFake(kit.Say("JUMP JUMP LTURN WALK LTURN WALK LTURN WALK")))
	if err != nil {
		return err
	}
	got, err := kit.Ask(ctx, kit.Traced(direct, tr), "direct", "Translate the command to actions.", Hard)
	if err != nil {
		return err
	}
	report(Hard, got)

	for _, sc := range []struct {
		title, cmd string
		fake       *kit.Fake
	}{
		{"2. least to most: parts first, lost work is rejected", Hard, Solver()},
		{"3. a later question reuses stored solutions", Next, Follower()},
		{"4. failure: a plan that skips the question is refused", "jump and walk", kit.NewFake(kit.Say("jump\nrun"))},
	} {
		live, err := opts.Select(sc.fake)
		if err != nil {
			return err
		}
		budget := kit.NewBudget(kit.Limits{MaxCalls: 12})
		chain := service.New(kit.Traced(kit.Limit(live, budget), tr), store, tr)
		tr.Section("%s", sc.title)
		if got, err := chain.Solve(ctx, sc.cmd); err != nil {
			fmt.Fprintln(w, "gave up:", err)
		} else {
			report(sc.cmd, got)
		}
		fmt.Fprintln(w, "cost:", budget)
	}
	return nil
}
