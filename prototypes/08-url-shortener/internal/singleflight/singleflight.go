// Package singleflight merges concurrent loads of the same key.
package singleflight

import "sync"

// Group coalesces concurrent loads of one key ("single flight"). When a hot
// link falls out of the cache, thousands of requests miss at once; without this
// they all hit the database (a cache stampede). Here the first one loads and
// the others wait for its answer.
type Group struct {
	mu    sync.Mutex
	calls map[string]*call
}

type call struct {
	done chan struct{}
	val  string
	err  error
}

func (g *Group) Do(key string, load func() (string, error)) (string, error) {
	g.mu.Lock()
	if c, ok := g.calls[key]; ok {
		g.mu.Unlock()
		<-c.done
		return c.val, c.err
	}
	if g.calls == nil {
		g.calls = map[string]*call{}
	}
	c := &call{done: make(chan struct{})}
	g.calls[key] = c
	g.mu.Unlock()

	c.val, c.err = load()
	g.mu.Lock()
	delete(g.calls, key)
	g.mu.Unlock()
	close(c.done)
	return c.val, c.err
}
