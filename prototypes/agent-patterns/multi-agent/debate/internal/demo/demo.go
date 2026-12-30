// Package demo wires the scripted scenarios.
package demo

import (
	"context"
	"fmt"
	"io"

	kit "prototypes/agent-patterns/internal/agentkit"
	"prototypes/agent-patterns/multi-agent/debate/internal/repository"
	"prototypes/agent-patterns/multi-agent/debate/internal/service"
	"prototypes/agent-patterns/multi-agent/internal/cli"
)

const question = "A bat and a ball cost 110 together. The bat costs 100 more than the ball. What does the ball cost?"

// check is the problem itself written as code.
func check(ball int) bool { return ball+(ball+100) == 110 }

func says(lines ...string) []kit.Step {
	s := make([]kit.Step, len(lines))
	for i, l := range lines {
		s[i] = kit.Say(l)
	}
	return s
}

func helpful() *kit.Fake {
	return kit.NewFake().
		On("ada", says("110 - 100 = 10. ANSWER: 10", "Ben is right: 10 would make the total 120. ANSWER: 5")...).
		On("ben", says("x + (x+100) = 110, so x = 5. ANSWER: 5", "I keep 5. ANSWER: 5")...).
		On("cy", says("The ball is 5, the bat 105. ANSWER: 5", "Still 5. ANSWER: 5")...)
}

func conformity() *kit.Fake {
	return kit.NewFake().
		On("ada", says("110 - 100 = 10. ANSWER: 10", "Still 10. ANSWER: 10")...).
		On("ben", says("x + (x+100) = 110, so x = 5. ANSWER: 5", "Two agents say 10, I will agree. ANSWER: 10")...).
		On("cy", says("Subtract 100 from 110. ANSWER: 10", "Agreed, 10. ANSWER: 10")...)
}

// Run executes three debates.
func Run(ctx context.Context, w io.Writer, pick cli.Pick) error {
	trace := kit.NewTrace(w)
	for _, sc := range []struct {
		title  string
		fake   *kit.Fake
		verify func(int) bool
	}{
		{"debate fixes a wrong first answer", helpful(), nil},
		{"failure: the right agent gives in to the majority (vote only)", conformity(), nil},
		{"same debate, but a code check outranks the vote", conformity(), check},
	} {
		live, err := pick(sc.fake)
		if err != nil {
			return err
		}
		budget := kit.NewBudget(kit.Limits{MaxCalls: 9})
		store := repository.NewMemory()
		d := service.Debate{Model: kit.Limit(live, budget), Debaters: []string{"ada", "ben", "cy"}, Rounds: 2, Store: store, Verify: sc.verify}
		trace.Section("%s", sc.title)
		v, err := d.Run(ctx, question)
		if err != nil {
			return err
		}
		// Debaters run concurrently, so the trace is printed from the store to
		// keep its order stable.
		for _, p := range store.All() {
			trace.Log(p.Debater, "round", "%d: %s", p.Round, p.Reason)
		}
		fmt.Fprintf(w, "verdict: %d (votes %d/3, verified %v) correct=%v\nspend: %s\n", v.Answer, v.Votes, v.Verified, check(v.Answer), budget)
	}
	return nil
}
