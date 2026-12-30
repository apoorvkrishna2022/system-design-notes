// Package heap is a binary min-heap, written out because it is what makes
// politeness efficient: "which host may be contacted next?" in O(log n).
package heap

// Heap keeps a tree in a slice: the children of i are 2i+1 and 2i+2. The only
// rule is that a parent is never larger than its children, so the minimum is
// always at index 0. Push sifts the new element up; Pop sifts the moved one
// down. Each walks one path of the tree, hence O(log n).
type Heap[T any] struct {
	items []T
	less  func(a, b T) bool
}

func New[T any](less func(a, b T) bool) *Heap[T] { return &Heap[T]{less: less} }

func (h *Heap[T]) Len() int { return len(h.items) }

// Peek returns the minimum without removing it. The heap must not be empty.
func (h *Heap[T]) Peek() T { return h.items[0] }

func (h *Heap[T]) Push(x T) {
	h.items = append(h.items, x)
	for i := len(h.items) - 1; i > 0; {
		parent := (i - 1) / 2
		if !h.less(h.items[i], h.items[parent]) {
			return
		}
		h.items[i], h.items[parent] = h.items[parent], h.items[i]
		i = parent
	}
}

// Pop removes and returns the minimum. The heap must not be empty.
func (h *Heap[T]) Pop() T {
	top := h.items[0]
	last := len(h.items) - 1
	h.items[0] = h.items[last]
	h.items = h.items[:last]
	for i := 0; ; {
		small := i
		for _, c := range [2]int{2*i + 1, 2*i + 2} {
			if c < len(h.items) && h.less(h.items[c], h.items[small]) {
				small = c
			}
		}
		if small == i {
			return top
		}
		h.items[i], h.items[small] = h.items[small], h.items[i]
		i = small
	}
}
