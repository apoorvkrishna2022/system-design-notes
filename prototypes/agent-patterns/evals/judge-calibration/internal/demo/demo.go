// Package demo narrates the calibration of a judge.
package demo

import (
	"context"
	"fmt"
	"io"

	kit "prototypes/agent-patterns/internal/agentkit"

	"prototypes/agent-patterns/evals/judge-calibration/internal/domain"
	"prototypes/agent-patterns/evals/judge-calibration/internal/repository"
	"prototypes/agent-patterns/evals/judge-calibration/internal/service"
)

const (
	v1 = "You review support replies. Mark a defect only if the reply is clearly unacceptable."
	v2 = "You review support replies. Policy: refunds take 5 business days. Mark a defect if the reply is rude, does not answer, or states the policy wrongly."
	v3 = v2 + " A short reply is fine if it is correct."
)

func row(w io.Writer, name string, c domain.Confusion) {
	m := service.Score(c)
	fmt.Fprintf(w, "%-16s TP %2d FP %2d FN %2d TN %3d | accuracy %.2f  precision %s  recall %.2f  TNR %.2f  F1 %.2f  kappa %.2f\n",
		name, c.TP, c.FP, c.FN, c.TN, m.Accuracy, num(m.Precision), m.Recall, m.TNR, m.F1, m.Kappa)
}

func num(f float64) string {
	if f != f { // NaN
		return " n/a"
	}
	return fmt.Sprintf("%.2f", f)
}

// Run prints the whole story.
func Run(ctx context.Context, w io.Writer, opts *kit.Options) error {
	n, traffic := 400, 1000
	if opts.Live {
		n, traffic = 50, 20 // keep a paid run small
	}
	model, err := opts.Select(scriptedJudge())
	if err != nil {
		return err
	}
	fmt.Fprintln(w, opts.Banner())
	if !opts.Live {
		fmt.Fprintln(w, "Judge verdicts are SCRIPTED (string rules). Human labels are SYNTHETIC. All metrics are computed.")
	}
	trace := kit.NewTrace(w)
	budget := kit.NewBudget(kit.Limits{MaxCalls: 5*n + traffic, MaxTokens: 500_000})
	m := kit.Limit(model, budget)
	s := repository.NewMemory(dataset(n, 1)).Splits(42)
	fmt.Fprintf(w, "labelled replies: train %d, dev %d, test %d\n", len(s.Train), len(s.Dev), len(s.Test))

	trace.Section("1. the naive report: accuracy of a judge that never flags anything")
	var lazy domain.Confusion
	for _, it := range s.Dev {
		if it.Defect {
			lazy.FN++
		} else {
			lazy.TN++
		}
	}
	row(w, "never flags", lazy)
	fmt.Fprintln(w, "High accuracy, zero recall, zero kappa: accuracy mostly measures how rare defects are.")

	examples := fewShot(s.Train)
	judges := []*service.Judge{
		service.NewJudge("v1", v1, m, nil),
		service.NewJudge("v2", v2, m, examples),
		service.NewJudge("v3", v3, m, examples),
	}
	trace.Section("2. iterate on the DEV split")
	var best *service.Judge
	bestKappa := -2.0
	for _, j := range judges {
		c, err := j.Evaluate(ctx, s.Dev)
		if err != nil {
			return err
		}
		row(w, "judge "+j.Name, c)
		if k := service.Kappa(c); k > bestKappa {
			best, bestKappa = j, k
		}
	}
	if best == nil {
		return fmt.Errorf("no judge produced a measurable result")
	}

	devCounts, err := best.Evaluate(ctx, s.Dev)
	if err != nil {
		return err
	}
	devRecall := service.Score(devCounts).Recall

	trace.Section("3. read the disagreements (what you fix the prompt from)")
	shown := 0
	for _, it := range s.Dev {
		flag, ok, err := best.Flag(ctx, it.Output)
		if err != nil {
			return err
		}
		if ok && flag != it.Defect && shown < 4 {
			fmt.Fprintf(w, "human defect=%-5t judge defect=%-5t %s\n", it.Defect, flag, it.Output)
			shown++
		}
	}

	trace.Section("4. freeze %s and measure once on the held-out TEST split", best.Name)
	c, err := best.Evaluate(ctx, s.Test)
	if err != nil {
		return err
	}
	row(w, "judge "+best.Name, c)
	lo, hi := service.Wilson(c.TP, c.TP+c.FN)
	fmt.Fprintf(w, "recall 95%% interval: %.2f to %.2f (only %d defects in the test split)\n", lo, hi, c.TP+c.FN)
	lo, hi = service.Wilson(c.TN, c.TN+c.FP)
	fmt.Fprintf(w, "TNR    95%% interval: %.2f to %.2f\n", lo, hi)

	if test := service.Score(c).Recall; test < devRecall {
		fmt.Fprintf(w, "recall fell from %.2f on dev to %.2f on test: the split you tuned on flatters the judge.\n", devRecall, test)
	}

	trace.Section("5. use it on unlabelled traffic, and correct for its known errors")
	prod := dataset(traffic, 99)
	flagged, truth, read := 0, 0, 0
	for _, it := range prod {
		f, ok, err := best.Flag(ctx, it.Output)
		if err != nil {
			return err
		}
		if !ok {
			continue
		}
		read++
		if f {
			flagged++
		}
		if it.Defect {
			truth++
		}
	}
	if read == 0 {
		return fmt.Errorf("the judge gave no readable verdict")
	}
	raw := float64(flagged) / float64(read)
	fmt.Fprintf(w, "judge flagged %.1f%% of %d replies\n", 100*raw, read)
	score := service.Score(c)
	if fixed, err := service.Correct(raw, score.Recall, score.TNR); err != nil {
		fmt.Fprintln(w, "not corrected:", err)
	} else {
		fmt.Fprintf(w, "corrected estimate using test-split TPR and TNR: %.1f%%\n", 100*fixed)
	}
	fmt.Fprintf(w, "true defect rate of this synthetic traffic: %.1f%% (unknowable in real life)\n", 100*float64(truth)/float64(read))
	fmt.Fprintln(w, "The correction is only as good as TPR and TNR, and those came from few defects.")

	fmt.Fprintln(w, "\ncost:", budget)
	return nil
}

// fewShot picks two training examples of each class.
func fewShot(train []domain.Item) []domain.Item {
	var out []domain.Item
	var n [2]int
	for _, it := range train {
		k := 0
		if it.Defect {
			k = 1
		}
		if n[k] < 2 {
			out = append(out, it)
			n[k]++
		}
	}
	return out
}
