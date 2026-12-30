package main

import (
	"fmt"
	"sync"
)

type call[V any] struct {
	done chan struct{}
	val  V
	err  error
}

// Group collapses concurrent calls for the same key into one execution.
// It is NOT a cache: once the call finishes the key is forgotten.
type Group[V any] struct {
	mu    sync.Mutex
	calls map[string]*call[V]
}

// Do returns fn's result; shared is true if this caller waited on another's.
func (g *Group[V]) Do(key string, fn func() (V, error)) (v V, shared bool, err error) {
	g.mu.Lock()
	if c, ok := g.calls[key]; ok {
		g.mu.Unlock()
		<-c.done
		return c.val, true, c.err
	}
	if g.calls == nil {
		g.calls = map[string]*call[V]{}
	}
	c := &call[V]{done: make(chan struct{})}
	g.calls[key] = c
	g.mu.Unlock()

	// Deferred so a panic cannot leave waiters blocked forever.
	defer func() {
		r := recover()
		if r != nil {
			c.err = fmt.Errorf("singleflight: panic: %v", r)
			err = c.err
		}
		g.mu.Lock()
		delete(g.calls, key)
		g.mu.Unlock()
		close(c.done)
	}()
	c.val, c.err = fn()
	return c.val, false, c.err
}
