package main

import (
	"errors"
	"sync"
)

var (
	ErrFull   = errors.New("queue full")
	ErrClosed = errors.New("queue closed")
)

// Queue is a FIFO with optional capacity, built as a ring buffer and two
// condition variables to show what a buffered channel does internally.
type Queue[T any] struct {
	mu                sync.Mutex
	notEmpty, notFull *sync.Cond
	buf               []T
	head, size        int
	bounded, closed   bool
	Peak              int // largest size seen (read after producers finish)
}

// NewQueue returns a queue of fixed capacity; capacity 0 means unbounded.
func NewQueue[T any](capacity int) *Queue[T] {
	q := &Queue[T]{buf: make([]T, max(capacity, 1)), bounded: capacity > 0}
	q.notEmpty = sync.NewCond(&q.mu)
	q.notFull = sync.NewCond(&q.mu)
	return q
}

// Put blocks while the queue is full. That blocking IS the backpressure: the
// producer can only go as fast as the consumer.
func (q *Queue[T]) Put(v T) error {
	q.mu.Lock()
	defer q.mu.Unlock()
	for q.bounded && q.size == len(q.buf) && !q.closed {
		q.notFull.Wait() // releases mu while asleep
	}
	return q.push(v)
}

// TryPut refuses instead of blocking, so the caller can tell its own client
// to slow down (HTTP 429).
func (q *Queue[T]) TryPut(v T) error {
	q.mu.Lock()
	defer q.mu.Unlock()
	if q.bounded && q.size == len(q.buf) && !q.closed {
		return ErrFull
	}
	return q.push(v)
}

func (q *Queue[T]) push(v T) error {
	if q.closed {
		return ErrClosed
	}
	if q.size == len(q.buf) { // only reachable when unbounded: grow
		bigger := make([]T, 2*len(q.buf))
		n := copy(bigger, q.buf[q.head:])
		copy(bigger[n:], q.buf[:q.head])
		q.buf, q.head = bigger, 0
	}
	q.buf[(q.head+q.size)%len(q.buf)] = v
	q.size++
	q.Peak = max(q.Peak, q.size)
	q.notEmpty.Signal()
	return nil
}

// Get blocks until an item arrives. ok is false once closed and drained.
func (q *Queue[T]) Get() (v T, ok bool) {
	q.mu.Lock()
	defer q.mu.Unlock()
	for q.size == 0 && !q.closed {
		q.notEmpty.Wait()
	}
	if q.size == 0 {
		return v, false
	}
	var zero T
	v, q.buf[q.head] = q.buf[q.head], zero
	q.head = (q.head + 1) % len(q.buf)
	q.size--
	q.notFull.Signal()
	return v, true
}

func (q *Queue[T]) Close() {
	q.mu.Lock()
	defer q.mu.Unlock()
	q.closed = true
	q.notEmpty.Broadcast()
	q.notFull.Broadcast()
}
