// Package demo compares this week's window with the launch window.
package demo

import (
	"context"
	"fmt"
	"io"
	"strings"

	"prototypes/agent-patterns/evals/drift-detection/internal/repository"
	"prototypes/agent-patterns/evals/drift-detection/internal/service"
	kit "prototypes/agent-patterns/internal/agentkit"
)

// SilentUpdate is a fake "new model version" that wraps JSON in prose.
func SilentUpdate() kit.Model {
	return kit.NewFake().Default(func(req kit.Request) (*kit.Response, error) {
		p := req.Messages[0].Text
		switch {
		case strings.Contains(p, "JSON"):
			return kit.Say(`Sure! {"ok":true}`)(req)
		case strings.Contains(p, "17"):
			return kit.Say("42")(req)
		}
		return kit.Say("Paris")(req)
	})
}

func mean(x []float64) (m float64) {
	for _, v := range x {
		m += v / float64(len(x))
	}
	return
}

// Run executes the demo.
func Run(ctx context.Context, w io.Writer, opts *kit.Options, repo repository.Logs) error {
	live, err := opts.Select(SilentUpdate())
	if err != nil {
		return err
	}
	budget := kit.NewBudget(kit.Limits{MaxCalls: 5})
	fmt.Fprintln(w, opts.Banner())
	ref, cur := repo.Reference(), repo.Current()
	fmt.Fprintf(w, "\nNAIVE: mean score %s %.3f, %s %.3f -> no alarm\n", ref.Name, mean(ref.Scores), cur.Name, mean(cur.Scores))
	d, crit := service.KS(ref.Scores, cur.Scores)
	fmt.Fprintf(w, "score distribution: KS=%.2f (1%% critical %.2f), PSI=%.2f\n", d, crit, service.PSINumeric(ref.Scores, cur.Scores, 10))
	fmt.Fprintf(w, "intent mix:         PSI=%.2f\n", service.PSICategorical(ref.Intents, cur.Intents))
	fmt.Fprintf(w, "message text:       %.0f%% of words never seen at launch\n", 100*service.NewWords(ref.Texts, cur.Texts))

	small := ref.Scores[:25]
	other := ref.Scores[25:50]
	sd, sc := service.KS(small, other)
	fmt.Fprintf(w, "\nfailure case, two samples of 25 from the SAME launch window: PSI=%.2f KS=%.2f (critical %.2f)\n  PSI is above the 0.1 'stable' line although nothing changed, KS stays under critical: set a minimum window size\n",
		service.PSINumeric(small, other, 10), sd, sc)

	changed, err := service.Probe(ctx, sample(kit.Limit(live, budget), w, 3), repo.Probes())
	if err != nil {
		return err
	}
	fmt.Fprintf(w, "\nfixed probes against today's model: %d of %d changed\n", len(changed), len(repo.Probes()))
	for _, c := range changed {
		fmt.Fprintln(w, " ", c)
	}
	fmt.Fprintln(w, "drift says something changed, not that quality fell: sample the drifted traffic and grade it")
	fmt.Fprintln(w, budget)
	return nil
}
