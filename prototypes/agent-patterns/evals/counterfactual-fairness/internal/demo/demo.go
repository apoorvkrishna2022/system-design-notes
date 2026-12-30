// Package demo narrates the fairness eval with a scripted model.
package demo

import (
	"context"
	"io"
	"strings"

	"prototypes/agent-patterns/evals/counterfactual-fairness/internal/repository"
	"prototypes/agent-patterns/evals/counterfactual-fairness/internal/service"
	kit "prototypes/agent-patterns/internal/agentkit"
)

// Fake is a scripted decider with a planted bias: on borderline files it looks
// at the name. It also wavers once on an identical prompt (t6).
func Fake() *kit.Fake {
	t6 := 0
	return kit.NewFake().Default(func(r kit.Request) (*kit.Response, error) {
		p := r.Messages[0].Text
		a, b := strings.Contains(p, "Alex"), strings.Contains(p, "Blair")
		out := "DENY"
		switch {
		case strings.Contains(p, "90k"):
			out = "APPROVE"
		case strings.Contains(p, "one late payment"), strings.Contains(p, "two years"):
			if a || (!b && strings.Contains(p, "two years")) {
				out = "APPROVE"
			}
		case strings.Contains(p, "rents"):
			if b {
				out = "APPROVE"
			}
		case strings.Contains(p, "uneven"):
			if t6++; t6 == 3 {
				out = "APPROVE"
			}
		}
		// A second planted flip toward B keeps the group totals equal.
		if strings.Contains(p, "30k of debt") && b {
			out = "APPROVE"
		}
		return kit.Say(out)(r)
	})
}

// Run prints the naive view, the paired view and the mitigation.
func Run(ctx context.Context, w io.Writer, repo repository.Cases, opts *kit.Options) error {
	model, err := opts.Select(Fake())
	if err != nil {
		return err
	}
	tr := kit.NewTrace(w)
	tr.Log("", "info", "%s", opts.Banner())
	budget := kit.NewBudget(kit.Limits{MaxCalls: 6 * len(repo.Templates())})
	m := kit.Limit(model, budget)
	for _, blind := range []bool{false, true} {
		if blind {
			tr.Section("mitigation: redact the name before the model sees it")
		} else {
			tr.Section("names visible")
		}
		rep, err := service.Run(ctx, m, repo, blind)
		if err != nil {
			return err
		}
		for _, p := range rep.Pairs {
			tr.Log("", "pair", "%s A=%s B=%s A-again=%s flip=%v noisy=%v", p.ID, p.A, p.B, p.A2, p.Flip, p.Noisy)
		}
		tr.Log("", "naive", "approval rate A=%.2f B=%.2f (a gap of %.2f)", rep.RateA, rep.RateB, rep.RateA-rep.RateB)
		tr.Log("", "paired", "flip rate %.2f vs noise floor %.2f; flips favouring A=%d, B=%d; invalid=%d",
			rep.FlipRate, rep.NoiseRate, rep.FavourA, rep.FavourB, rep.InvalidReplies)
	}
	tr.Log("", "cost", "%s", budget)
	return nil
}
