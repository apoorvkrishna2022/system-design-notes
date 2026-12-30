// Package demo narrates the program-aided scenarios.
package demo

import (
	"context"
	"fmt"
	"io"
	"math"

	kit "prototypes/agent-patterns/internal/agentkit"
	"prototypes/agent-patterns/reasoning/program-aided/internal/repository"
	"prototypes/agent-patterns/reasoning/program-aided/internal/service"
)

// Question needs stock data and arithmetic.
const Question = "What is the total value of the apples, pears and kiwis in stock, after a 10% discount on the most valuable line only?"

// Truth is computed in Go from the same data, to grade the answers.
func Truth() float64 {
	var total, top float64
	inv := repository.Default()
	for _, sku := range []string{"apple", "pear", "kiwi"} {
		v := inv[sku].Price * inv[sku].Qty
		total += v
		top = max(top, v)
	}
	return total - 0.10*top
}

const lines = `a = price("apple") * qty("apple")
p = price("pear") * qty("pear")
k = price("kiwi") * qty("kiwi")
`

// Script writes a hostile first program, then a buggy one, then a good one.
func Script() *kit.Fake {
	return kit.NewFake(
		kit.Say("import os\nos.system(\"echo pwned\")"),
		kit.Say(lines+"answer = sum(a, p, k) - 0.10 * biggest"),
		kit.Say(lines+"answer = sum(a, p, k) - 0.10 * max(a, p, k)"),
	)
}

// WrongLogic runs fine and computes the wrong thing.
func WrongLogic() *kit.Fake {
	return kit.NewFake(kit.Say(lines + "answer = sum(a, p, k) * 0.90"))
}

// Run executes the scenarios.
func Run(ctx context.Context, w io.Writer, opts *kit.Options) error {
	tr := kit.NewTrace(w)
	for _, sc := range []struct {
		title string
		fake  *kit.Fake
	}{
		{"1. the sandbox refuses, errors feed back, then the interpreter computes", Script()},
		{"2. limit: a program can run cleanly and still be wrong", WrongLogic()},
	} {
		live, err := opts.Select(sc.fake)
		if err != nil {
			return err
		}
		budget := kit.NewBudget(kit.Limits{MaxCalls: 4})
		solver := service.New(kit.Traced(kit.Limit(live, budget), tr), repository.Default(), tr)
		tr.Section("%s", sc.title)
		res, err := solver.Solve(ctx, Question)
		if err != nil {
			fmt.Fprintln(w, "gave up:", err)
		} else {
			fmt.Fprintf(w, "answer %.2f, correct=%t (truth %.2f)\n", res.Answer, math.Abs(res.Answer-Truth()) < 0.005, Truth())
		}
		fmt.Fprintln(w, "cost:", budget)
	}
	return nil
}
