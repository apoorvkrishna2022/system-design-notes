package queue

// A binary heap in a slice: the children of i are 2i+1 and 2i+2, and a parent is
// never due later than its children, so the root is the next item due. Push and
// pop are O(log n).
type minHeap[T any] []*Item[T]

func (h *minHeap[T]) push(it *Item[T]) {
	*h = append(*h, it)
	s := *h
	for i := len(s) - 1; i > 0; { // sift up
		parent := (i - 1) / 2
		if !s[i].NextAt.Before(s[parent].NextAt) {
			break
		}
		s[i], s[parent] = s[parent], s[i]
		i = parent
	}
}

func (h *minHeap[T]) pop() *Item[T] {
	s := *h
	top, last := s[0], len(s)-1
	s[0], s = s[last], s[:last]
	for i := 0; ; { // sift down
		small := i
		for _, c := range []int{2*i + 1, 2*i + 2} {
			if c < len(s) && s[c].NextAt.Before(s[small].NextAt) {
				small = c
			}
		}
		if small == i {
			break
		}
		s[i], s[small] = s[small], s[i]
		i = small
	}
	*h = s
	return top
}
