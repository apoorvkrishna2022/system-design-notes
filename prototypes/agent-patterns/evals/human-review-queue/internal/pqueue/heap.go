// Package pqueue is a binary heap written out by hand.
package pqueue

// Heap keeps the "smallest" element (by less) at index 0. It is a complete
// binary tree stored in a slice: the children of i are at 2i+1 and 2i+2. The
// only rule is that no child sorts before its parent, so finding the minimum is
// O(1) and restoring the rule after a change walks one root-to-leaf path,
// O(log n). It is not safe for concurrent use; the owner locks.
type Heap[T any] struct {
	items []T
	less  func(a, b T) bool
}

// New builds an empty heap.
func New[T any](less func(a, b T) bool) *Heap[T] { return &Heap[T]{less: less} }

// Len is the number of elements.
func (h *Heap[T]) Len() int { return len(h.items) }

// Push adds at the end, then sifts up while it sorts before its parent.
func (h *Heap[T]) Push(v T) {
	h.items = append(h.items, v)
	for i := len(h.items) - 1; i > 0; {
		parent := (i - 1) / 2
		if !h.less(h.items[i], h.items[parent]) {
			return
		}
		h.items[i], h.items[parent] = h.items[parent], h.items[i]
		i = parent
	}
}

// Pop removes the root: the last element takes its place and sifts down,
// swapping with the smaller child until both children sort after it.
func (h *Heap[T]) Pop() (T, bool) {
	var zero T
	if len(h.items) == 0 {
		return zero, false
	}
	top, last := h.items[0], len(h.items)-1
	h.items[0], h.items[last] = h.items[last], zero
	h.items = h.items[:last]
	for i := 0; ; {
		best := i
		for _, c := range []int{2*i + 1, 2*i + 2} {
			if c < len(h.items) && h.less(h.items[c], h.items[best]) {
				best = c
			}
		}
		if best == i {
			return top, true
		}
		h.items[i], h.items[best] = h.items[best], h.items[i]
		i = best
	}
}
