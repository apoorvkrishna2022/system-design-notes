// Package service implements the drift statistics.
package service

import (
	"math"
	"slices"
	"strings"
)

// PSI, the population stability index, sums (cur-ref)*ln(cur/ref) over bins.
// A common rule of thumb reads <0.1 as stable and >0.25 as a large shift.
func psi(ref, cur []float64) float64 {
	sum := func(x []float64) (s float64) {
		for _, v := range x {
			s += v
		}
		return
	}
	nr, nc := sum(ref), sum(cur)
	out := 0.0
	for i := range ref {
		// Add half a count so that an empty bin does not give ln(0).
		p := (ref[i] + 0.5) / (nr + 0.5*float64(len(ref)))
		q := (cur[i] + 0.5) / (nc + 0.5*float64(len(ref)))
		out += (q - p) * math.Log(q/p)
	}
	return out
}

// PSINumeric bins both samples at the quantiles of the reference.
func PSINumeric(ref, cur []float64, bins int) float64 {
	if len(ref) == 0 || len(cur) == 0 || bins < 2 {
		return 0
	}
	s := slices.Sorted(slices.Values(ref))
	edges := make([]float64, bins-1)
	for i := range edges {
		edges[i] = s[(i+1)*len(s)/bins]
	}
	count := func(x []float64) []float64 {
		c := make([]float64, bins)
		for _, v := range x {
			i, _ := slices.BinarySearch(edges, v)
			c[i]++
		}
		return c
	}
	return psi(count(ref), count(cur))
}

// PSICategorical uses one bin per category.
func PSICategorical(ref, cur []string) float64 {
	idx := map[string]int{}
	for _, v := range slices.Concat(ref, cur) {
		if _, ok := idx[v]; !ok {
			idx[v] = len(idx)
		}
	}
	count := func(x []string) []float64 {
		c := make([]float64, len(idx))
		for _, v := range x {
			c[idx[v]]++
		}
		return c
	}
	return psi(count(ref), count(cur))
}

// KS is the two-sample Kolmogorov-Smirnov statistic (largest gap between the
// two cumulative distributions) and its critical value at the 1% level.
func KS(a, b []float64) (d, critical float64) {
	if len(a) == 0 || len(b) == 0 {
		return 0, 1
	}
	x, y := slices.Sorted(slices.Values(a)), slices.Sorted(slices.Values(b))
	i, j := 0, 0
	for i < len(x) && j < len(y) {
		v := min(x[i], y[j])
		for i < len(x) && x[i] == v {
			i++
		}
		for j < len(y) && y[j] == v {
			j++
		}
		d = max(d, math.Abs(float64(i)/float64(len(x))-float64(j)/float64(len(y))))
	}
	n, m := float64(len(x)), float64(len(y))
	return d, 1.628 * math.Sqrt((n+m)/(n*m))
}

// NewWords is the share of words in cur never seen in ref: a crude, readable
// stand-in for embedding drift.
func NewWords(ref, cur []string) float64 {
	seen := map[string]bool{}
	for _, t := range ref {
		for _, w := range strings.Fields(strings.ToLower(t)) {
			seen[w] = true
		}
	}
	n, unseen := 0, 0
	for _, t := range cur {
		for _, w := range strings.Fields(strings.ToLower(t)) {
			n++
			if !seen[w] {
				unseen++
			}
		}
	}
	if n == 0 {
		return 0
	}
	return float64(unseen) / float64(n)
}
