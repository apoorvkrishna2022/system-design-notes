// Package queue is a hand-written bounded mailbox.
package queue

import "sync"

// Queue is a bounded FIFO ring buffer between a producer and one consumer.
// When full it drops the OLDEST message: for locations a newer fix replaces an
// old one, and one slow consumer must never stall the publisher.
type Queue[T any] struct {
	mu      sync.Mutex
	ready   *sync.Cond
	buf     []T
	head, n int
	closed  bool
	Dropped int
}

// New returns a queue holding at most capacity messages.
func New[T any](capacity int) *Queue[T] {
	q := &Queue[T]{buf: make([]T, capacity)}
	q.ready = sync.NewCond(&q.mu)
	return q
}

func (q *Queue[T]) Push(v T) {
	q.mu.Lock()
	defer q.mu.Unlock()
	if q.closed {
		return
	}
	if q.n == len(q.buf) {
		q.head = (q.head + 1) % len(q.buf)
		q.n--
		q.Dropped++
	}
	q.buf[(q.head+q.n)%len(q.buf)] = v
	q.n++
	q.ready.Signal()
}

// Pop blocks until a message arrives; ok is false once closed and drained.
func (q *Queue[T]) Pop() (v T, ok bool) {
	q.mu.Lock()
	defer q.mu.Unlock()
	for q.n == 0 && !q.closed {
		q.ready.Wait()
	}
	if q.n == 0 {
		return v, false
	}
	v = q.buf[q.head]
	var zero T
	q.buf[q.head] = zero
	q.head = (q.head + 1) % len(q.buf)
	q.n--
	return v, true
}

func (q *Queue[T]) Close() {
	q.mu.Lock()
	defer q.mu.Unlock()
	q.closed = true
	q.ready.Broadcast()
}

func (q *Queue[T]) DroppedCount() int {
	q.mu.Lock()
	defer q.mu.Unlock()
	return q.Dropped
}
