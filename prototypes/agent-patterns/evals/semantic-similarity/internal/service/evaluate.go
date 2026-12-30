// Package service holds the similarity metrics, their calibration and grading.
package service

import (
	"context"
	"fmt"

	"prototypes/agent-patterns/evals/semantic-similarity/internal/domain"
	"prototypes/agent-patterns/evals/semantic-similarity/internal/repository"
	kit "prototypes/agent-patterns/internal/agentkit"
)

// At measures a metric against the human labels at one threshold.
func At(m Metric, pairs []domain.Pair, threshold float64) domain.Quality {
	var tp, fp, tn, fn float64
	for _, p := range pairs {
		switch said := m.Score(p.A, p.B) >= threshold; {
		case said && p.Same:
			tp++
		case said:
			fp++
		case p.Same:
			fn++
		default:
			tn++
		}
	}
	q := domain.Quality{Threshold: threshold, Accuracy: (tp + tn) / max(1, tp+tn+fp+fn)}
	if tp > 0 {
		q.Precision, q.Recall = tp/(tp+fp), tp/(tp+fn)
	}
	return q
}

// Calibrate sweeps thresholds and keeps the most accurate. A threshold chosen
// by feel ("0.8 sounds similar") is the usual mistake.
func Calibrate(m Metric, pairs []domain.Pair) domain.Quality {
	var best domain.Quality
	for i := 1; i < 100; i++ {
		if q := At(m, pairs, float64(i)/100); q.Accuracy > best.Accuracy {
			best = q
		}
	}
	return best
}

// Metrics returns every metric, with TF-IDF statistics taken from the pairs.
func Metrics(pairs []domain.Pair) []Metric {
	var corpus []string
	for _, p := range pairs {
		corpus = append(corpus, p.A, p.B)
	}
	tf := TFIDF(corpus)
	return []Metric{TokenF1(), tf, Trigram(), Guarded(tf)}
}

// Graded is one model answer scored against its reference.
type Graded struct {
	Question     domain.Question
	Reply, Guard string
	Score        float64
	Pass         bool
}

// GradeAnswers asks the model each question and applies metric and threshold.
func GradeAnswers(ctx context.Context, model kit.Model, data repository.Data, m Metric, threshold float64) ([]Graded, error) {
	var out []Graded
	for _, q := range data.Questions() {
		reply, err := kit.Ask(ctx, model, q.ID, "Answer in one sentence.", q.Prompt)
		if err != nil {
			return out, fmt.Errorf("%s: %w", q.ID, err)
		}
		s := m.Score(q.Reference, reply)
		out = append(out, Graded{q, reply, Guard(q.Reference, reply), s, s >= threshold})
	}
	return out, nil
}
