// Package service records trajectories and scores them.
package service

import "slices"

// Exact: same calls, same order, nothing else.
func Exact(got, ref []string) bool { return slices.Equal(got, ref) }

// InOrder: ref is a subsequence of got; extra calls are allowed.
func InOrder(got, ref []string) bool {
	i := 0
	for _, g := range got {
		if i < len(ref) && g == ref[i] {
			i++
		}
	}
	return i == len(ref)
}

// overlap counts matches as multisets, so calling a needed tool five times
// earns one match, not five.
func overlap(got, ref []string) int {
	left := map[string]int{}
	for _, r := range ref {
		left[r]++
	}
	n := 0
	for _, g := range got {
		if left[g] > 0 {
			left[g]--
			n++
		}
	}
	return n
}

// AnyOrder: every reference call appears, in whatever order.
func AnyOrder(got, ref []string) bool { return overlap(got, ref) == len(ref) }

// Precision is the share of calls made that the reference wanted.
func Precision(got, ref []string) float64 {
	if len(got) == 0 {
		return 0
	}
	return float64(overlap(got, ref)) / float64(len(got))
}

// Recall is the share of reference calls that were made.
func Recall(got, ref []string) float64 {
	if len(ref) == 0 {
		return 1
	}
	return float64(overlap(got, ref)) / float64(len(ref))
}

// EditDistance is the fewest insertions, deletions and substitutions that turn
// got into ref (Levenshtein over whole calls, one row of memory). Unlike the
// yes/no matches it says how far off a path was.
func EditDistance(got, ref []string) int {
	row := make([]int, len(ref)+1)
	for j := range row {
		row[j] = j
	}
	for i := 1; i <= len(got); i++ {
		diag := row[0]
		row[0] = i
		for j := 1; j <= len(ref); j++ {
			cost := 1
			if got[i-1] == ref[j-1] {
				cost = 0
			}
			diag, row[j] = row[j], min(row[j]+1, row[j-1]+1, diag+cost)
		}
	}
	return row[len(ref)]
}
