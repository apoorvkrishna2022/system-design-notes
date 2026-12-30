// A binary min-heap, hand-written because it is the heart of delayed retries.
//
// It is a complete binary tree stored in a slice: the children of index i live
// at 2i+1 and 2i+2. The only rule is "a parent is never larger than its
// children", which puts the smallest item at index 0. Push and Pop move one
// item along a single root-to-leaf path, so both cost O(log n). A sorted slice
// would make every insert O(n).
package queue

type MinHeap[T any] struct {
	items []T
	less  func(a, b T) bool
}

func NewMinHeap[T any](less func(a, b T) bool) *MinHeap[T] {
	return &MinHeap[T]{less: less}
}

func (h *MinHeap[T]) Len() int { return len(h.items) }

// Peek returns the smallest item without removing it.
func (h *MinHeap[T]) Peek() (T, bool) {
	var zero T
	if len(h.items) == 0 {
		return zero, false
	}
	return h.items[0], true
}

// Push appends at the bottom and "sifts up" while smaller than the parent.
func (h *MinHeap[T]) Push(v T) {
	h.items = append(h.items, v)
	i := len(h.items) - 1
	for i > 0 {
		parent := (i - 1) / 2
		if !h.less(h.items[i], h.items[parent]) {
			break
		}
		h.items[i], h.items[parent] = h.items[parent], h.items[i]
		i = parent
	}
}

// Pop removes the root, moves the last item there and "sifts it down" towards
// the smaller child until the rule holds again.
func (h *MinHeap[T]) Pop() (T, bool) {
	top, ok := h.Peek()
	if !ok {
		return top, false
	}
	last := len(h.items) - 1
	h.items[0] = h.items[last]
	var zero T
	h.items[last] = zero // let the garbage collector reclaim it
	h.items = h.items[:last]
	for i := 0; ; {
		small := i
		for _, c := range []int{2*i + 1, 2*i + 2} {
			if c < len(h.items) && h.less(h.items[c], h.items[small]) {
				small = c
			}
		}
		if small == i {
			return top, true
		}
		h.items[i], h.items[small] = h.items[small], h.items[i]
		i = small
	}
}
