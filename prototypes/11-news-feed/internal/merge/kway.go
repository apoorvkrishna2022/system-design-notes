// Package merge combines several newest-first lists into one (fan-out on read).
//
// A max-heap holds the head of each list. Taking the largest and replacing it
// with the next element of the same list costs O(log k), so reading n posts
// from k authors costs O(k + n log k), far cheaper than concatenating
// everything and sorting it.
package merge

type cursor[T ~uint64] struct{ list []T }

// Newest returns up to n distinct ids, largest first, taken from lists that
// are each sorted largest first.
func Newest[T ~uint64](lists [][]T, n int) []T {
	var h []cursor[T]
	for _, l := range lists {
		if len(l) > 0 {
			h = append(h, cursor[T]{l})
		}
	}
	// down moves h[i] below any child with a larger head.
	down := func(i int) {
		for {
			big := i
			for c := 2*i + 1; c <= 2*i+2 && c < len(h); c++ {
				if h[c].list[0] > h[big].list[0] {
					big = c
				}
			}
			if big == i {
				return
			}
			h[i], h[big] = h[big], h[i]
			i = big
		}
	}
	for i := len(h)/2 - 1; i >= 0; i-- { // heapify in O(k)
		down(i)
	}
	var out []T
	for len(h) > 0 && len(out) < n {
		v := h[0].list[0]
		if len(out) == 0 || out[len(out)-1] != v { // drop duplicates
			out = append(out, v)
		}
		if h[0].list = h[0].list[1:]; len(h[0].list) == 0 {
			h[0] = h[len(h)-1]
			h = h[:len(h)-1]
		}
		down(0)
	}
	return out
}
