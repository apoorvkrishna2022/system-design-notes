package service

import (
	"math"
	"testing"

	"prototypes/agent-patterns/evals/retrieval-ranking/internal/domain"
)

func near(t *testing.T, got, want, tol float64) {
	t.Helper()
	if math.Abs(got-want) > tol {
		t.Errorf("got %v want %v", got, want)
	}
}

// Worked example from the Wikipedia DCG article.
func TestNDCGWikipedia(t *testing.T) {
	j := domain.Judgments{"d1": 3, "d2": 2, "d3": 3, "d4": 0, "d5": 1, "d6": 2, "d7": 3, "d8": 2}
	run := []string{"d1", "d2", "d3", "d4", "d5", "d6"}
	near(t, DCG([]int{3, 2, 3, 0, 1, 2}, 6, Linear), 6.861, 0.001)
	near(t, NDCG(run, j, 6, Linear), 0.785, 0.001)
}

// Worked example from the Wikipedia MRR article: ranks 3, 2, 1 -> 11/18.
func TestMRRWikipedia(t *testing.T) {
	qs := []domain.Query{{Judged: domain.Judgments{"cats": 1}}, {Judged: domain.Judgments{"tori": 1}}, {Judged: domain.Judgments{"viruses": 1}}}
	runs := [][]string{{"catten", "cati", "cats"}, {"torii", "tori", "toruses"}, {"viruses", "virii", "viri"}}
	near(t, Mean(qs, runs, func(r []string, j domain.Judgments) float64 { return ReciprocalRank(r, j, 3) }), 11.0/18, 1e-9)
}

func TestEdges(t *testing.T) {
	j := domain.Judgments{"a": 2}
	near(t, NDCG(nil, j, 5, Linear), 0, 0)
	near(t, NDCG([]string{"a"}, domain.Judgments{}, 5, Linear), 0, 0)
	near(t, NDCG([]string{"a", "a", "a"}, j, 5, Exponential), 1, 1e-12)
	near(t, ReciprocalRank([]string{"x", "a"}, j, 1), 0, 0)
	near(t, Exponential(3), 7, 0)
}
