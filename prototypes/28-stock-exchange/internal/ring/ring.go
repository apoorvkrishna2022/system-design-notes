// Package ring is a lock-free queue for exactly one producer and one consumer,
// like the ring buffers between an exchange's gateway and matching loop.
//
// The slots are preallocated. The producer only writes tail, the consumer only
// writes head, so no lock or compare-and-swap is needed. The padding keeps the
// two counters on different cache lines: otherwise every write by one core
// would invalidate the line the other is reading ("false sharing").
package ring

import "sync/atomic"

type pad [120]byte // Apple silicon uses 128-byte cache lines

// Ring is a bounded SPSC queue.
type Ring[T any] struct {
	_    pad
	head atomic.Uint64 // next slot to read
	_    pad
	tail atomic.Uint64 // next slot to write
	_    pad
	buf  []T
	mask uint64
}

// New returns a ring of 1<<bits slots; a power of two lets "index mod size" be a
// bit mask.
func New[T any](bits int) *Ring[T] {
	return &Ring[T]{buf: make([]T, 1<<bits), mask: 1<<bits - 1}
}

// Push adds v, or reports false when full (backpressure).
func (r *Ring[T]) Push(v T) bool {
	t := r.tail.Load()
	if t-r.head.Load() == uint64(len(r.buf)) {
		return false
	}
	r.buf[t&r.mask] = v
	r.tail.Store(t + 1) // publishes the slot write to the consumer
	return true
}

// Pop removes the oldest element.
func (r *Ring[T]) Pop() (v T, ok bool) {
	h := r.head.Load()
	if h == r.tail.Load() {
		return v, false
	}
	v = r.buf[h&r.mask]
	r.head.Store(h + 1)
	return v, true
}
