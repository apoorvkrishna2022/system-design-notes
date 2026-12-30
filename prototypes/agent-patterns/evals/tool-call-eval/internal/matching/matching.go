// Package matching pairs expected calls with actual calls.
package matching

// Max returns the size of a maximum bipartite matching between n left and m
// right items (Kuhn's augmenting-path algorithm).
//
// Why not greedy: if expected A accepts calls 1 and 2 but expected B accepts
// only call 1, greedy gives call 1 to A and then reports B as missing. An
// augmenting path moves A over to call 2 instead.
func Max(n, m int, ok func(i, j int) bool) int {
	owner := make([]int, m) // owner[j] is the left item holding j, or -1
	for j := range owner {
		owner[j] = -1
	}
	size := 0
	for i := range n {
		seen := make([]bool, m)
		var try func(i int) bool
		try = func(i int) bool {
			for j := range m {
				if seen[j] || !ok(i, j) {
					continue
				}
				seen[j] = true
				if owner[j] < 0 || try(owner[j]) {
					owner[j] = i
					return true
				}
			}
			return false
		}
		if try(i) {
			size++
		}
	}
	return size
}
