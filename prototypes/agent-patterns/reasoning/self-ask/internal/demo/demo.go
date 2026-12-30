// Package demo narrates the self-ask scenarios.
package demo

import (
	"context"
	"fmt"
	"io"

	kit "prototypes/agent-patterns/internal/agentkit"
	"prototypes/agent-patterns/reasoning/self-ask/internal/repository"
	"prototypes/agent-patterns/reasoning/self-ask/internal/service"
)

// Question needs two hops.
const Question = "On which river is the birthplace of the designer of the Tallow Bridge?"

// Script makes the model ask one vague follow-up and, once, invent an answer.
func Script() *kit.Fake {
	return kit.NewFake(
		kit.Say("Follow up: Who designed the Tallow Bridge?"),
		kit.Say("Follow up: Which town is she from?"), // too vague for the search
		kit.Say("Follow up: Where was Ines Varga born?\nIntermediate answer: She was born in Mill Haven.\nSo the final answer is: the Sell"),
		kit.Say("Follow up: Which river is Karsk on?"),
		kit.Say("So the final answer is: the Ode"),
	)
}

// Run executes the scenarios.
func Run(ctx context.Context, w io.Writer, opts *kit.Options) error {
	tr := kit.NewTrace(w)
	for _, sc := range []struct {
		title string
		fake  *kit.Fake
		limit int
	}{
		{"1. two hops, with a vague follow-up and an invented answer", Script(), 5},
		{"2. failure: follow-ups that never end", kit.NewFake().Default(kit.Say("Follow up: Who knows?")), 3},
	} {
		live, err := opts.Select(sc.fake)
		if err != nil {
			return err
		}
		budget := kit.NewBudget(kit.Limits{MaxCalls: 8})
		agent := service.New(kit.Traced(kit.Limit(live, budget), tr), repository.Default(), tr)
		agent.Max = sc.limit
		tr.Section("%s", sc.title)
		res, err := agent.Ask(ctx, Question)
		if err != nil {
			fmt.Fprintf(w, "stopped after %d follow-ups: %v\n", len(res.FollowUps), err)
		} else {
			fmt.Fprintf(w, "answer: %s (%d follow-ups)\n", res.Answer, len(res.FollowUps))
		}
		fmt.Fprintln(w, "cost:", budget)
	}
	return nil
}
