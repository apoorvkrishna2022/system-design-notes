package main

import (
	"fmt"
	"sync"
)

type call struct {
	done    chan struct{} // closed when val and err are ready
	val     string
	err     error
	waiters int
}

// Group makes concurrent calls with the same key share one execution. It is
// not a cache: the entry disappears as soon as the call finishes.
type Group struct {
	mu    sync.Mutex
	calls map[string]*call
}

func (g *Group) Do(key string, fn func() (string, error)) (val string, shared bool, err error) {
	g.mu.Lock()
	if c, ok := g.calls[key]; ok {
		c.waiters++
		g.mu.Unlock()
		<-c.done
		return c.val, true, c.err
	}
	c := &call{done: make(chan struct{})}
	if g.calls == nil {
		g.calls = map[string]*call{}
	}
	g.calls[key] = c
	g.mu.Unlock()

	// Deferred so that a panic in fn still releases the waiters.
	defer func() {
		r := recover()
		if r != nil {
			c.err = fmt.Errorf("singleflight: fn panicked: %v", r)
		}
		g.mu.Lock()
		delete(g.calls, key)
		g.mu.Unlock()
		close(c.done)
		if r != nil {
			panic(r)
		}
	}()
	c.val, c.err = fn()
	return c.val, false, c.err
}
