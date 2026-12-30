// Package ringqueue is a bounded FIFO on a circular buffer.
package ringqueue

// Queue is a fixed-size circular buffer. head is the oldest element and indexes
// wrap with %, so Push and Pop are O(1) and never allocate. A full queue
// refuses new items: the caller decides what overload means.
type Queue[T any] struct {
	buf        []T
	head, size int
}

func New[T any](capacity int) *Queue[T] { return &Queue[T]{buf: make([]T, capacity)} }

func (q *Queue[T]) Len() int { return q.size }

func (q *Queue[T]) Push(v T) bool {
	if q.size == len(q.buf) {
		return false
	}
	q.buf[(q.head+q.size)%len(q.buf)] = v
	q.size++
	return true
}

func (q *Queue[T]) Pop() (v T, ok bool) {
	if q.size == 0 {
		return v, false
	}
	v = q.buf[q.head]
	q.head = (q.head + 1) % len(q.buf)
	q.size--
	return v, true
}
