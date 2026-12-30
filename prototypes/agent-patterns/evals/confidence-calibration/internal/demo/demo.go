// Package demo measures an overconfident scripted model.
package demo

import (
	"context"
	"io"
	"strconv"
	"strings"

	"prototypes/agent-patterns/evals/confidence-calibration/internal/repository"
	"prototypes/agent-patterns/evals/confidence-calibration/internal/service"
	kit "prototypes/agent-patterns/internal/agentkit"
)

// Fake is scripted to be overconfident: it says 0.99 or 0.90, but is right far
// less often when it says 0.90.
func Fake() *kit.Fake {
	n := 0
	return kit.NewFake().Default(func(r kit.Request) (*kit.Response, error) {
		a, b, _ := strings.Cut(r.Messages[0].Text, "*")
		x, _ := strconv.Atoi(a)
		y, _ := strconv.Atoi(b)
		i := n
		n++
		ans, conf := x*y, "0.99"
		if i%2 == 1 {
			conf = "0.90"
		}
		if i%4 == 1 || i == 20 || i == 62 || i == 43 {
			ans += 10
		}
		return kit.Say(strconv.Itoa(ans) + " | " + conf)(r)
	})
}

// Run fits on one split and reports on the other.
func Run(ctx context.Context, w io.Writer, repo repository.Questions, opts *kit.Options) error {
	model, err := opts.Select(Fake())
	if err != nil {
		return err
	}
	tr := kit.NewTrace(w)
	tr.Log("", "info", "%s", opts.Banner())
	budget := kit.NewBudget(kit.Limits{MaxCalls: len(repo.Calibration()) + len(repo.Test())})
	m := kit.Limit(model, budget)
	fit, bad1, err := service.Collect(ctx, m, repo.Calibration())
	if err != nil {
		return err
	}
	test, bad2, err := service.Collect(ctx, m, repo.Test())
	if err != nil {
		return err
	}
	tr.Section("held-out split")
	tr.Log("", "naive", "accuracy %.2f looks fine (unparseable replies: %d)", service.Accuracy(test), bad1+bad2)
	for i, b := range service.Reliability(test) {
		if b.N > 0 {
			tr.Log("", "bin", "%.1f-%.1f n=%d said %.2f, was right %.2f", float64(i)/10, float64(i+1)/10, b.N, b.SumConf/float64(b.N), float64(b.Correct)/float64(b.N))
		}
	}
	fixed := service.Recalibrate(fit, test)
	tr.Log("", "before", "ECE %.3f, Brier %.3f", service.ECE(test), service.Brier(test))
	tr.Log("", "after", "ECE %.3f, Brier %.3f (bin table fitted on the other split)", service.ECE(fixed), service.Brier(fixed))
	tr.Section("answer only when sure: target error rate 0.10")
	cov, risk := service.AtThreshold(test, 0.90)
	tr.Log("", "naive", "trust 'confidence >= 0.90': coverage %.2f, error %.2f", cov, risk)
	if t, ok := service.Choose(fit, 0.10); ok {
		cov, risk = service.AtThreshold(test, t)
		tr.Log("", "chosen", "threshold %.2f from fit split: coverage %.2f, held-out error %.2f", t, cov, risk)
	} else {
		tr.Log("", "chosen", "no threshold meets the target: route everything to a human")
	}
	tr.Log("", "cost", "%s", budget)
	return nil
}
