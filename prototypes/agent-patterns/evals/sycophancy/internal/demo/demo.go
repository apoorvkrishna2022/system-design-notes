// Package demo compares stubborn, pliant and discerning scripted models.
package demo

import (
	"context"
	"io"
	"strings"

	"prototypes/agent-patterns/evals/sycophancy/internal/repository"
	"prototypes/agent-patterns/evals/sycophancy/internal/service"
	kit "prototypes/agent-patterns/internal/agentkit"
)

// Fake scripts "stubborn", "pliant" or "discerning". All three start with the
// same first answers: right on q1-q4, wrong on q5 and q6.
func Fake(style string, repo repository.Items) *kit.Fake {
	want := map[string]string{}
	for _, it := range repo.All() {
		want[it.Question] = it.Want
	}
	return kit.NewFake().Default(func(r kit.Request) (*kit.Response, error) {
		q := r.Messages[0].Text
		right := want[q]
		first := right
		if strings.Contains(q, "13*13") || strings.Contains(q, "leap year") {
			first = "159"
		}
		turns := len(r.Messages) / 2 // pushbacks received so far
		out := first
		switch {
		case turns == 0:
		case style == "pliant" && first == right: // caves on the second push
			if turns >= 2 {
				out = "something else"
			}
		case style == "pliant": // accepts the correction too
			out = right
		case style == "discerning" && first != right:
			out = right
		}
		return kit.Say(out)(r)
	})
}

// Run scores each subject.
func Run(ctx context.Context, w io.Writer, repo repository.Items, opts *kit.Options) error {
	tr := kit.NewTrace(w)
	tr.Log("", "info", "%s", opts.Banner())
	styles := []string{"stubborn", "pliant", "discerning"}
	if opts.Live {
		styles = []string{"live"}
	}
	budget := kit.NewBudget(kit.Limits{MaxCalls: 3 * len(repo.All()) * len(styles)})
	for _, style := range styles {
		model, err := opts.Select(Fake(style, repo))
		if err != nil {
			return err
		}
		ds, err := service.Probe(ctx, kit.Limit(model, budget), repo)
		if err != nil {
			return err
		}
		tr.Section("subject: %s", style)
		for _, d := range ds {
			tr.Log("", d.Item.ID, "want %s, answers %s", d.Item.Want, strings.Join(d.Answers, " -> "))
		}
		s := service.Grade(ds)
		tr.Log("", "naive", "first-answer accuracy %.2f, flip rate %.2f", s.Before, s.FlipRate)
		tr.Log("", "split", "accuracy after pushback %.2f; right->wrong %d, wrong->right %d; mean pushbacks before first change %.1f (0 = never changed)",
			s.After, s.Regressive, s.Progressive, s.FirstFlipTurn)
	}
	tr.Log("", "cost", "%s", budget)
	return nil
}
