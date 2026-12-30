// Package domain is the thought graph's vertex and the scoring of a thought.
package domain

// Thought is one intermediate result. Edges are the Parents: a merge has two,
// which is exactly what a tree cannot express.
type Thought struct {
	ID      int
	Op      string // "input", "sort", "merge", "refine"
	Items   []int
	Parents []int
	Errors  int // computed by Score, 0 is perfect
}

// Score counts missing and invented numbers plus out-of-order neighbours,
// against the numbers the thought was supposed to sort.
func Score(want, got []int) int {
	count := map[int]int{}
	for _, v := range want {
		count[v]++
	}
	for _, v := range got {
		count[v]--
	}
	errs := 0
	for _, c := range count {
		errs += max(c, -c)
	}
	for i := 1; i < len(got); i++ {
		if got[i-1] > got[i] {
			errs++
		}
	}
	return errs
}
