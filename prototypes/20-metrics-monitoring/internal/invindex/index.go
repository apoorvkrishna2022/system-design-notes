// Package invindex answers "which series have region=us AND env=prod?" without
// looking at every series.
//
// For each label=value it keeps a POSTING LIST of series ids. Ids are handed
// out in increasing order, so the lists are sorted by construction and can be
// intersected in one linear pass, the same idea search engines use for words.
package invindex

import "prototypes/20-metrics-monitoring/internal/domain"

type Index struct{ postings map[string][]int }

func New() *Index { return &Index{postings: map[string][]int{}} }

// Add registers a series. ids must increase from call to call.
func (ix *Index) Add(id int, l domain.Labels) {
	for k, v := range l {
		key := k + "\x00" + v
		ix.postings[key] = append(ix.postings[key], id)
	}
}

// Intersect walks two sorted lists with one pointer each: O(len a + len b).
func Intersect(a, b []int) (out []int) {
	for i, j := 0, 0; i < len(a) && j < len(b); {
		switch {
		case a[i] < b[j]:
			i++
		case a[i] > b[j]:
			j++
		default:
			out = append(out, a[i])
			i, j = i+1, j+1
		}
	}
	return out
}

// Subtract returns the ids in a that are not in b.
func Subtract(a, b []int) (out []int) {
	j := 0
	for _, x := range a {
		for j < len(b) && b[j] < x {
			j++
		}
		if j == len(b) || b[j] != x {
			out = append(out, x)
		}
	}
	return out
}

// Lookup needs at least one positive matcher (the metric name always is one).
func (ix *Index) Lookup(ms []domain.Matcher) []int {
	var ids []int
	started := false
	for _, m := range ms {
		if m.Negate {
			continue
		}
		list := ix.postings[m.Name+"\x00"+m.Value]
		if !started {
			ids, started = list, true
		} else {
			ids = Intersect(ids, list)
		}
	}
	for _, m := range ms {
		if m.Negate {
			ids = Subtract(ids, ix.postings[m.Name+"\x00"+m.Value])
		}
	}
	return ids
}
