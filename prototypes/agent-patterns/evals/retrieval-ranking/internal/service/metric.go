// Package service holds MRR and nDCG.
package service

import (
	"math"
	"sort"

	"prototypes/agent-patterns/evals/retrieval-ranking/internal/domain"
)

// Gain turns a grade into a score contribution.
type Gain func(grade int) float64

// Linear and Exponential are the two common gain functions; they give
// different nDCG values, so reports must say which one was used.
func Linear(g int) float64      { return float64(g) }
func Exponential(g int) float64 { return math.Pow(2, float64(g)) - 1 }

// dedupe keeps the first occurrence: a retriever that repeats a good document
// must not be paid twice (nDCG could otherwise exceed 1).
func dedupe(ranked []string) []string {
	seen := map[string]bool{}
	var out []string
	for _, d := range ranked {
		if !seen[d] {
			seen[d] = true
			out = append(out, d)
		}
	}
	return out
}

// DCG sums gain / log2(rank+1) over the first k grades.
func DCG(grades []int, k int, g Gain) float64 {
	sum := 0.0
	for i := 0; i < len(grades) && i < k; i++ {
		sum += g(grades[i]) / math.Log2(float64(i+2))
	}
	return sum
}

// NDCG divides by the DCG of the best ordering of ALL judged documents,
// including those the retriever never returned.
func NDCG(ranked []string, j domain.Judgments, k int, g Gain) float64 {
	var got, ideal []int
	for _, d := range dedupe(ranked) {
		got = append(got, j[d])
	}
	for _, grade := range j {
		ideal = append(ideal, grade)
	}
	sort.Sort(sort.Reverse(sort.IntSlice(ideal)))
	best := DCG(ideal, k, g)
	if best == 0 {
		return 0
	}
	return DCG(got, k, g) / best
}

// ReciprocalRank is 1/rank of the first relevant document, 0 if none in top k.
func ReciprocalRank(ranked []string, j domain.Judgments, k int) float64 {
	for i, d := range dedupe(ranked) {
		if i >= k {
			break
		}
		if j[d] > 0 {
			return 1 / float64(i+1)
		}
	}
	return 0
}

// Hit is the naive metric: 1 if anything relevant appears in the top k.
func Hit(ranked []string, j domain.Judgments, k int) float64 {
	if ReciprocalRank(ranked, j, k) > 0 {
		return 1
	}
	return 0
}

// Mean averages a per-query metric over queries; runs[i] answers qs[i].
// A query with no run scores 0 rather than being dropped.
func Mean(qs []domain.Query, runs [][]string, metric func([]string, domain.Judgments) float64) float64 {
	if len(qs) == 0 {
		return 0
	}
	sum := 0.0
	for i, q := range qs {
		if i < len(runs) {
			sum += metric(runs[i], q.Judged)
		}
	}
	return sum / float64(len(qs))
}
