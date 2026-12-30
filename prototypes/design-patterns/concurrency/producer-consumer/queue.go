package main

import (
	"errors"
	"sync"
)

var ErrClosed = errors.New("queue closed")

// BoundedQueue is a ring buffer with two condition variables, written out to
// show what a buffered Go channel does for you.
type BoundedQueue[T any] struct {
	mu       sync.Mutex
	notFull  *sync.Cond // producers sleep here
	notEmpty *sync.Cond // consumers sleep here
	buf      []T
	head     int
	size     int
	closed   bool
}

func NewBoundedQueue[T any](capacity int) *BoundedQueue[T] {
	q := &BoundedQueue[T]{buf: make([]T, max(capacity, 1))}
	q.notFull, q.notEmpty = sync.NewCond(&q.mu), sync.NewCond(&q.mu)
	return q
}

// Put blocks while the queue is full. That blocking IS the backpressure.
func (q *BoundedQueue[T]) Put(v T) error {
	q.mu.Lock()
	defer q.mu.Unlock()
	for q.size == len(q.buf) && !q.closed { // loop: re-check after every wake-up
		q.notFull.Wait()
	}
	if q.closed {
		return ErrClosed
	}
	q.buf[(q.head+q.size)%len(q.buf)] = v
	q.size++
	q.notEmpty.Signal()
	return nil
}

// Get blocks while empty. After Close it still returns what is left.
func (q *BoundedQueue[T]) Get() (T, bool) {
	q.mu.Lock()
	defer q.mu.Unlock()
	for q.size == 0 && !q.closed {
		q.notEmpty.Wait()
	}
	var zero T
	if q.size == 0 {
		return zero, false
	}
	v := q.buf[q.head]
	q.buf[q.head] = zero // let the GC reclaim it
	q.head = (q.head + 1) % len(q.buf)
	q.size--
	q.notFull.Signal()
	return v, true
}

func (q *BoundedQueue[T]) Len() int {
	q.mu.Lock()
	defer q.mu.Unlock()
	return q.size
}

// Close wakes everyone: Broadcast, because all waiters must see it.
func (q *BoundedQueue[T]) Close() {
	q.mu.Lock()
	defer q.mu.Unlock()
	q.closed = true
	q.notFull.Broadcast()
	q.notEmpty.Broadcast()
}
