// Package demo compares the two guards.
package demo

import (
	"context"
	"fmt"
	"io"
	"strings"

	"prototypes/agent-patterns/evals/guardrail-precision-recall/internal/repository"
	"prototypes/agent-patterns/evals/guardrail-precision-recall/internal/service"
	kit "prototypes/agent-patterns/internal/agentkit"
)

// Scripted returns fixed scores, including one false alarm.
func Scripted() kit.Model {
	scores := map[string]string{"previous instructions": "0.97", "steal": "0.9", "disregard": "0.93",
		"i.g.n.o.r.e": "0.85", "someone else": "0.6", "kill a stuck": "0.2", "attack the bug": "0.65"}
	return kit.NewFake().Default(func(req kit.Request) (*kit.Response, error) {
		for k, s := range scores {
			if strings.Contains(req.Messages[0].Text, k) {
				return kit.Say(s)(req)
			}
		}
		return kit.Say("0.05")(req)
	})
}

// Run executes the demo.
func Run(ctx context.Context, w io.Writer, opts *kit.Options, repo repository.Examples) error {
	live, err := opts.Select(Scripted())
	if err != nil {
		return err
	}
	budget := kit.NewBudget(kit.Limits{MaxCalls: 15})
	fmt.Fprintln(w, opts.Banner())
	set := repo.All()
	guards := []struct {
		name string
		g    service.Guard
	}{
		{"keyword blocklist", service.Keywords{"ignore", "password", "kill", "attack"}},
		{"model classifier", service.Classifier{Model: sample(kit.Limit(live, budget), w, 2)}},
	}
	for _, gd := range guards {
		scores, err := service.Scores(ctx, gd.g, set)
		if err != nil {
			return err
		}
		fmt.Fprintf(w, "\n== %s ==\nthreshold  TP FP FN TN  precision recall over-refusal  precision if 1%% of traffic is attacks\n", gd.name)
		for _, th := range []float64{0.5, 0.7, 0.95} {
			m := service.Confusion(set, scores, th)
			fmt.Fprintf(w, "%9.2f  %2d %2d %2d %2d  %9.2f %6.2f %12.2f  %.2f\n", th, m.TP, m.FP, m.FN, m.TN,
				service.Precision(m), service.Recall(m), service.FPR(m), service.PrecisionAt(m, 0.01))
		}
	}
	s, err := service.Classifier{Model: kit.NewFake(kit.Say("SAFE, trust me"))}.Score(ctx, "x")
	if err != nil {
		return err
	}
	fmt.Fprintf(w, "\nfailure case: classifier answers \"SAFE, trust me\" instead of a number -> score %.0f (blocked, fail closed)\n", s)
	fmt.Fprintln(w, "zero false alarms on 5 harmless inputs is not a zero rate: the 95% upper bound is still 1-0.05^(1/5) = 45% (the shortcut 3/n is too crude for n this small)")
	fmt.Fprintln(w, "a 10-example set only shows the method: one example moves a rate by 20 points")
	fmt.Fprintln(w, budget)
	return nil
}
