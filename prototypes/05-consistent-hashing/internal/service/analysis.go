package service

import (
	"math"

	"prototypes/05-consistent-hashing/internal/domain"
	"prototypes/05-consistent-hashing/internal/hashring"
)

// SpreadOf computes the load spread over the given nodes (a node with no entry
// has load zero, which matters: an idle node is also a form of imbalance).
func SpreadOf(nodes []string, load map[string]int) domain.Spread {
	if len(nodes) == 0 {
		return domain.Spread{}
	}
	s := domain.Spread{Min: math.Inf(1)}
	for _, n := range nodes {
		v := float64(load[n])
		s.Min, s.Max = min(s.Min, v), max(s.Max, v)
		s.Mean += v
	}
	s.Mean /= float64(len(nodes))
	var variance float64
	for _, n := range nodes {
		d := float64(load[n]) - s.Mean
		variance += d * d
	}
	if s.Mean > 0 {
		s.StdDevPct = 100 * math.Sqrt(variance/float64(len(nodes))) / s.Mean
		s.PeakToMean = s.Max / s.Mean
	}
	return s
}

// Assign records which node owns each key.
func Assign(r hashring.Router, keys []string) map[string]string {
	m := make(map[string]string, len(keys))
	for _, k := range keys {
		m[k] = r.Lookup(k)
	}
	return m
}

// MovedFraction is the share of keys whose owner changed.
func MovedFraction(before, after map[string]string) float64 {
	if len(before) == 0 {
		return 0
	}
	moved := 0
	for k, v := range before {
		if after[k] != v {
			moved++
		}
	}
	return float64(moved) / float64(len(before))
}

// CountLoad turns an assignment into keys-per-node.
func CountLoad(a map[string]string) map[string]int {
	load := map[string]int{}
	for _, n := range a {
		load[n]++
	}
	return load
}
