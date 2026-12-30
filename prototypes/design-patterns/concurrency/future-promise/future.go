package main

import (
	"context"
	"fmt"
	"sync"
)

// Future is the read side of a value that is not ready yet.
type Future[T any] struct {
	done chan struct{} // closed exactly once; closing wakes all readers
	val  T
	err  error
}

// Promise is the write side. Splitting the two means a reader cannot
// accidentally complete the value.
type Promise[T any] struct {
	once sync.Once
	f    *Future[T]
}

func NewPromise[T any]() (*Promise[T], *Future[T]) {
	f := &Future[T]{done: make(chan struct{})}
	return &Promise[T]{f: f}, f
}

// Resolve sets the result. Only the first call wins.
func (p *Promise[T]) Resolve(v T, err error) bool {
	first := false
	p.once.Do(func() {
		p.f.val, p.f.err = v, err // written before close, so readers see them
		close(p.f.done)
		first = true
	})
	return first
}

// Get waits for the value or for the caller's context, whichever is first.
// It can be called any number of times by any number of goroutines.
func (f *Future[T]) Get(ctx context.Context) (T, error) {
	select {
	case <-f.done:
		return f.val, f.err
	case <-ctx.Done():
		var zero T
		return zero, ctx.Err()
	}
}

// Async starts fn now and hands back a Future for its result.
func Async[T any](fn func() (T, error)) *Future[T] {
	p, f := NewPromise[T]()
	go func() {
		defer func() {
			if r := recover(); r != nil {
				var zero T
				p.Resolve(zero, fmt.Errorf("panic: %v", r))
			}
		}()
		p.Resolve(fn())
	}()
	return f
}

// Then chains a transformation without blocking the caller.
func Then[A, B any](f *Future[A], fn func(A) (B, error)) *Future[B] {
	return Async(func() (B, error) {
		a, err := f.Get(context.Background())
		if err != nil {
			var zero B
			return zero, err
		}
		return fn(a)
	})
}
