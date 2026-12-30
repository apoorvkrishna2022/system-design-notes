// Package topk keeps the N largest items with a MIN-heap of size N.
//
// The smallest of the current top N sits at the root. A new item only has to
// beat the root to get in, so M items cost O(M log N) time and O(N) memory,
// instead of sorting all M. The heap is a binary tree stored in a slice: the
// children of index i are 2i+1 and 2i+2.
package topk

import (
	"slices"

	"prototypes/21-ad-click-aggregation/internal/domain"
)

type Heap struct {
	n     int
	items []domain.AdCount
}

func New(n int) *Heap { return &Heap{n: max(n, 0)} }

// less orders by count; ties break on ad id so results are repeatable.
func less(a, b domain.AdCount) bool {
	return a.Count < b.Count || a.Count == b.Count && a.AdID > b.AdID
}

// Offer considers one item.
func (h *Heap) Offer(x domain.AdCount) {
	switch {
	case len(h.items) < h.n:
		h.items = append(h.items, x)
		h.up(len(h.items) - 1)
	case h.n > 0 && less(h.items[0], x):
		h.items[0] = x
		h.down(0)
	}
}

// up moves a new leaf towards the root while it is smaller than its parent.
func (h *Heap) up(i int) {
	for i > 0 {
		parent := (i - 1) / 2
		if !less(h.items[i], h.items[parent]) {
			return
		}
		h.items[i], h.items[parent] = h.items[parent], h.items[i]
		i = parent
	}
}

// down sinks an item below its smaller child until order is restored.
func (h *Heap) down(i int) {
	for {
		small := i
		for _, child := range []int{2*i + 1, 2*i + 2} {
			if child < len(h.items) && less(h.items[child], h.items[small]) {
				small = child
			}
		}
		if small == i {
			return
		}
		h.items[i], h.items[small] = h.items[small], h.items[i]
		i = small
	}
}

// Sorted returns the kept items, largest first.
func (h *Heap) Sorted() []domain.AdCount {
	out := slices.Clone(h.items)
	slices.SortFunc(out, func(a, b domain.AdCount) int {
		if less(b, a) {
			return -1
		}
		return 1
	})
	return out
}
