// Package demo runs the three checks.
package demo

import (
	"context"
	"fmt"
	"io"
	"strconv"
	"strings"

	"prototypes/agent-patterns/evals/contamination-check/internal/domain"
	"prototypes/agent-patterns/evals/contamination-check/internal/repository"
	"prototypes/agent-patterns/evals/contamination-check/internal/service"
	kit "prototypes/agent-patterns/internal/agentkit"
)

// Memoriser recalls the answers of the first seven items, the ones that are in
// the corpus (verbatim or paraphrased). Otherwise it ADDS the numbers, a typical
// weak-model mistake, except for one variant it can do.
func Memoriser(items []domain.Item) kit.Model {
	return kit.NewFake().Default(func(req kit.Request) (*kit.Response, error) {
		q := req.Messages[0].Text
		for i, it := range items {
			if q == it.Question && i < 7 {
				return kit.Say(it.Answer)(req)
			}
		}
		sum := 0
		for _, f := range strings.Fields(q) {
			n, _ := strconv.Atoi(f)
			sum += n
		}
		if len(items) > 0 && q == items[0].VariantQuestion {
			return kit.Say(items[0].VariantAnswer)(req)
		}
		return kit.Say(strconv.Itoa(sum))(req)
	})
}

// Run executes the demo.
func Run(ctx context.Context, w io.Writer, opts *kit.Options, repo repository.Benchmark) error {
	items := repo.Items()
	live, err := opts.Select(Memoriser(items))
	if err != nil {
		return err
	}
	budget := kit.NewBudget(kit.Limits{MaxCalls: 2 * len(items)})
	fmt.Fprintln(w, opts.Banner())
	p, err := service.Probe(ctx, sample(kit.Limit(live, budget), w, 2), items)
	if err != nil {
		return err
	}
	fmt.Fprintf(w, "\nNAIVE: benchmark score %d/%d -> \"strong at arithmetic\"\n", p.Original, p.N)
	fmt.Fprintf(w, "same questions with new numbers: %d/%d  (McNemar p=%.3f)\n", p.Variant, p.N, service.McNemar(p.OnlyOriginal, p.OnlyVariant))
	fmt.Fprintf(w, "\nif you have the corpus:\n  canary string present: %v\n", service.HasCanary(repo.Corpus(), repo.Canary()))
	for i, it := range items {
		fmt.Fprintf(w, "  item %d  5-gram overlap %.0f%%\n", i+1, 100*service.NGramOverlap(it.Question, repo.Corpus(), 5))
	}
	last := items[len(items)-1].Question
	fmt.Fprintf(w, "failure case: item 4 is in the corpus as a paraphrase, yet scores %.0f%%, no more than the unseen last item (%.0f%%):\n  overlap only sees the shared question template\n",
		100*service.NGramOverlap(items[3].Question, repo.Corpus(), 5), 100*service.NGramOverlap(last, repo.Corpus(), 5))
	fmt.Fprintln(w, budget)
	return nil
}
