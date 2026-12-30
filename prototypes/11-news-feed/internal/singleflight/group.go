// Package singleflight stops a "thundering herd": when many requests miss the
// cache on the same key at once, only the first loads it from the database and
// the others wait for that result.
package singleflight

import "sync"

type call[V any] struct {
	done chan struct{}
	val  V
	ok   bool
}

// Group tracks the loads in progress.
type Group[K comparable, V any] struct {
	mu    sync.Mutex
	calls map[K]*call[V]
}

// Do runs load, or waits for the identical load already running.
func (g *Group[K, V]) Do(key K, load func() (V, bool)) (V, bool) {
	g.mu.Lock()
	if c, running := g.calls[key]; running {
		g.mu.Unlock()
		<-c.done
		return c.val, c.ok
	}
	if g.calls == nil {
		g.calls = map[K]*call[V]{}
	}
	c := &call[V]{done: make(chan struct{})}
	g.calls[key] = c
	g.mu.Unlock()

	c.val, c.ok = load()
	g.mu.Lock()
	delete(g.calls, key)
	g.mu.Unlock()
	close(c.done)
	return c.val, c.ok
}
