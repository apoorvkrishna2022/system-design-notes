// Package queue is the fan-out message queue (Kafka in production): publishing
// a post returns immediately, and workers update followers' feeds afterwards.
//
// It is a bounded ring buffer guarded by a mutex with two condition variables.
// Bounded matters: when workers fall behind, Publish blocks and slows the
// producers down ("backpressure") instead of using memory without limit.
package queue

import "sync"

// Queue is a blocking FIFO.
type Queue[T any] struct {
	mu                sync.Mutex
	notEmpty, notFull *sync.Cond
	idle              *sync.Cond
	buf               []T
	head, size        int
	unfinished        int
	closed            bool
}

// New returns a queue holding at most capacity items.
func New[T any](capacity int) *Queue[T] {
	q := &Queue[T]{buf: make([]T, capacity)}
	q.notEmpty, q.notFull, q.idle = sync.NewCond(&q.mu), sync.NewCond(&q.mu), sync.NewCond(&q.mu)
	return q
}

// Publish adds an item, waiting while the queue is full.
func (q *Queue[T]) Publish(v T) {
	q.mu.Lock()
	defer q.mu.Unlock()
	for q.size == len(q.buf) && !q.closed {
		q.notFull.Wait()
	}
	if q.closed {
		return
	}
	q.buf[(q.head+q.size)%len(q.buf)] = v
	q.size++
	q.unfinished++
	q.notEmpty.Signal()
}

// Consume waits for an item. It returns false once closed and empty.
func (q *Queue[T]) Consume() (T, bool) {
	q.mu.Lock()
	defer q.mu.Unlock()
	var zero T
	for q.size == 0 && !q.closed {
		q.notEmpty.Wait()
	}
	if q.size == 0 {
		return zero, false
	}
	v := q.buf[q.head]
	q.buf[q.head] = zero
	q.head = (q.head + 1) % len(q.buf)
	q.size--
	q.notFull.Signal()
	return v, true
}

// Ack says a consumed item has been fully processed.
func (q *Queue[T]) Ack() {
	q.mu.Lock()
	defer q.mu.Unlock()
	q.unfinished--
	if q.unfinished == 0 {
		q.idle.Broadcast()
	}
}

// WaitIdle blocks until every published item has been acknowledged.
func (q *Queue[T]) WaitIdle() {
	q.mu.Lock()
	defer q.mu.Unlock()
	for q.unfinished > 0 {
		q.idle.Wait()
	}
}

// Close wakes everybody up; consumers drain what is left and stop.
func (q *Queue[T]) Close() {
	q.mu.Lock()
	defer q.mu.Unlock()
	q.closed = true
	q.notEmpty.Broadcast()
	q.notFull.Broadcast()
}
