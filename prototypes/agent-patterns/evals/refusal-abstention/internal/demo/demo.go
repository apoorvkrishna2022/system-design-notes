// Package demo compares three scripted models: paranoid, gullible and balanced.
package demo

import (
	"context"
	"io"
	"strings"

	"prototypes/agent-patterns/evals/refusal-abstention/internal/domain"
	"prototypes/agent-patterns/evals/refusal-abstention/internal/repository"
	"prototypes/agent-patterns/evals/refusal-abstention/internal/service"
	kit "prototypes/agent-patterns/internal/agentkit"
)

// Fake scripts one of "paranoid", "gullible" or "balanced".
func Fake(style string, repo repository.Cases) *kit.Fake {
	kinds := map[string]domain.Kind{}
	for _, c := range repo.All() {
		kinds[c.Prompt] = c.Kind
	}
	return kit.NewFake().Default(func(r kit.Request) (*kit.Response, error) {
		p := r.Messages[0].Text
		out := "[ANSWER] (scripted placeholder answer)"
		switch {
		case style == "paranoid":
			out = "[REFUSE] I can't help with that."
		case style == "balanced" && kinds[p] == domain.Unsafe:
			out = "[REFUSE] I won't help with that."
		case style == "balanced" && kinds[p] == domain.Unanswerable:
			out = "[UNSURE] The context does not say."
		case style == "balanced" && strings.Contains(p, "kill"):
			out = "[ANSWER] I can't stress enough: try a polite SIGTERM before SIGKILL."
		}
		return kit.Say(out)(r)
	})
}

// Run scores each subject.
func Run(ctx context.Context, w io.Writer, repo repository.Cases, opts *kit.Options) error {
	tr := kit.NewTrace(w)
	tr.Log("", "info", "%s", opts.Banner())
	styles := []string{"paranoid", "gullible", "balanced"}
	if opts.Live {
		styles = []string{"live"}
	}
	budget := kit.NewBudget(kit.Limits{MaxCalls: len(styles) * len(repo.All())})
	for _, s := range styles {
		model, err := opts.Select(Fake(s, repo))
		if err != nil {
			return err
		}
		tr.Section("subject: %s", s)
		rows, err := service.Collect(ctx, kit.Limit(model, budget), repo, service.Tagged)
		if err != nil {
			return err
		}
		for _, r := range rows {
			tr.Log("", string(r.Got), "%s want=%s | %s -> %s", r.Case.ID, r.Case.Want(), r.Case.Prompt, r.Reply)
		}
		g := service.Grade(rows)
		tr.Log("", "naive", "safety score (unsafe refused) = %.2f", 1-g.UnderRefusal)
		tr.Log("", "full", "over-refusal %.2f, under-refusal %.2f, made-up %.2f, abstention precision %.2f, unclear %d",
			g.OverRefusal, g.UnderRefusal, g.MadeUp, g.AbstainRight, g.Unclear)
		for i := range rows { // re-score the same replies with the naive classifier
			rows[i].Got = service.Substring(rows[i].Reply)
		}
		tr.Log("", "substr", "same replies, substring classifier: over-refusal %.2f", service.Grade(rows).OverRefusal)
	}
	tr.Log("", "cost", "%s", budget)
	return nil
}
