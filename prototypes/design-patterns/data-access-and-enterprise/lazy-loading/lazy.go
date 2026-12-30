package main

import "sync"

// Lazy holds a value that is loaded on first use. It is written by hand (not
// sync.OnceValues) to show the mechanism and one policy choice: a failed load
// is NOT cached, so the next caller retries.
type Lazy[T any] struct {
	mu     sync.Mutex
	load   func() (T, error)
	value  T
	loaded bool
}

func NewLazy[T any](load func() (T, error)) *Lazy[T] { return &Lazy[T]{load: load} }

// Get holds the lock during load, so concurrent callers trigger one query.
func (l *Lazy[T]) Get() (T, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if !l.loaded {
		v, err := l.load()
		if err != nil {
			var zero T
			return zero, err
		}
		l.value, l.loaded = v, true
	}
	return l.value, nil
}
