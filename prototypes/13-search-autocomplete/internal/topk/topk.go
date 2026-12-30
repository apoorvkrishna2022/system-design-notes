// Package topk keeps the k best suggestions out of a stream using a min-heap of
// size k, written by hand.
//
// The root is the WORST of the kept items. A new item only has to beat the
// root, so selecting k from n costs O(n log k) instead of sorting all n.
package topk

import "prototypes/13-search-autocomplete/internal/domain"

type Selector struct {
	k     int
	items []domain.Suggestion // items[i] is never better than its children
}

func New(k int) *Selector { return &Selector{k: k} }

func worse(a, b domain.Suggestion) bool { return domain.Better(b, a) }

func (s *Selector) Offer(x domain.Suggestion) {
	if len(s.items) < s.k {
		s.items = append(s.items, x)
		for i := len(s.items) - 1; i > 0; { // sift up
			parent := (i - 1) / 2
			if !worse(s.items[i], s.items[parent]) {
				return
			}
			s.items[i], s.items[parent] = s.items[parent], s.items[i]
			i = parent
		}
		return
	}
	if s.k == 0 || !domain.Better(x, s.items[0]) {
		return
	}
	s.items[0] = x
	s.down(0, len(s.items))
}

func (s *Selector) down(i, n int) {
	for {
		worst := i
		for _, c := range [2]int{2*i + 1, 2*i + 2} {
			if c < n && worse(s.items[c], s.items[worst]) {
				worst = c
			}
		}
		if worst == i {
			return
		}
		s.items[i], s.items[worst] = s.items[worst], s.items[i]
		i = worst
	}
}

// Sorted returns the kept items best first (heap sort: repeatedly move the
// worst to the end). The selector must not be used afterwards.
func (s *Selector) Sorted() []domain.Suggestion {
	for n := len(s.items) - 1; n > 0; n-- {
		s.items[0], s.items[n] = s.items[n], s.items[0]
		s.down(0, n)
	}
	return s.items
}
