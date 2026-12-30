// Package queue is a FIFO on a growable circular buffer.
package queue

// Queue avoids the q = q[1:] idiom, which keeps re-allocating: head chases the
// tail around the ring and the buffer grows only when it is really full.
type Queue[T any] struct {
	buf        []T
	head, size int
}

func (q *Queue[T]) Len() int { return q.size }

func (q *Queue[T]) Push(x T) {
	if q.size == len(q.buf) {
		grown := make([]T, max(8, 2*len(q.buf)))
		for i := 0; i < q.size; i++ {
			grown[i] = q.At(i)
		}
		q.buf, q.head = grown, 0
	}
	q.buf[(q.head+q.size)%len(q.buf)] = x
	q.size++
}

// At returns the i-th oldest element.
func (q *Queue[T]) At(i int) T { return q.buf[(q.head+i)%len(q.buf)] }

// Pop removes the oldest element. The queue must not be empty.
func (q *Queue[T]) Pop() T {
	x := q.buf[q.head]
	var zero T
	q.buf[q.head] = zero
	q.head = (q.head + 1) % len(q.buf)
	q.size--
	return x
}
