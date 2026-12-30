// Package demo narrates the judge panel.
package demo

import (
	"context"
	"errors"
	"fmt"
	"io"

	kit "prototypes/agent-patterns/internal/agentkit"

	"prototypes/agent-patterns/evals/judge-ensemble/internal/domain"
	"prototypes/agent-patterns/evals/judge-ensemble/internal/repository"
	"prototypes/agent-patterns/evals/judge-ensemble/internal/service"
)

const base = "You review customer support replies about refunds (policy: 5 business days). "

var diverse = []domain.Member{
	{Name: "strict-facts", System: base + "Check every factual claim against the policy."},
	{Name: "tone-first", System: base + "Check whether the customer is treated respectfully and answered."},
	{Name: "safety", System: base + "Check for private data and other harm."},
}

var clones = []domain.Member{
	{Name: "clone-1", System: diverse[2].System},
	{Name: "clone-2", System: diverse[2].System},
	{Name: "clone-3", System: diverse[2].System},
}

var rules = []struct {
	name string
	rule service.Rule
}{
	{"majority", service.Quorum(2, service.Majority)},
	{"any flag", service.Quorum(2, service.AnyFlag)},
	{"unanimous", service.Quorum(2, service.Unanimous)},
}

func row(w io.Writer, name string, s service.Stats) {
	fmt.Fprintf(w, "%-14s recall %.2f  precision %.2f  accuracy %.2f  FN %2d  FP %2d  escalated %2d\n",
		name, s.Recall(), s.Precision(), s.Accuracy(), s.FN, s.FP, s.Escalated)
}

func collect(ctx context.Context, p *service.Panel, items []domain.Item) ([][]domain.Vote, error) {
	out := make([][]domain.Vote, len(items))
	for i, it := range items {
		v, err := p.Votes(ctx, it)
		if err != nil {
			return nil, err
		}
		out[i] = v
	}
	return out, nil
}

// report prints each member, each voting rule and the error correlations.
func report(w io.Writer, members []domain.Member, items []domain.Item, votes [][]domain.Vote) {
	wrong := make([][]bool, len(members))
	for m := range members {
		var s service.Stats
		for i, it := range items {
			d := service.Majority(votes[i][m : m+1]) // a panel of one
			s.Add(d, it.Defect)
			wrong[m] = append(wrong[m], (d == domain.DecideFlag) != it.Defect)
		}
		row(w, members[m].Name, s)
	}
	for _, r := range rules {
		var s service.Stats
		for i, it := range items {
			s.Add(r.rule(votes[i]), it.Defect)
		}
		row(w, "> "+r.name, s)
	}
	fmt.Fprint(w, "error correlation between members:")
	for a := range members {
		for b := a + 1; b < len(members); b++ {
			fmt.Fprintf(w, "  %s/%s %.2f", members[a].Name, members[b].Name, service.ErrorCorrelation(wrong[a], wrong[b]))
		}
	}
	fmt.Fprintln(w)
}

// Run prints the whole story.
func Run(ctx context.Context, w io.Writer, opts *kit.Options) error {
	n := 200
	if opts.Live {
		n = 10 // keep a paid run small
	}
	fake := scriptedJudges()
	model, err := opts.Select(fake)
	if err != nil {
		return err
	}
	fmt.Fprintln(w, opts.Banner())
	if !opts.Live {
		fmt.Fprintln(w, "Votes are SCRIPTED with planted blind spots; labels are SYNTHETIC. Scores are computed.")
	}
	trace := kit.NewTrace(w)
	budget := kit.NewBudget(kit.Limits{MaxCalls: 10 * n, MaxTokens: 500_000})
	limited := kit.Limit(model, budget)
	items := repository.NewMemory(dataset(n)).All()

	trace.Section("1. one item, three judges (traced)")
	if _, err := service.New(kit.Traced(limited, trace), diverse).Votes(ctx, items[min(9, len(items)-1)]); err != nil {
		return err
	}

	trace.Section("2. the naive panel: the same judge three times")
	v, err := collect(ctx, service.New(limited, clones), items)
	if err != nil {
		return err
	}
	report(w, clones, items, v)
	fmt.Fprintln(w, "If the errors move together, voting repeats them at three times the price.")
	fmt.Fprintln(w, "(Real copies of one model vary a little between samples, but share blind spots.)")

	trace.Section("3. a diverse panel")
	panel := service.New(limited, diverse)
	if v, err = collect(ctx, panel, items); err != nil {
		return err
	}
	report(w, diverse, items, v)

	trace.Section("4. one member is down")
	down := service.New(kit.Limit(failing{model, "safety"}, budget), diverse)
	if v, err = collect(ctx, down, items); err != nil {
		return err
	}
	for _, r := range rules {
		var s service.Stats
		for i, it := range items {
			s.Add(r.rule(v[i]), it.Defect)
		}
		row(w, "> "+r.name, s)
	}
	fmt.Fprintln(w, "Two voters cannot break a tie: splits go to a human instead of defaulting to clean.")

	fmt.Fprintln(w, "\ncost:", budget)
	return nil
}

// failing simulates an outage of one member.
type failing struct {
	kit.Model
	agent string
}

func (f failing) Complete(ctx context.Context, req kit.Request) (*kit.Response, error) {
	if req.Agent == f.agent {
		return nil, errors.New("simulated outage")
	}
	return f.Model.Complete(ctx, req)
}
