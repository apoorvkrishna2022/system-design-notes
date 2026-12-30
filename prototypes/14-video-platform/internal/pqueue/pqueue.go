// Package pqueue is a binary heap: the priority queue inside the transcoding
// resource manager.
//
// The tree is stored in a slice: the children of index i are 2i+1 and 2i+2.
// The only rule is "a parent is not lower priority than its children", so the
// best item is always at index 0. Push and Pop repair the rule along one path
// between leaf and root, costing O(log n), far cheaper than re-sorting.
package pqueue

type Queue[T any] struct {
	items []T
	less  func(a, b T) bool // true if a should be served before b
}

func New[T any](less func(a, b T) bool) *Queue[T] { return &Queue[T]{less: less} }

func (q *Queue[T]) Len() int { return len(q.items) }

func (q *Queue[T]) Push(x T) {
	q.items = append(q.items, x)
	for i := len(q.items) - 1; i > 0; { // sift up
		parent := (i - 1) / 2
		if !q.less(q.items[i], q.items[parent]) {
			break
		}
		q.items[i], q.items[parent] = q.items[parent], q.items[i]
		i = parent
	}
}

func (q *Queue[T]) Pop() (T, bool) {
	var zero T
	if len(q.items) == 0 {
		return zero, false
	}
	top := q.items[0]
	last := len(q.items) - 1
	q.items[0] = q.items[last]
	q.items[last] = zero
	q.items = q.items[:last]
	for i := 0; ; { // sift down
		best := i
		for _, c := range []int{2*i + 1, 2*i + 2} {
			if c < len(q.items) && q.less(q.items[c], q.items[best]) {
				best = c
			}
		}
		if best == i {
			return top, true
		}
		q.items[i], q.items[best] = q.items[best], q.items[i]
		i = best
	}
}
