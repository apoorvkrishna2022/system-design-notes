// Package service computes the metrics. It knows nothing about where chunks and
// cases are stored or which retriever and verifier are in use.
package service

import (
	"slices"
	"strings"
)

// ContextPrecision is rank-aware: the mean of precision@k over the positions k
// that hold a relevant chunk. A relevant chunk at rank 1 scores higher than the
// same chunk at rank 3. Nothing relevant retrieved scores 0.
func ContextPrecision(retrieved, relevant []string) float64 {
	hits, sum := 0, 0.0
	for i, id := range retrieved {
		if slices.Contains(relevant, id) {
			hits++
			sum += float64(hits) / float64(i+1)
		}
	}
	if hits == 0 {
		return 0
	}
	return sum / float64(hits)
}

// Ratio is supported/total over a list of verdicts. It backs both faithfulness
// (claims of the answer) and context recall (claims of the reference). No
// claims scores 0, so an empty answer cannot look perfectly faithful.
func Ratio(verdicts []bool) float64 {
	if len(verdicts) == 0 {
		return 0
	}
	n := 0
	for _, v := range verdicts {
		if v {
			n++
		}
	}
	return float64(n) / float64(len(verdicts))
}

// Claims splits an answer into one claim per sentence. Ragas asks a model to do
// this, which also separates two facts joined by "and".
func Claims(answer string) []string {
	var out []string
	for _, s := range strings.Split(strings.ReplaceAll(answer, "\n", " "), ". ") {
		if s = strings.TrimSuffix(strings.TrimSpace(s), "."); s != "" {
			out = append(out, s)
		}
	}
	return out
}
