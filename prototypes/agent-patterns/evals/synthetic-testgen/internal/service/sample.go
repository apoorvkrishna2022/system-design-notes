// Package service samples tuples and filters the queries a model writes.
package service

import "prototypes/agent-patterns/evals/synthetic-testgen/internal/domain"

// Product lists every valid tuple.
func Product(dims []domain.Dimension, valid func(domain.Tuple) bool) []domain.Tuple {
	all := []domain.Tuple{{}}
	for _, d := range dims {
		var next []domain.Tuple
		for _, t := range all {
			for _, v := range d.Values {
				next = append(next, append(append(domain.Tuple{}, t...), v))
			}
		}
		all = next
	}
	var out []domain.Tuple
	for _, t := range all {
		if valid(t) {
			out = append(out, t)
		}
	}
	return out
}

func distance(a, b domain.Tuple) (n int) {
	for i := range a {
		if a[i] != b[i] {
			n++
		}
	}
	return
}

// FarthestPoint repeatedly takes the tuple whose nearest already chosen tuple
// is farthest away, so a small budget still spreads over all dimensions.
func FarthestPoint(all []domain.Tuple, n int) []domain.Tuple {
	if len(all) == 0 || n <= 0 {
		return nil
	}
	chosen := []domain.Tuple{all[0]}
	nearest := make([]int, len(all))
	for i := range all {
		nearest[i] = distance(all[i], all[0])
	}
	for len(chosen) < n && len(chosen) < len(all) {
		best := 0
		for i := range all {
			if nearest[i] > nearest[best] {
				best = i
			}
		}
		chosen = append(chosen, all[best])
		for i := range all {
			nearest[i] = min(nearest[i], distance(all[i], all[best]))
		}
	}
	return chosen
}

// PairCoverage is the share of value pairs (across two dimensions) that occur in
// the sample, out of those that are possible at all.
func PairCoverage(sample, all []domain.Tuple) float64 {
	pairs := func(ts []domain.Tuple) map[[4]any]bool {
		m := map[[4]any]bool{}
		for _, t := range ts {
			for i := range t {
				for j := i + 1; j < len(t); j++ {
					m[[4]any{i, t[i], j, t[j]}] = true
				}
			}
		}
		return m
	}
	total := len(pairs(all))
	if total == 0 {
		return 0
	}
	return float64(len(pairs(sample))) / float64(total)
}
