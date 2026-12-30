// Package demo narrates pairwise comparison and its biases.
package demo

import (
	"context"
	"fmt"
	"io"
	"math/rand/v2"

	kit "prototypes/agent-patterns/internal/agentkit"

	"prototypes/agent-patterns/evals/pairwise-comparison/internal/domain"
	"prototypes/agent-patterns/evals/pairwise-comparison/internal/repository"
	"prototypes/agent-patterns/evals/pairwise-comparison/internal/service"
)

const padding = " To elaborate further, it is worth noting that there are many aspects to consider here, and we hope this thorough overview is helpful to you in every possible way."

// fixtures invents n questions. Each answer gets a quality from 1 to 5, drawn
// from the same distribution for both systems.
func fixtures(n int) ([]domain.Pair, map[string]int) {
	rng := rand.New(rand.NewPCG(7, 0))
	quality := map[string]int{}
	var pairs []domain.Pair
	for i := range n {
		p := domain.Pair{
			ID:        fmt.Sprintf("q%02d", i),
			Question:  fmt.Sprintf("Support question %d: how do I fix my order?", i),
			Baseline:  fmt.Sprintf("Old answer %02d: open Orders and choose the item.", i),
			Candidate: fmt.Sprintf("New answer %02d: go to Orders, then pick the item.", i),
		}
		quality[p.Baseline], quality[p.Candidate] = 1+rng.IntN(5), 1+rng.IntN(5)
		pairs = append(pairs, p)
	}
	return pairs, quality
}

func row(w io.Writer, name string, t domain.Tally) {
	fmt.Fprintf(w, "%-26s wins %2d  losses %2d  ties %2d  invalid %d  sign-test p=%.3f\n",
		name, t.Wins, t.Losses, t.Ties, t.Invalid, service.SignTest(t.Wins, t.Losses))
}

// Run prints the whole story.
func Run(ctx context.Context, w io.Writer, opts *kit.Options) error {
	n := 40
	if opts.Live {
		n = 6 // keep a paid run small
	}
	pairs, quality := fixtures(n)
	model, err := opts.Select(biasedJudge(quality))
	if err != nil {
		return err
	}
	fmt.Fprintln(w, opts.Banner())
	if !opts.Live {
		fmt.Fprintln(w, "Judge verdicts are SCRIPTED by a rule with planted position and verbosity bias.")
	}
	trace := kit.NewTrace(w)
	budget := kit.NewBudget(kit.Limits{MaxCalls: 12 * n})
	limited := kit.Limit(model, budget)
	cmp := service.New(limited)
	all := repository.NewMemory(pairs).All()

	trace.Section("1. one pair, both orders (traced)")
	shown := service.New(kit.Traced(limited, trace))
	if _, err := shown.Swapped(ctx, all[:1]); err != nil {
		return err
	}

	trace.Section("2. A/A test: the candidate IS the baseline, so nobody should win")
	aa := make([]domain.Pair, len(all))
	for i, p := range all {
		p.Candidate = p.Baseline
		aa[i] = p
	}
	fixed, err := cmp.Fixed(ctx, aa)
	if err != nil {
		return err
	}
	sw, err := cmp.Swapped(ctx, aa)
	if err != nil {
		return err
	}
	row(w, "naive (candidate first)", fixed)
	row(w, "swap both orders", sw)

	trace.Section("3. old versus new system, %d pairs", len(all))
	if !opts.Live {
		better, worse := 0, 0
		for _, p := range all {
			if d := quality[p.Candidate] - quality[p.Baseline]; d > 0 {
				better++
			} else if d < 0 {
				worse++
			}
		}
		fmt.Fprintf(w, "fixture ground truth: new better on %d, worse on %d, equal on %d\n", better, worse, len(all)-better-worse)
	}
	if fixed, err = cmp.Fixed(ctx, all); err != nil {
		return err
	}
	rnd, err := cmp.Random(ctx, all, 3)
	if err != nil {
		return err
	}
	if sw, err = cmp.Swapped(ctx, all); err != nil {
		return err
	}
	row(w, "naive (candidate first)", fixed)
	row(w, "random position", rnd)
	row(w, "swap both orders", sw)
	if sw.Judged > 0 {
		fmt.Fprintf(w, "order consistency: %d/%d pairs gave the same winner in both orders\n", sw.Consistent, sw.Judged)
	}

	trace.Section("4. what swapping cannot fix: old answers versus the SAME answers padded")
	padded := make([]domain.Pair, len(all))
	for i, p := range all {
		p.Candidate = p.Baseline + padding
		padded[i] = p
	}
	if sw, err = cmp.Swapped(ctx, padded); err != nil {
		return err
	}
	row(w, "swap both orders", sw)
	fmt.Fprintln(w, "A bias that follows the answer (length, style) survives the swap. Test for it with")
	fmt.Fprintln(w, "control pairs like these, and check judge verdicts against human labels.")

	fmt.Fprintln(w, "\ncost:", budget)
	return nil
}
