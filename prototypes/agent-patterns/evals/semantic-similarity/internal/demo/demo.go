// Package demo is the narrated run.
package demo

import (
	"context"
	"io"

	"prototypes/agent-patterns/evals/semantic-similarity/internal/repository"
	"prototypes/agent-patterns/evals/semantic-similarity/internal/service"
	kit "prototypes/agent-patterns/internal/agentkit"
)

// Script is the fake model: one contradiction, one wrong number and one
// correct answer in different words.
func Script() kit.Model {
	return kit.NewFake().
		On("cancel", kit.Say("Yes, orders can be cancelled after shipping.")).
		On("limit", kit.Say("The upload limit is 250 MB per file.")).
		On("free", kit.Say("We do not charge delivery when you spend more than 50 dollars."))
}

// Run calibrates the metrics, then grades model answers.
func Run(ctx context.Context, w io.Writer, m kit.Model) error {
	t := kit.NewTrace(w)
	data := repository.Default()
	pairs := data.Pairs()
	metrics := service.Metrics(pairs)
	t.Section("scores on human-labelled pairs")
	for _, p := range pairs {
		t.Log("", "pair", "same=%-5t tfidf=%.2f trigram=%.2f guard=%q | %s / %s", p.Same, metrics[1].Score(p.A, p.B), metrics[2].Score(p.A, p.B), service.Guard(p.A, p.B), p.A, p.B)
	}
	t.Section("best threshold per metric (chosen on these same %d pairs, so optimistic)", len(pairs))
	for _, mt := range metrics {
		q := service.Calibrate(mt, pairs)
		t.Log("", "metric", "%-19s threshold=%.2f accuracy=%.0f%% precision=%.0f%% recall=%.0f%%", mt.Name, q.Threshold, 100*q.Accuracy, 100*q.Precision, 100*q.Recall)
	}
	t.Section("one metric across thresholds: precision and recall pull apart")
	for _, th := range []float64{0.05, 0.2, 0.5, 0.8, 0.95} {
		q := service.At(metrics[3], pairs, th)
		t.Log("", "sweep", "%s >= %.2f: accuracy=%.0f%% precision=%.0f%% recall=%.0f%%", metrics[3].Name, th, 100*q.Accuracy, 100*q.Precision, 100*q.Recall)
	}
	guarded := metrics[3]
	threshold := service.Calibrate(guarded, pairs).Threshold
	t.Section("grading model answers with %s >= %.2f", guarded.Name, threshold)
	budget := kit.NewBudget(kit.Limits{MaxCalls: 6})
	graded, err := service.GradeAnswers(ctx, kit.Traced(kit.Limit(m, budget), t), data, guarded, threshold)
	if err != nil {
		return err
	}
	for _, g := range graded {
		t.Log("", "grade", "%-7s raw tfidf=%.2f guarded=%.2f pass=%t %s", g.Question.ID, metrics[1].Score(g.Question.Reference, g.Reply), g.Score, g.Pass, g.Guard)
	}
	t.Log("", "note", "a correct paraphrase can still fail: overlap metrics do not know meaning")
	t.Log("", "budget", "%s", budget)
	return nil
}
